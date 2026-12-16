// Package fake implements the app's Clock and Random ports deterministically
// for tests and dev seed data.
package fake

import (
	"encoding/binary"
	"sync"
	"time"
)

type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func NewClock(start time.Time) *Clock {
	return &Clock{now: start}
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// Random is a splitmix64 generator: the same seed gives the same bytes.
type Random struct {
	mu    sync.Mutex
	state uint64
}

func NewRandom(seed uint64) *Random {
	return &Random{state: seed}
}

func (r *Random) Bytes(n int) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	b := make([]byte, 0, n+8)
	for len(b) < n {
		r.state += 0x9e3779b97f4a7c15
		z := r.state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		b = binary.LittleEndian.AppendUint64(b, z^(z>>31))
	}
	return b[:n]
}
