package httpapi_test

import (
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/httpapi"
	"github.com/omarkohl/predictably/internal/store"
	"github.com/omarkohl/predictably/internal/store/storetest"
)

type testEnv struct {
	store   *store.Store
	handler http.Handler
}

func newTestEnv(t *testing.T) testEnv {
	t.Helper()
	s := storetest.New(t)
	a := app.New(s)
	return testEnv{
		store:   s,
		handler: httpapi.New(a, slog.New(slog.NewTextHandler(io.Discard, nil))),
	}
}
