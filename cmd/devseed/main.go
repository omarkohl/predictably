// Command devseed fills an empty development database with example sessions.
// It is for make dev only and is not part of the image.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/devseed"
	"github.com/omarkohl/predictably/internal/fake"
	"github.com/omarkohl/predictably/internal/store"
	"github.com/omarkohl/predictably/internal/system"
)

func main() {
	if err := run(context.Background(), os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "devseed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string) error {
	dataDir, password := getenv("DATA_DIR"), getenv("ADMIN_PASSWORD")
	if dataDir == "" || password == "" {
		return errors.New("set DATA_DIR and ADMIN_PASSWORD")
	}
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return fmt.Errorf("create DATA_DIR: %w", err)
	}
	s, err := store.Open(ctx, filepath.Join(dataDir, "predictably.db"))
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer func() { _ = s.Close() }()

	// The cookie secret is created here from real randomness, so the seeded
	// one below cannot make it predictable.
	if _, err := app.New(ctx, app.Config{Store: s, Clock: system.Clock{}, Random: system.Random{}, AdminPassword: password}); err != nil {
		return fmt.Errorf("start app: %w", err)
	}
	a, err := app.New(ctx, app.Config{
		Store:         s,
		Clock:         fake.NewClock(time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC)),
		Random:        fake.NewRandom(1),
		AdminPassword: password,
	})
	if err != nil {
		return fmt.Errorf("start seeding app: %w", err)
	}
	created, err := devseed.Seed(ctx, a, password)
	if err != nil {
		return fmt.Errorf("seed (a partial seed stays: delete %s and retry): %w", dataDir, err)
	}
	if created {
		fmt.Println("devseed: created one session in each state")
	}
	return nil
}
