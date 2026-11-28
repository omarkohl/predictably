package app

import (
	"context"
	"errors"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

// Clock is the only source of the current time (ADR 0002).
type Clock interface {
	Now() time.Time
}

// Random is the only source of randomness (ADR 0002).
type Random interface {
	Bytes(n int) []byte
}

var (
	ErrNotFound  = errors.New("session not found")
	ErrCodeTaken = errors.New("session code already used")
)

// Store methods each run in one transaction. Missing sessions are ErrNotFound;
// CreateSession returns ErrCodeTaken for a code that was ever used.
type Store interface {
	Ping(ctx context.Context) error
	Secret(ctx context.Context, name string, candidate []byte) ([]byte, error)

	CreateSession(ctx context.Context, s domain.Session) (domain.Session, error)
	ListSessions(ctx context.Context) ([]domain.SessionSummary, error)
	SessionByCode(ctx context.Context, code string) (domain.Session, error)
	UpdateSession(ctx context.Context, code string, change func(domain.Session) (domain.Session, error)) (domain.Session, error)
	DeleteSession(ctx context.Context, code string) error
}
