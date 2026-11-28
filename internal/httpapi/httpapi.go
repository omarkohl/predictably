// Package httpapi is the JSON HTTP adapter.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/omarkohl/predictably/internal/app"
)

type server struct {
	app    *app.App
	logger *slog.Logger
}

func New(a *app.App, logger *slog.Logger) http.Handler {
	s := &server{app: a, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	return mux
}

func (s *server) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.logger.Warn("write response", "error", err)
	}
}
