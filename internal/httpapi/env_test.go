package httpapi_test

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/httpapi"
	"github.com/omarkohl/predictably/internal/store"
	"github.com/omarkohl/predictably/internal/store/storetest"
)

type testEnv struct {
	store   *store.Store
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
	s := storetest.New(t)
	a := app.New(s)
	return testEnv{
		store:   s,
		handler: httpapi.New(a, slog.New(slog.NewTextHandler(io.Discard, nil)), web),
	}
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return rec
}
