// Package app holds one function per user intention. It reaches the outside
// world only through the ports in ports.go.
package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
)

type Config struct {
	Store         Store
	Clock         Clock
	Random        Random
	AdminPassword string
}

type App struct {
	store         Store
	clock         Clock
	random        Random
	adminPassword [sha256.Size]byte
	sessionKey    []byte
	codeTries     *tries
	loginTries    *tries
}

func New(ctx context.Context, cfg Config) (*App, error) {
	secret, err := cfg.Store.Secret(ctx, "admin-session", cfg.Random.Bytes(32))
	if err != nil {
		return nil, fmt.Errorf("admin session secret: %w", err)
	}
	// Keying the cookies with the password too logs every admin out when it changes.
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(cfg.AdminPassword))
	return &App{
		store:         cfg.Store,
		clock:         cfg.Clock,
		random:        cfg.Random,
		adminPassword: sha256.Sum256([]byte(cfg.AdminPassword)),
		sessionKey:    mac.Sum(nil),
		codeTries:     &tries{max: maxCodeTries, window: codeTryWindow},
		loginTries:    &tries{max: maxLogins, window: loginWindow},
	}, nil
}

func (a *App) Health(ctx context.Context) error {
	if err := a.store.Ping(ctx); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}
