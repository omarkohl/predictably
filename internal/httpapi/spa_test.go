package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/omarkohl/predictably/internal/httpapi"
)

func TestServesIndexAtTheRoot(t *testing.T) {
	env := newTestEnv(t)

	rec := get(t, env.handler, "/")

	assertIndex(t, rec.Code, rec.Body.String(), rec.Header())
}

func TestServesIndexForClientRoutes(t *testing.T) {
	env := newTestEnv(t)

	for _, path := range []string{"/k7m2p", "/k7m2p/screen", "/admin/sessions"} {
		t.Run(path, func(t *testing.T) {
			rec := get(t, env.handler, path)

			assertIndex(t, rec.Code, rec.Body.String(), rec.Header())
		})
	}
}

func TestServesHashedAssetsForever(t *testing.T) {
	env := newTestEnv(t)

	rec := get(t, env.handler, "/assets/index-abc12.js")

	if rec.Code != http.StatusOK || rec.Body.String() != "console.log(1)" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", cc)
	}
}

func TestServesOtherStaticFilesWithRevalidation(t *testing.T) {
	env := newTestEnv(t)

	rec := get(t, env.handler, "/favicon.svg")

	if rec.Code != http.StatusOK || rec.Body.String() != "<svg></svg>" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", cc)
	}
}

func TestMissingFilesAreNotFound(t *testing.T) {
	env := newTestEnv(t)

	for _, path := range []string{"/assets/index-old99.js", "/robots.txt"} {
		t.Run(path, func(t *testing.T) {
			rec := get(t, env.handler, path)

			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", rec.Code)
			}
		})
	}
}

func TestUnknownAPIRoutesAreJSONNotFound(t *testing.T) {
	env := newTestEnv(t)

	rec := get(t, env.handler, "/api/nope")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	var body httpapi.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	if body.Error == "" {
		t.Error("error message is empty")
	}
}

func TestRejectsWritesOutsideTheAPI(t *testing.T) {
	env := newTestEnv(t)
	rec := httptest.NewRecorder()

	env.handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/k7m2p", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestWrongMethodOnAnAPIRouteIsJSONMethodNotAllowed(t *testing.T) {
	env := newTestEnv(t)
	rec := httptest.NewRecorder()

	env.handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/health", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want GET, HEAD", allow)
	}
	var body httpapi.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error == "" {
		t.Errorf("body %q is not a JSON error", rec.Body.String())
	}
}

func TestExplainsAMissingFrontendBuild(t *testing.T) {
	env := newTestEnvWithWeb(t, fstest.MapFS{})

	rec := get(t, env.handler, "/")

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "make build") {
		t.Errorf("got %d %q, want 503 naming make build", rec.Code, rec.Body.String())
	}
}

func assertIndex(t *testing.T, code int, body string, h http.Header) {
	t.Helper()
	if code != http.StatusOK || !strings.Contains(body, "<title>Predictably</title>") {
		t.Fatalf("got %d %q, want index.html", code, body)
	}
	if ct := h.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	if cc := h.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", cc)
	}
}
