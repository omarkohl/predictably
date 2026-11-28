package system_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/system"
)

var (
	_ app.Clock  = system.Clock{}
	_ app.Random = system.Random{}
)

func TestClockReturnsTheCurrentTimeInUTC(t *testing.T) {
	before := time.Now()

	got := system.Clock{}.Now()

	if got.Before(before) || got.After(time.Now()) {
		t.Errorf("Now() = %v, not between %v and now", got, before)
	}
	if got.Location() != time.UTC {
		t.Errorf("location = %v, want UTC", got.Location())
	}
}

func TestRandomReturnsFreshBytes(t *testing.T) {
	r := system.Random{}

	a, b := r.Bytes(32), r.Bytes(32)

	if len(a) != 32 || len(b) != 32 {
		t.Fatalf("lengths %d and %d, want 32", len(a), len(b))
	}
	if bytes.Equal(a, b) {
		t.Error("two calls returned the same bytes")
	}
}
