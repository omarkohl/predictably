package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/omarkohl/predictably/internal/store"
)

func TestOpenCreatesADatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "predictably.db")

	s, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	if err := s.Ping(context.Background()); err != nil {
		t.Errorf("ping: %v", err)
	}
}

func TestOpenReopensAnExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "predictably.db")
	s, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, err = store.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
}
