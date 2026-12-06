package app

import (
	"errors"
	"slices"
	"sync"
	"time"
)

var (
	ErrTooManyTries  = errors.New("too many wrong codes for this name: wait 10 minutes and try again")
	ErrTooManyLogins = errors.New("too many wrong passwords: wait a minute and try again")
)

const (
	maxCodeTries  = 5
	codeTryWindow = 10 * time.Minute
	maxLogins     = 5
	loginWindow   = time.Minute
)

// tries lives in memory: a restart clears it, which only gives a guesser a
// fresh set of tries.
type tries struct {
	max    int
	window time.Duration
	mu     sync.Mutex
	failed map[int64][]time.Time
}

// take counts a try before the secret is checked, so parallel requests cannot
// all pass the limit; forgive gives back a try that was not a wrong guess.
func (c *tries) take(key int64, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	recent := c.recent(key, now)
	if len(recent) >= c.max {
		return false
	}
	if c.failed == nil {
		c.failed = map[int64][]time.Time{}
	}
	c.failed[key] = append(recent, now)
	return true
}

func (c *tries) forgive(key int64, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tried := c.failed[key]
	if i := slices.IndexFunc(tried, at.Equal); i >= 0 {
		c.failed[key] = slices.Delete(tried, i, i+1)
	}
}

func (c *tries) recent(key int64, now time.Time) []time.Time {
	kept := slices.DeleteFunc(c.failed[key], func(at time.Time) bool { return !now.Before(at.Add(c.window)) })
	if len(kept) == 0 {
		delete(c.failed, key)
		return nil
	}
	c.failed[key] = kept
	return kept
}
