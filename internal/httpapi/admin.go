package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/omarkohl/predictably/internal/app"
)

const adminCookie = "predictably_admin"

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be JSON with a password"})
		return
	}
	session, err := s.app.LogIn(req.Password)
	if err != nil {
		s.writeError(w, err)
		return
	}
	setAdminCookie(w, r, session.Token, session.Expires, int(app.AdminSessionLifetime/time.Second))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	setAdminCookie(w, r, "", time.Time{}, -1)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) adminSession(w http.ResponseWriter, r *http.Request) {
	if err := s.app.AdminSessionStatus(adminToken(r)); err != nil {
		s.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func adminToken(r *http.Request) string {
	c, err := r.Cookie(adminCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

// TLS ends at the reverse proxy (requirements: Deployment), so Secure follows
// the scheme the browser used.
func setAdminCookie(w http.ResponseWriter, r *http.Request, value string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is set whenever the browser uses HTTPS
		Name:     adminCookie,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
	})
}
