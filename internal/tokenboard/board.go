package tokenboard

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Event struct {
	Time       time.Time
	Agent      string
	Model      string
	SessionID  string
	Input      int64
	Output     int64
	CacheRead  int64
	CacheWrite int64
}

type DayBucket struct {
	Date       string `json:"date"`
	Input      int64  `json:"input"`
	Output     int64  `json:"output"`
	CacheWrite int64  `json:"cache_write"`
	CacheRead  int64  `json:"cache_read"`
}

type Overview struct {
	Days            int         `json:"days"` // 7, 30, 90, or 0 for all
	Year            int         `json:"year"`
	AvailableYears  []int       `json:"available_years"`
	TodayTokens     int64       `json:"today_tokens"`
	MonthTokens     int64       `json:"month_tokens"`
	PeriodTokens    int64       `json:"period_tokens"`
	DailyAvgTokens  int64       `json:"daily_avg_tokens"`
	YearTokens      int64       `json:"year_tokens"`
	YearActiveDays  int         `json:"year_active_days"`
	Daily           []DayBucket `json:"daily"`
	Heatmap         []DayBucket `json:"heatmap"`
	ScannedSources  []string    `json:"scanned_sources"`
	GeneratedAtUnix int64       `json:"generated_at"`
}

var (
	rawMu      sync.Mutex
	rawAt      time.Time
	rawEvents  []Event
	rawSources []string
)

func loadRaw(force bool) ([]Event, []string) {
	rawMu.Lock()
	if !force && rawEvents != nil && time.Since(rawAt) < 15*time.Second {
		evs, srcs := rawEvents, rawSources
		rawMu.Unlock()
		return evs, srcs
	}
	rawMu.Unlock()

	evs, srcs := scanAll()
	rawMu.Lock()
	rawEvents = evs
	rawSources = srcs
	rawAt = time.Now()
	rawMu.Unlock()
	return evs, srcs
}

func GetOverview(days int, year int, force bool) *Overview {
	if days != 0 && days != 7 && days != 30 && days != 90 {
		days = 30
	}
	now := time.Now()
	if year <= 0 {
		year = now.Year()
	}
	evs, srcs := loadRaw(force)
	return aggregate(evs, srcs, days, year, now)
}

func scanAll() ([]Event, []string) {
	home, _ := os.UserHomeDir()
	var events []Event
	var sources []string
	seen := make(map[string]struct{}, 8192)

	dedupAdd := func(e Event) {
		key := fmt.Sprintf("%s|%d|%d|%d|%d", strings.ToLower(e.Agent), e.Time.Unix()/60, e.Input, e.Output, e.CacheRead)
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		events = append(events, e)
	}

	if evs, srcs, ok := scanMyTokenDB(); ok {
		for _, e := range evs {
			dedupAdd(e)
		}
		sources = append(sources, srcs...)
	} else {
		for _, dir := range []string{
			filepath.Join(home, ".codex", "sessions"),
			filepath.Join(home, ".codex", "archived_sessions"),
		} {
			if evs := scanCodex(dir); len(evs) > 0 {
				for _, e := range evs {
					dedupAdd(e)
				}
				sources = appendUnique(sources, "Codex")
			}
		}
		for _, dir := range []string{
			filepath.Join(home, ".pi", "agent", "sessions"),
			filepath.Join(home, ".omp", "agent", "sessions"),
			filepath.Join(home, ".senpi", "agent", "sessions"),
		} {
			if evs := scanPi(dir); len(evs) > 0 {
				for _, e := range evs {
					dedupAdd(e)
				}
				sources = appendUnique(sources, "Pi")
			}
		}
	}

	magpieUsage := filepath.Join(home, ".config", "magpie", "usage.jsonl")
	if evs := scanMagpieUsage(magpieUsage); len(evs) > 0 {
		added := 0
		for _, e := range evs {
			before := len(events)
			dedupAdd(e)
			if len(events) > before {
				added++
			}
		}
		if added > 0 {
			sources = appendUnique(sources, "Magpie Gateway")
		}
	}

	return events, sources
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

func normalizeAgent(h string) string {
	switch strings.ToLower(strings.TrimSpace(h)) {
	case "codex":
		return "Codex"
	case "antigravity", "agy", "antigravity-cli":
		return "Antigravity"
	case "pi", "omp", "senpi":
		return "Pi"
	case "opencode":
		return "OpenCode"
	case "codebuddy", "codebuddy-cn", "codebuddycn":
		return "CodeBuddy CN"
	default:
		if h == "" {
			return "Gateway"
		}
		return h
	}
}

func findMyTokenDB() string {
	if p := strings.TrimSpace(os.Getenv("MYTOKEN_DB")); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	var cands []string
	if appData := os.Getenv("APPDATA"); appData != "" {
		cands = append(cands, filepath.Join(appData, "mytoken", "mytoken.db"))
	}
	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		cands = append(cands, filepath.Join(localApp, "mytoken", "mytoken.db"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		cands = append(cands,
			filepath.Join(home, ".mytoken", "mytoken.db"),
			filepath.Join(home, ".config", "mytoken", "mytoken.db"),
		)
	}
	for _, p := range cands {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func scanMyTokenDB() ([]Event, []string, bool) {
	dbPath := findMyTokenDB()
	if dbPath == "" {
		return nil, nil, false
	}
	dsn := "file:" + filepath.ToSlash(dbPath) + "?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, nil, false
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT harness, session_id, timestamp, model, input, output, cache_read, cache_write, reasoning
		FROM events
		WHERE LOWER(harness) NOT LIKE '%claude%'
	`)
	if err != nil {
		return nil, nil, false
	}
	defer rows.Close()

	var out []Event
	var srcs []string
	for rows.Next() {
		var harness, sessID, model string
		var ts, in, outTok, cr, cw, reas int64
		if err := rows.Scan(&harness, &sessID, &ts, &model, &in, &outTok, &cr, &cw, &reas); err != nil {
			continue
		}
		var tm time.Time
		switch {
		case ts > 1e15:
			tm = time.Unix(0, ts).Local()
		case ts > 1e12:
			tm = time.UnixMilli(ts).Local()
		default:
			tm = time.Unix(ts, 0).Local()
		}
		agent := normalizeAgent(harness)
		srcs = appendUnique(srcs, agent)
		out = append(out, Event{
			Time:       tm,
			Agent:      agent,
			Model:      model,
			SessionID:  sessID,
			Input:      in,
			Output:     outTok + reas,
			CacheRead:  cr,
			CacheWrite: cw,
		})
	}
	return out, srcs, true
}

func isClaudeName(s string) bool {
	return strings.Contains(strings.ToLower(s), "claude")
}

func scanCodex(root string) []Event {
	var out []Event
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		sessID := strings.TrimSuffix(d.Name(), ".jsonl")
		model := "codex"
		var prevIn, prevOut, prevCR int64

		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Bytes()
			if len(line) == 0 {
				continue
			}
			var row struct {
				Timestamp string          `json:"timestamp"`
				Type      string          `json:"type"`
				Payload   json.RawMessage `json:"payload"`
			}
			if json.Unmarshal(line, &row) != nil {
				continue
			}
			ts, err := time.Parse(time.RFC3339Nano, row.Timestamp)
			if err != nil {
				ts = info.ModTime()
			}
			if row.Type == "session_meta" {
				var meta struct {
					ID    string `json:"id"`
					Model string `json:"model"`
				}
				if json.Unmarshal(row.Payload, &meta) == nil {
					if meta.ID != "" {
						sessID = meta.ID
					}
					if meta.Model != "" {
						model = meta.Model
					}
				}
				continue
			}
			if row.Type == "turn_context" {
				var tc struct {
					Model string `json:"model"`
				}
				if json.Unmarshal(row.Payload, &tc) == nil && tc.Model != "" {
					model = tc.Model
				}
				continue
			}
			if row.Type != "event_msg" {
				continue
			}
			var msg struct {
				Type string `json:"type"`
				Info struct {
					TotalTokenUsage struct {
						InputTokens           int64 `json:"input_tokens"`
						CachedInputTokens     int64 `json:"cached_input_tokens"`
						OutputTokens          int64 `json:"output_tokens"`
						ReasoningOutputTokens int64 `json:"reasoning_output_tokens"`
					} `json:"total_token_usage"`
					LastTokenUsage struct {
						InputTokens           int64 `json:"input_tokens"`
						CachedInputTokens     int64 `json:"cached_input_tokens"`
						OutputTokens          int64 `json:"output_tokens"`
						ReasoningOutputTokens int64 `json:"reasoning_output_tokens"`
					} `json:"last_token_usage"`
				} `json:"info"`
			}
			if json.Unmarshal(row.Payload, &msg) != nil || msg.Type != "token_count" {
				continue
			}
			var dIn, dOut, dCR int64
			lu := msg.Info.LastTokenUsage
			tu := msg.Info.TotalTokenUsage
			if lu.InputTokens > 0 || lu.OutputTokens > 0 {
				dIn = lu.InputTokens
				dOut = lu.OutputTokens + lu.ReasoningOutputTokens
				dCR = lu.CachedInputTokens
			} else if tu.InputTokens > prevIn || tu.OutputTokens > prevOut {
				dIn = tu.InputTokens - prevIn
				dOut = (tu.OutputTokens + tu.ReasoningOutputTokens) - prevOut
				dCR = tu.CachedInputTokens - prevCR
			}
			if tu.InputTokens >= prevIn {
				prevIn = tu.InputTokens
			}
			if tu.OutputTokens+tu.ReasoningOutputTokens >= prevOut {
				prevOut = tu.OutputTokens + tu.ReasoningOutputTokens
			}
			if tu.CachedInputTokens >= prevCR {
				prevCR = tu.CachedInputTokens
			}
			if dIn <= 0 && dOut <= 0 && dCR <= 0 {
				continue
			}
			out = append(out, Event{
				Time:      ts.Local(),
				Agent:     "Codex",
				Model:     model,
				SessionID: sessID,
				Input:     dIn,
				Output:    dOut,
				CacheRead: dCR,
			})
		}
		return nil
	})
	return out
}

func scanPi(root string) []Event {
	var out []Event
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		sessID := strings.TrimSuffix(d.Name(), ".jsonl")
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			var row struct {
				Timestamp string `json:"timestamp"`
				Message   struct {
					Model string `json:"model"`
					Usage struct {
						Input      int64 `json:"input"`
						Output     int64 `json:"output"`
						CacheRead  int64 `json:"cacheRead"`
						CacheWrite int64 `json:"cacheWrite"`
						Cost       struct {
							Total float64 `json:"total"`
						} `json:"cost"`
					} `json:"usage"`
				} `json:"message"`
			}
			if json.Unmarshal(sc.Bytes(), &row) != nil {
				continue
			}
			u := row.Message.Usage
			if u.Input == 0 && u.Output == 0 && u.CacheRead == 0 && u.CacheWrite == 0 {
				continue
			}
			ts, err := time.Parse(time.RFC3339Nano, row.Timestamp)
			if err != nil {
				ts = info.ModTime()
			}
			out = append(out, Event{
				Time:       ts.Local(),
				Agent:      "Pi",
				Model:      row.Message.Model,
				SessionID:  sessID,
				Input:      u.Input,
				Output:     u.Output,
				CacheRead:  u.CacheRead,
				CacheWrite: u.CacheWrite,
			})
		}
		return nil
	})
	return out
}

func scanMagpieUsage(path string) []Event {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var out []Event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var row struct {
			At         string  `json:"at"`
			TS         int64   `json:"ts"`
			Agent      string  `json:"agent"`
			Provider   string  `json:"provider"`
			Model      string  `json:"model"`
			Session    string  `json:"session"`
			Input      int64   `json:"input"`
			Output     int64   `json:"output"`
			CacheRead  int64   `json:"cache_read"`
			CacheWrite int64   `json:"cache_write"`
			Cost       float64 `json:"cost"`
		}
		if json.Unmarshal(sc.Bytes(), &row) != nil {
			continue
		}
		if isClaudeName(row.Agent) || isClaudeName(row.Provider) {
			continue
		}
		var ts time.Time
		if row.At != "" {
			ts, _ = time.Parse(time.RFC3339Nano, row.At)
		}
		if ts.IsZero() && row.TS > 0 {
			ts = time.Unix(row.TS, 0)
		}
		if ts.IsZero() {
			continue
		}
		agent := normalizeAgent(row.Agent)
		if row.Agent == "" {
			agent = normalizeAgent(row.Provider)
		}
		out = append(out, Event{
			Time:       ts.Local(),
			Agent:      agent,
			Model:      row.Model,
			SessionID:  row.Session,
			Input:      row.Input,
			Output:     row.Output,
			CacheRead:  row.CacheRead,
			CacheWrite: row.CacheWrite,
		})
	}
	return out
}

func aggregate(events []Event, sources []string, days int, year int, now time.Time) *Overview {
	todayStr := now.Format("2006-01-02")
	monthPrefix := now.Format("2006-01-")

	ov := &Overview{
		Days:            days,
		Year:            year,
		ScannedSources:  sources,
		GeneratedAtUnix: now.Unix(),
	}

	dayMap := make(map[string]*DayBucket, 400)
	yearSet := map[int]struct{}{now.Year(): {}}
	var minDate time.Time

	for _, e := range events {
		if e.Time.Year() < 2020 || e.Time.Year() > now.Year()+1 {
			continue
		}
		yearSet[e.Time.Year()] = struct{}{}
		dStr := e.Time.Format("2006-01-02")
		toks := e.Input + e.Output + e.CacheWrite + e.CacheRead
		if toks <= 0 {
			continue
		}
		if minDate.IsZero() || e.Time.Before(minDate) {
			minDate = e.Time
		}
		b, ok := dayMap[dStr]
		if !ok {
			b = &DayBucket{Date: dStr}
			dayMap[dStr] = b
		}
		b.Input += e.Input
		b.Output += e.Output
		b.CacheWrite += e.CacheWrite
		b.CacheRead += e.CacheRead

		if dStr == todayStr {
			ov.TodayTokens += toks
		}
		if strings.HasPrefix(dStr, monthPrefix) {
			ov.MonthTokens += toks
		}
	}

	for y := range yearSet {
		ov.AvailableYears = append(ov.AvailableYears, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ov.AvailableYears)))

	// Build Daily series: 7 / 30 / 90 or 0 (all from earliest active day to today)
	var startDay time.Time
	todayDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if days == 0 {
		if minDate.IsZero() {
			startDay = todayDay.AddDate(0, 0, -29)
		} else {
			startDay = time.Date(minDate.Year(), minDate.Month(), minDate.Day(), 0, 0, 0, 0, now.Location())
		}
	} else {
		startDay = todayDay.AddDate(0, 0, -(days - 1))
	}

	usedDays := 0
	for cur := startDay; !cur.After(todayDay); cur = cur.AddDate(0, 0, 1) {
		dStr := cur.Format("2006-01-02")
		var b DayBucket
		if found, ok := dayMap[dStr]; ok {
			b = *found
		} else {
			b = DayBucket{Date: dStr}
		}
		ov.Daily = append(ov.Daily, b)
		t := b.Input + b.Output + b.CacheWrite + b.CacheRead
		ov.PeriodTokens += t
		if t > 0 {
			usedDays++
		}
	}
	if usedDays > 0 {
		ov.DailyAvgTokens = ov.PeriodTokens / int64(usedDays)
	}

	// Build full calendar-year Heatmap for selected year (Jan 1 .. Dec 31)
	yStart := time.Date(year, time.January, 1, 0, 0, 0, 0, now.Location())
	yEnd := time.Date(year, time.December, 31, 0, 0, 0, 0, now.Location())
	for cur := yStart; !cur.After(yEnd); cur = cur.AddDate(0, 0, 1) {
		dStr := cur.Format("2006-01-02")
		var b DayBucket
		if found, ok := dayMap[dStr]; ok {
			b = *found
		} else {
			b = DayBucket{Date: dStr}
		}
		ov.Heatmap = append(ov.Heatmap, b)
		t := b.Input + b.Output + b.CacheWrite + b.CacheRead
		if t > 0 {
			ov.YearTokens += t
			ov.YearActiveDays++
		}
	}

	return ov
}
