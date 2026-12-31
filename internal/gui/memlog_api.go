package gui

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/yetone/magpie/internal/memlogbridge"
)

func memlogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/memlog/status", func(rw http.ResponseWriter, r *http.Request) {
		res, err := memlogbridge.GetOverview(r.Context())
		if err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, res)
	})

	mux.HandleFunc("GET /api/memlog/config", func(rw http.ResponseWriter, r *http.Request) {
		writeJSON(rw, memlogbridge.LoadConfig())
	})

	mux.HandleFunc("POST /api/memlog/config", func(rw http.ResponseWriter, r *http.Request) {
		var cfg memlogbridge.ProviderConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(rw, "invalid json", http.StatusBadRequest)
			return
		}
		if err := memlogbridge.SaveConfig(cfg); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, cfg)
	})

	mux.HandleFunc("POST /api/memlog/explain", func(rw http.ResponseWriter, r *http.Request) {
		var req struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rw, "invalid json", http.StatusBadRequest)
			return
		}
		q := strings.TrimSpace(req.Query)
		if q == "" {
			http.Error(rw, "query required", http.StatusBadRequest)
			return
		}
		res, err := memlogbridge.Search(r.Context(), q, req.Limit)
		if err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, res)
	})

	mux.HandleFunc("POST /api/memlog/sleep", func(rw http.ResponseWriter, r *http.Request) {
		raw, err := memlogbridge.Sync(r.Context())
		if err != nil {
			fail(rw, err)
			return
		}
		rw.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = rw.Write(raw)
	})

	mux.HandleFunc("POST /api/memlog/profile", func(rw http.ResponseWriter, r *http.Request) {
		var req struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rw, "invalid json", http.StatusBadRequest)
			return
		}
		if err := memlogbridge.SaveProfile(r.Context(), req.Content); err != nil {
			fail(rw, err)
			return
		}
		writeJSON(rw, map[string]any{"ok": true})
	})

	mux.HandleFunc("POST /api/memlog/record", func(rw http.ResponseWriter, r *http.Request) {
		var req struct {
			Content     string `json:"content"`
			Role        string `json:"role"`
			ProjectRoot string `json:"project_root"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rw, "invalid json", http.StatusBadRequest)
			return
		}
		raw, err := memlogbridge.Record(r.Context(), req.Content, req.Role, req.ProjectRoot)
		if err != nil {
			fail(rw, err)
			return
		}
		rw.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = rw.Write(raw)
	})

	mux.HandleFunc("POST /api/memlog/retract", func(rw http.ResponseWriter, r *http.Request) {
		var req struct {
			EventID string `json:"event_id"`
			Reason  string `json:"reason"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rw, "invalid json", http.StatusBadRequest)
			return
		}
		raw, err := memlogbridge.Retract(r.Context(), req.EventID, req.Reason)
		if err != nil {
			fail(rw, err)
			return
		}
		rw.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = rw.Write(raw)
	})
}
