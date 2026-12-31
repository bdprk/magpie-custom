package gui

import (
	"net/http"
	"strconv"

	"github.com/yetone/magpie/internal/tokenboard"
)

func tokenboardRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tokenboard/overview", func(rw http.ResponseWriter, r *http.Request) {
		days := 30
		if s := r.URL.Query().Get("days"); s != "" {
			if n, err := strconv.Atoi(s); err == nil {
				days = n
			}
		}
		year := 0
		if s := r.URL.Query().Get("year"); s != "" {
			if n, err := strconv.Atoi(s); err == nil {
				year = n
			}
		}
		force := r.URL.Query().Get("refresh") == "1"
		writeJSON(rw, tokenboard.GetOverview(days, year, force))
	})
}
