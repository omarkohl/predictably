// Package httpapi is the JSON HTTP adapter.
package httpapi

import (
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/omarkohl/predictably/internal/app"
)

type server struct {
	app    *app.App
	logger *slog.Logger
	mux    *http.ServeMux
}

func New(a *app.App, logger *slog.Logger, web fs.FS) http.Handler {
	mux := http.NewServeMux()
	s := &server{app: a, logger: logger, mux: mux}
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc(apiFallback, s.apiFallback)
	mux.Handle("/", spa{web: web})
	return mux
}

const apiFallback = "/api/"

// The catch-all /api/ pattern hides the mux's own 405 answer, so ask the mux
// which methods have a real route for this path.
func (s *server) apiFallback(w http.ResponseWriter, r *http.Request) {
	var allowed []string
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, pattern := s.mux.Handler(probe); pattern != apiFallback {
			allowed = append(allowed, m)
		}
	}
	if len(allowed) == 0 {
		s.writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not found"})
		return
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	s.writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
}

func (s *server) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.logger.Warn("write response", "error", err)
	}
}
