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

func TestSecretKeepsTheFirstValueAcrossReopens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "predictably.db")
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	first, err := s.Secret(t.Context(), "key", []byte("first"))
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	again, err := s.Secret(t.Context(), "key", []byte("second"))
	if err != nil {
		t.Fatalf("again: %v", err)
	}

	if string(first) != "first" || string(again) != "first" {
		t.Errorf("got %q then %q, want first both times", first, again)
	}
}
