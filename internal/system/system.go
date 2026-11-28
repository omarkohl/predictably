// Package system implements the app's Clock and Random ports with the real
// clock and crypto/rand.
package system

import (
	"crypto/rand"
	"time"
)

type Clock struct{}

func (Clock) Now() time.Time {
	return time.Now().UTC()
}

type Random struct{}

func (Random) Bytes(n int) []byte {
	b := make([]byte, n)
	// Since Go 1.24, crypto/rand.Read never returns an error.
	_, _ = rand.Read(b)
	return b
}
