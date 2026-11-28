// Package app holds one function per user intention. It reaches the outside
// world only through the ports in ports.go.
package app

import (
	"context"
	"fmt"
)

type App struct {
	store Store
}

func New(store Store) *App {
	return &App{store: store}
}

func (a *App) Health(ctx context.Context) error {
	if err := a.store.Ping(ctx); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}
