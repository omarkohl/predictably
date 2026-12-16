// Package httpapi is the JSON HTTP adapter.
package httpapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"mime"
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
	for _, r := range s.routes() {
		h := r.handler
		if !strings.HasPrefix(r.pattern, http.MethodGet+" ") {
			h = s.requireJSON(h)
		}
		mux.HandleFunc(r.pattern, h)
	}
	mux.HandleFunc(apiFallback, s.apiFallback)
	mux.Handle("/", spa{web: web})
	return mux
}

type route struct {
	pattern string
	handler http.HandlerFunc
}

func (s *server) routes() []route {
	return []route{
		{"GET /api/health", s.health},
		{"POST /api/login", s.login},
		{"POST /api/logout", s.logout},
		{"GET /api/admin/session", s.adminSession},
	}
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

func (s *server) requireJSON(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
			s.writeJSON(w, http.StatusUnsupportedMediaType, ErrorResponse{Error: "the body must be application/json"})
			return
		}
		next(w, r)
	}
}

func (s *server) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, app.ErrWrongPassword), errors.Is(err, app.ErrNotLoggedIn):
		s.writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
	default:
		s.logger.Error("request failed", "error", err)
		s.writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal error"})
	}
}

func (s *server) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.logger.Warn("write response", "error", err)
	}
}
