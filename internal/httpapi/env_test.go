package httpapi_test

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/fake"
	"github.com/omarkohl/predictably/internal/httpapi"
	"github.com/omarkohl/predictably/internal/store"
	"github.com/omarkohl/predictably/internal/store/storetest"
)

const testPassword = "correct horse"

type testEnv struct {
	store   *store.Store
	clock   *fake.Clock
	handler http.Handler
}

var testWeb = fstest.MapFS{
	"index.html":            {Data: []byte("<!doctype html><title>Predictably</title>")},
	"assets/index-abc12.js": {Data: []byte("console.log(1)")},
	"favicon.svg":           {Data: []byte("<svg></svg>")},
}

func newTestEnv(t *testing.T) testEnv {
	t.Helper()
	return newTestEnvWithWeb(t, testWeb)
}

func newTestEnvWithWeb(t *testing.T, web fs.FS) testEnv {
	t.Helper()
	return newTestEnvFor(t, storetest.New(t), testPassword, web, fake.NewRandom(1))
}

func newTestEnvWithRandom(t *testing.T, s *store.Store, random app.Random) testEnv {
	t.Helper()
	return newTestEnvFor(t, s, testPassword, testWeb, random)
}

func newTestEnvFor(t *testing.T, s *store.Store, password string, web fs.FS, random app.Random) testEnv {
	t.Helper()
	clock := fake.NewClock(time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC))
	a, err := app.New(t.Context(), app.Config{
		Store:         s,
		Clock:         clock,
		Random:        random,
		AdminPassword: password,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	return testEnv{
		store:   s,
		clock:   clock,
		handler: httpapi.New(a, slog.New(slog.NewTextHandler(io.Discard, nil)), web),
	}
}

// restart gives the restarted app other random bytes, as a real restart would.
func restart(t *testing.T, env testEnv, password string) testEnv {
	t.Helper()
	return newTestEnvFor(t, env.store, password, testWeb, fake.NewRandom(2))
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, h, http.MethodGet, path, "")
}

func send(t *testing.T, h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
