package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/omarkohl/predictably/internal/httpapi"
)

func getHealth(t *testing.T, h http.Handler) (int, httpapi.HealthResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/health", nil))
	var body httpapi.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	return rec.Code, body
}

func TestHealthIsOKWithAWorkingDatabase(t *testing.T) {
	env := newTestEnv(t)

	code, body := getHealth(t, env.handler)

	if code != http.StatusOK || body.Status != "ok" {
		t.Errorf("got %d %+v, want 200 ok", code, body)
	}
}

func TestHealthIsUnavailableWithoutTheDatabase(t *testing.T) {
	env := newTestEnv(t)
	if err := env.store.Close(); err != nil {
		t.Fatal(err)
	}

	code, body := getHealth(t, env.handler)

	if code != http.StatusServiceUnavailable || body.Status != "unavailable" {
		t.Errorf("got %d %+v, want 503 unavailable", code, body)
	}
}
