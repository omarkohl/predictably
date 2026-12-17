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
	"github.com/omarkohl/predictably/internal/domain"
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
		{"GET /api/admin/sessions", s.listSessions},
		{"POST /api/admin/sessions", s.createSession},
		{"GET /api/admin/sessions/{code}", s.getSession},
		{"PUT /api/admin/sessions/{code}", s.updateSession},
		{"DELETE /api/admin/sessions/{code}", s.deleteSession},
		{"POST /api/admin/sessions/{code}/duplicate", s.duplicateSession},
		{"POST /api/admin/sessions/{code}/state", s.changeState},
		{"POST /api/admin/sessions/{code}/release", s.releaseName},
		{"GET /api/admin/sessions/{code}/overview", s.overview},
		{"GET /api/admin/sessions/{code}/persons/{person}/values", s.personValues},
		{"GET /api/admin/sessions/{code}/results", s.adminResults},
		{"GET /api/admin/sessions/{code}/results/persons/{person}", s.adminPersonResults},
		{"GET /api/admin/sessions/{code}/export.json", s.exportJSON},
		{"GET /api/admin/sessions/{code}/export.csv", s.exportCSV},
		{"GET /api/sessions/{code}", s.participantSession},
		{"POST /api/sessions/{code}/join", s.join},
		{"POST /api/sessions/{code}/leave", s.leave},
		{"POST /api/sessions/{code}/answer", s.saveAnswer},
		{"POST /api/sessions/{code}/lock-answers", s.lockAnswers},
		{"POST /api/sessions/{code}/prediction", s.savePredictionDraft},
		{"POST /api/sessions/{code}/lock-predictions", s.lockPredictions},
		{"GET /api/sessions/{code}/results", s.results},
		{"GET /api/sessions/{code}/screen", s.screen},
		{"GET /api/sessions/{code}/results/persons/{person}", s.personResults},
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
	case errors.Is(err, app.ErrNotFound):
		s.writeJSON(w, http.StatusNotFound, ErrorResponse{Error: app.ErrNotFound.Error()})
	case errors.Is(err, domain.ErrUnknownPerson):
		s.writeJSON(w, http.StatusNotFound, ErrorResponse{Error: domain.ErrUnknownPerson.Error()})
	case errors.Is(err, domain.ErrCodeNeeded):
		s.writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: domain.ErrCodeNeeded.Error()})
	case errors.Is(err, domain.ErrWrongCode):
		s.writeJSON(w, http.StatusForbidden, ErrorResponse{Error: domain.ErrWrongCode.Error()})
	case errors.Is(err, app.ErrTooManyTries), errors.Is(err, app.ErrTooManyLogins):
		s.writeJSON(w, http.StatusTooManyRequests, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrNotJoined):
		s.writeJSON(w, http.StatusForbidden, ErrorResponse{Error: domain.ErrNotJoined.Error()})
	case errors.Is(err, domain.ErrNotOpen), errors.Is(err, domain.ErrNameTaken), errors.Is(err, domain.ErrAlreadyJoined),
		errors.Is(err, domain.ErrAnswersLocked), errors.Is(err, domain.ErrAnswersNotLocked), errors.Is(err, domain.ErrPredictionsLocked):
		s.writeJSON(w, http.StatusConflict, ErrorResponse{Error: conflictMessage(err)})
	case errors.Is(err, domain.ErrNotEditable):
		s.writeJSON(w, http.StatusConflict, ErrorResponse{Error: domain.ErrNotEditable.Error()})
	case errors.Is(err, app.ErrNotRevealed):
		s.writeJSON(w, http.StatusConflict, ErrorResponse{Error: app.ErrNotRevealed.Error()})
	case errors.Is(err, domain.ErrStateChange):
		s.writeJSON(w, http.StatusConflict, ErrorResponse{Error: domain.ErrStateChange.Error()})
	case errors.As(err, new(domain.InvalidError)):
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: invalidMessage(err)})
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

func invalidMessage(err error) string {
	var invalid domain.InvalidError
	errors.As(err, &invalid)
	return invalid.Error()
}

func conflictMessage(err error) string {
	for _, known := range []error{
		domain.ErrNotOpen, domain.ErrNameTaken, domain.ErrAlreadyJoined, domain.ErrAnswersLocked,
		domain.ErrAnswersNotLocked, domain.ErrPredictionsLocked,
	} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	return "conflict"
}
