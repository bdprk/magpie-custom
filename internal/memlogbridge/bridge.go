package memlogbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ProviderConfig defines a pluggable external memory engine (memlog, generic CLI, or HTTP).
type ProviderConfig struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // "memlog" (default), "cli", "http"
	ExePath     string `json:"exe_path,omitempty"`
	DataDir     string `json:"data_dir,omitempty"`
	ProfilePath string `json:"profile_path,omitempty"`
	StatusURL   string `json:"status_url,omitempty"`
	SearchURL   string `json:"search_url,omitempty"`
	SyncURL     string `json:"sync_url,omitempty"`
	SyncLabel   string `json:"sync_label,omitempty"`
}

type Metric struct {
	Label       string   `json:"label"`
	Value       string   `json:"value"`
	Note        string   `json:"note,omitempty"`
	ProgressPct *float64 `json:"progress_pct,omitempty"`
	Tone        string   `json:"tone,omitempty"` // "ok", "warn", "info"
}

type Overview struct {
	Config       ProviderConfig `json:"config"`
	Healthy      bool           `json:"healthy"`
	Subtitle     string         `json:"subtitle"`
	Metrics      []Metric       `json:"metrics"`
	Notices      []string       `json:"notices,omitempty"`
	CanSync      bool           `json:"can_sync"`
	SyncLabel    string         `json:"sync_label,omitempty"`
	ProfileTitle string         `json:"profile_title,omitempty"`
	ProfileMeta  string         `json:"profile_meta,omitempty"`
	ProfileText  string         `json:"profile_text,omitempty"`
}

type SearchHit struct {
	ID      string   `json:"id"`
	Scope   string   `json:"scope,omitempty"`
	Score   string   `json:"score,omitempty"`
	Meta    string   `json:"meta,omitempty"`
	Badges  []string `json:"badges,omitempty"`
	Content string   `json:"content"`
	Detail  string   `json:"detail,omitempty"`
}

type SearchResult struct {
	Meta string      `json:"meta"`
	Hits []SearchHit `json:"hits"`
}

type libraryMCPFile struct {
	MCP []struct {
		Name    string   `json:"name"`
		Command string   `json:"command"`
		Args    []string `json:"args"`
	} `json:"mcp"`
}

func configFilePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "magpie", "memory-provider.json")
}

func LoadConfig() ProviderConfig {
	if raw, err := os.ReadFile(configFilePath()); err == nil {
		var cfg ProviderConfig
		if json.Unmarshal(raw, &cfg) == nil && cfg.Type != "" {
			if cfg.Name == "" {
				cfg.Name = cfg.Type
			}
			return cfg
		}
	}
	return detectDefaultMemlog()
}

func SaveConfig(cfg ProviderConfig) error {
	if cfg.Type == "" {
		cfg.Type = "memlog"
	}
	if cfg.Name == "" {
		cfg.Name = cfg.Type
	}
	p := configFilePath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

func detectDefaultMemlog() ProviderConfig {
	cfg := ProviderConfig{
		Name:      "memlog",
		Type:      "memlog",
		ExePath:   strings.TrimSpace(os.Getenv("MEMLOG_EXE")),
		DataDir:   strings.TrimSpace(os.Getenv("MEMLOG_DATA_DIR")),
		SyncLabel: "增量更新索引 (sleep --auto)",
	}
	if cfg.ExePath == "" || cfg.DataDir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			if raw, err := os.ReadFile(filepath.Join(home, ".config", "magpie", "library.json")); err == nil {
				var lf libraryMCPFile
				if json.Unmarshal(raw, &lf) == nil {
					for _, s := range lf.MCP {
						if strings.EqualFold(s.Name, "memlog") {
							if cfg.ExePath == "" && s.Command != "" {
								cfg.ExePath = s.Command
							}
							if cfg.DataDir == "" {
								for i := 0; i+1 < len(s.Args); i++ {
									if s.Args[i] == "--data-dir" {
										cfg.DataDir = s.Args[i+1]
										break
									}
								}
							}
							break
						}
					}
				}
			}
		}
	}
	if cfg.ExePath == "" {
		if p, err := exec.LookPath("memlog"); err == nil {
			cfg.ExePath = p
		}
	}
	if cfg.DataDir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			cfg.DataDir = filepath.Join(home, ".memlog")
		}
	}
	cfg.ProfilePath = filepath.Join(filepath.FromSlash(cfg.DataDir), "l0", "global.md")
	return cfg
}

func runCmd(ctx context.Context, exe string, args ...string) ([]byte, error) {
	if _, err := os.Stat(exe); err != nil {
		return nil, errors.New("executable not found: " + exe)
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return bytes.TrimSpace(stdout.Bytes()), nil
}

func GetOverview(ctx context.Context) (*Overview, error) {
	cfg := LoadConfig()
	if cfg.Type == "http" {
		return overviewHTTP(ctx, cfg)
	}
	return overviewMemlog(ctx, cfg)
}

func Search(ctx context.Context, query string, limit int) (*SearchResult, error) {
	cfg := LoadConfig()
	if limit <= 0 || limit > 30 {
		limit = 8
	}
	if cfg.Type == "http" {
		return searchHTTP(ctx, cfg, query, limit)
	}
	return searchMemlog(ctx, cfg, query, limit)
}

func Sync(ctx context.Context) (json.RawMessage, error) {
	cfg := LoadConfig()
	if cfg.Type == "http" {
		if cfg.SyncURL == "" {
			return nil, errors.New("sync_url not configured")
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.SyncURL, nil)
		if err != nil {
			return nil, err
		}
		resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			return nil, errors.New(string(b))
		}
		return json.RawMessage(b), nil
	}
	c, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	out, err := runCmd(c, cfg.ExePath, "sleep", "--auto", "--data-dir", cfg.DataDir, "--json")
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return json.RawMessage(`{"ok":true}`), nil
	}
	return json.RawMessage(out), nil
}

func overviewHTTP(ctx context.Context, cfg ProviderConfig) (*Overview, error) {
	if cfg.StatusURL == "" {
		return nil, errors.New("status_url not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.StatusURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, errors.New(string(b))
	}
	var ov Overview
	if err := json.Unmarshal(b, &ov); err != nil {
		return nil, err
	}
	ov.Config = cfg
	if ov.SyncLabel == "" {
		ov.SyncLabel = cfg.SyncLabel
	}
	if ov.ProfileText == "" && cfg.ProfilePath != "" {
		if pb, err := os.ReadFile(cfg.ProfilePath); err == nil {
			ov.ProfileText = string(pb)
		}
	}
	return &ov, nil
}

func searchHTTP(ctx context.Context, cfg ProviderConfig, query string, limit int) (*SearchResult, error) {
	if cfg.SearchURL == "" {
		return nil, errors.New("search_url not configured")
	}
	body, _ := json.Marshal(map[string]any{"query": query, "limit": limit})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.SearchURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, errors.New(string(b))
	}
	var res SearchResult
	if err := json.Unmarshal(b, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func pctPtr(v float64) *float64 { return &v }

func overviewMemlog(ctx context.Context, cfg ProviderConfig) (*Overview, error) {
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := runCmd(c, cfg.ExePath, "status", "--data-dir", cfg.DataDir, "--json")
	if err != nil {
		return nil, err
	}
	var st struct {
		Healthy         bool     `json:"healthy"`
		EventCount      int      `json:"event_count"`
		StaleCount      int      `json:"stale_count"`
		StaleRatio      float64  `json:"stale_ratio"`
		Warnings        []string `json:"warnings"`
		Recommendations []string `json:"recommendations"`
		L0              struct {
			MaxLines             int `json:"max_lines"`
			LineLimit            int `json:"line_limit"`
			FileCount            int `json:"file_count"`
			DuplicateCount       int `json:"duplicate_count"`
			BrokenReferenceCount int `json:"broken_reference_count"`
		} `json:"l0"`
		L1 struct {
			IndexedEvents   int     `json:"indexed_events"`
			UnindexedEvents int     `json:"unindexed_events"`
			StaleCount      int     `json:"stale_count"`
			StaleRatio      float64 `json:"stale_ratio"`
		} `json:"l1"`
		L2 struct {
			EventCount   int `json:"event_count"`
			SessionCount int `json:"session_count"`
			ProjectCount int `json:"project_count"`
		} `json:"l2"`
		Sleep struct {
			LastShallowTS int64 `json:"last_shallow_ts"`
		} `json:"sleep"`
	}
	if err := json.Unmarshal(out, &st); err != nil {
		return nil, err
	}

	totalEv := st.L2.EventCount
	if totalEv == 0 {
		totalEv = st.EventCount
	}
	idxDenom := st.L1.IndexedEvents + st.L1.UnindexedEvents
	idxPct := 100.0
	if idxDenom > 0 {
		idxPct = float64(st.L1.IndexedEvents) / float64(idxDenom) * 100
		if idxPct > 100 {
			idxPct = 100
		}
	} else if totalEv > 0 {
		idxPct = float64(st.L1.IndexedEvents) / float64(totalEv) * 100
		if idxPct > 100 {
			idxPct = 100
		}
	}
	l0Limit := st.L0.LineLimit
	if l0Limit <= 0 {
		l0Limit = 200
	}
	l0Pct := float64(st.L0.MaxLines) / float64(l0Limit) * 100
	if l0Pct > 100 {
		l0Pct = 100
	}

	idxNote := "已同步"
	idxTone := "ok"
	if st.L1.UnindexedEvents > 0 {
		idxNote = fmt.Sprintf("待增量索引 %d 条", st.L1.UnindexedEvents)
		idxTone = "warn"
	} else if totalEv > st.L1.IndexedEvents && st.L1.IndexedEvents > 0 {
		idxNote = fmt.Sprintf("唯一事件已全量同步（L2 含 %d 条重复）", totalEv-st.L1.IndexedEvents)
	}

	profilePath := cfg.ProfilePath
	if profilePath == "" {
		profilePath = filepath.Join(filepath.FromSlash(cfg.DataDir), "l0", "global.md")
	}
	pb, _ := os.ReadFile(profilePath)

	lastSync := "—"
	if st.Sleep.LastShallowTS > 0 {
		lastSync = time.Unix(st.Sleep.LastShallowTS, 0).Local().Format("2006-01-02 15:04")
	}

	notices := append([]string{}, st.Warnings...)
	notices = append(notices, st.Recommendations...)

	syncLabel := cfg.SyncLabel
	if syncLabel == "" {
		syncLabel = "增量更新索引"
	}

	return &Overview{
		Config:   cfg,
		Healthy:  st.Healthy,
		Subtitle: fmt.Sprintf("数据目录: %s · 最近整理: %s", cfg.DataDir, lastSync),
		Metrics: []Metric{
			{
				Label: "原始记忆事件",
				Value: fmt.Sprintf("%d", totalEv),
				Note:  fmt.Sprintf("会话 %d · 项目 %d", st.L2.SessionCount, st.L2.ProjectCount),
			},
			{
				Label:       "索引覆盖",
				Value:       fmt.Sprintf("%d", st.L1.IndexedEvents),
				Note:        idxNote,
				ProgressPct: pctPtr(idxPct),
				Tone:        idxTone,
			},
			{
				Label: "过期占比",
				Value: fmt.Sprintf("%.2f%%", st.L1.StaleRatio*100),
				Note:  fmt.Sprintf("变更降权 %d 条", st.L1.StaleCount),
			},
			{
				Label:       "画像预算",
				Value:       fmt.Sprintf("%d / %d 行", st.L0.MaxLines, l0Limit),
				Note:        fmt.Sprintf("重复 %d · 失效引用 %d", st.L0.DuplicateCount, st.L0.BrokenReferenceCount),
				ProgressPct: pctPtr(l0Pct),
				Tone:        "info",
			},
		},
		Notices:      notices,
		CanSync:      true,
		SyncLabel:    syncLabel,
		ProfileTitle: "全局记忆画像",
		ProfileMeta:  fmt.Sprintf("%d / %d 行 · %s", st.L0.MaxLines, l0Limit, filepath.Base(profilePath)),
		ProfileText:  string(pb),
	}, nil
}

func searchMemlog(ctx context.Context, cfg ProviderConfig, query string, limit int) (*SearchResult, error) {
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := runCmd(c, cfg.ExePath, "explain", query, "--limit", fmt.Sprintf("%d", limit), "--data-dir", cfg.DataDir, "--json")
	if err != nil {
		return nil, err
	}
	type rawDoc struct {
		EventID     string  `json:"event_id"`
		ProjectRoot string  `json:"project_root"`
		Role        string  `json:"role"`
		Snippet     string  `json:"snippet"`
		Content     string  `json:"content"`
		FinalScore  float64 `json:"final_score"`
		AgeDays     float64 `json:"age_days"`
		Stale       bool    `json:"stale"`
		BM25Raw     float64 `json:"bm25_raw"`
		DecayFactor float64 `json:"decay_factor"`
		Score       *struct {
			FinalScore      float64 `json:"final_score"`
			AgeDays         float64 `json:"age_days"`
			Stale           bool    `json:"stale"`
			BM25Raw         float64 `json:"bm25_raw"`
			RoleFactor      float64 `json:"role_factor"`
			EffectiveWeight float64 `json:"effective_weight"`
			CoverageFactor  float64 `json:"coverage_factor"`
			DecayFactor     float64 `json:"decay_factor"`
			StaleFactor     float64 `json:"stale_factor"`
		} `json:"score"`
	}
	var raw struct {
		QueryTokens   []string `json:"query_tokens"`
		TotalDocs     int      `json:"total_docs"`
		CandidateDocs int      `json:"candidate_docs"`
		MatchedDocs   int      `json:"matched_docs"`
		Docs          []rawDoc `json:"docs"`
		Results       []rawDoc `json:"results"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, err
	}
	items := raw.Docs
	if len(items) == 0 {
		items = raw.Results
	}
	res := &SearchResult{
		Meta: fmt.Sprintf("分词: [%s] · 语料 %d · 候选 %d · 命中 %d",
			strings.Join(raw.QueryTokens, ", "), raw.TotalDocs, raw.CandidateDocs, raw.MatchedDocs),
	}
	for _, r := range items {
		fs, age, stale, bm25, decay := r.FinalScore, r.AgeDays, r.Stale, r.BM25Raw, r.DecayFactor
		detail := fmt.Sprintf("bm25=%.3f · decay=%.3f", bm25, decay)
		if r.Score != nil {
			fs, age, stale = r.Score.FinalScore, r.Score.AgeDays, r.Score.Stale
			detail = fmt.Sprintf("bm25=%.3f · role=%.2f · weight=%.2f · coverage=%.2f · decay=%.3f · stale=%.2f",
				r.Score.BM25Raw, r.Score.RoleFactor, r.Score.EffectiveWeight, r.Score.CoverageFactor, r.Score.DecayFactor, r.Score.StaleFactor)
		}
		var badges []string
		if r.Role != "" {
			badges = append(badges, r.Role)
		}
		if stale {
			badges = append(badges, "stale")
		}
		content := r.Snippet
		if content == "" {
			content = r.Content
		}
		res.Hits = append(res.Hits, SearchHit{
			ID:      r.EventID,
			Scope:   r.ProjectRoot,
			Score:   fmt.Sprintf("%.3f", fs),
			Meta:    fmt.Sprintf("%.1f 天前", age),
			Badges:  badges,
			Content: content,
			Detail:  detail,
		})
	}
	return res, nil
}

func SaveProfile(ctx context.Context, content string) error {
	cfg := LoadConfig()
	if cfg.Type == "http" {
		return errors.New("http provider does not support direct profile write")
	}
	profilePath := cfg.ProfilePath
	if profilePath == "" {
		profilePath = filepath.Join(filepath.FromSlash(cfg.DataDir), "l0", "global.md")
	}
	if err := os.MkdirAll(filepath.Dir(profilePath), 0o755); err != nil {
		return err
	}
	tmp := profilePath + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, profilePath)
}

func Record(ctx context.Context, content, role, projectRoot string) (json.RawMessage, error) {
	cfg := LoadConfig()
	if cfg.Type == "http" {
		return nil, errors.New("http provider does not support record")
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("content required")
	}
	if role == "" {
		role = "decision"
	}
	args := []string{"record", "--data-dir", cfg.DataDir, "--role", role, "--content", content}
	if pr := strings.TrimSpace(projectRoot); pr != "" {
		args = append(args, "--project-root", pr)
	}
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := runCmd(c, cfg.ExePath, args...)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 || out[0] != '{' {
		b, _ := json.Marshal(map[string]any{"ok": true, "output": string(out)})
		return json.RawMessage(b), nil
	}
	return json.RawMessage(out), nil
}

func Retract(ctx context.Context, eventID, reason string) (json.RawMessage, error) {
	cfg := LoadConfig()
	if cfg.Type == "http" {
		return nil, errors.New("http provider does not support retract")
	}
	eventID = strings.TrimSpace(eventID)
	if eventID == "" {
		return nil, errors.New("event_id required")
	}
	args := []string{"retract", "--data-dir", cfg.DataDir, "--event", eventID}
	if r := strings.TrimSpace(reason); r != "" {
		args = append(args, "--reason", r)
	}
	c, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := runCmd(c, cfg.ExePath, args...)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 || out[0] != '{' {
		b, _ := json.Marshal(map[string]any{"ok": true, "output": string(out)})
		return json.RawMessage(b), nil
	}
	return json.RawMessage(out), nil
}
