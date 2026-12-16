package app

import (
	"context"
	"time"
)

// Clock is the only source of the current time (ADR 0002).
type Clock interface {
	Now() time.Time
}

// Random is the only source of randomness (ADR 0002).
type Random interface {
	Bytes(n int) []byte
}

type Store interface {
	Ping(ctx context.Context) error
	Secret(ctx context.Context, name string, candidate []byte) ([]byte, error)
}
