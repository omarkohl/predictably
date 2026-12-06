package app

import (
	"errors"
	"slices"
	"sync"
	"time"
)

var ErrTooManyTries = errors.New("too many wrong codes for this name: wait 10 minutes and try again")

const (
	maxCodeTries  = 5
	codeTryWindow = 10 * time.Minute
)

// codeTries lives in memory: a restart clears it, which only gives a guesser
// a fresh 5 tries out of 10,000 codes.
type codeTries struct {
	mu     sync.Mutex
	failed map[int64][]time.Time
}

// take counts a try before the code is checked, so parallel requests cannot
// all pass the limit; forgive gives back a try that was not a wrong code.
func (c *codeTries) take(personID int64, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	recent := c.recent(personID, now)
	if len(recent) >= maxCodeTries {
		return false
	}
	if c.failed == nil {
		c.failed = map[int64][]time.Time{}
	}
	c.failed[personID] = append(recent, now)
	return true
}

func (c *codeTries) forgive(personID int64, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tries := c.failed[personID]
	if i := slices.IndexFunc(tries, at.Equal); i >= 0 {
		c.failed[personID] = slices.Delete(tries, i, i+1)
	}
}

func (c *codeTries) recent(personID int64, now time.Time) []time.Time {
	kept := slices.DeleteFunc(c.failed[personID], func(at time.Time) bool { return !now.Before(at.Add(codeTryWindow)) })
	if len(kept) == 0 {
		delete(c.failed, personID)
		return nil
	}
	c.failed[personID] = kept
	return kept
}
