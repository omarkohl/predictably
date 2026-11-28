package httpapi

import "net/http"

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.app.Health(r.Context()); err != nil {
		s.logger.Error("health check failed", "error", err)
		s.writeJSON(w, http.StatusServiceUnavailable, HealthResponse{Status: "unavailable"})
		return
	}
	s.writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}
