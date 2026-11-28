package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/omarkohl/predictably/internal/fake"
	"github.com/omarkohl/predictably/internal/store"
)

func TestTheSeededDatabaseKeepsAnUnpredictableCookieSecret(t *testing.T) {
	dir := t.TempDir()
	env := map[string]string{"DATA_DIR": dir, "ADMIN_PASSWORD": "dev"}
	if err := run(t.Context(), func(k string) string { return env[k] }); err != nil {
		t.Fatalf("run: %v", err)
	}

	s, err := store.Open(t.Context(), filepath.Join(dir, "predictably.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	seeded := fake.NewRandom(1).Bytes(32)
	secret, err := s.Secret(t.Context(), "admin-session", seeded)
	if err != nil {
		t.Fatalf("secret: %v", err)
	}
	if bytes.Equal(secret, seeded) {
		t.Error("the cookie secret came from the seeded generator; it must come from real randomness")
	}
}
