// Package storetest gives integration tests a fresh, migrated SQLite file.
package storetest

import (
	"path/filepath"
	"testing"

	"github.com/omarkohl/predictably/internal/store"
)

func New(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "predictably.db"))
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}
