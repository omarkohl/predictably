package fake_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/fake"
)

var (
	_ app.Clock  = (*fake.Clock)(nil)
	_ app.Random = (*fake.Random)(nil)
)

func TestClockStartsAtTheGivenTimeAndAdvances(t *testing.T) {
	start := time.Date(2026, 3, 14, 19, 0, 0, 0, time.UTC)
	c := fake.NewClock(start)

	if got := c.Now(); !got.Equal(start) {
		t.Errorf("Now() = %v, want %v", got, start)
	}
	c.Advance(90 * time.Second)
	if got, want := c.Now(), start.Add(90*time.Second); !got.Equal(want) {
		t.Errorf("Now() after Advance = %v, want %v", got, want)
	}
}

func TestRandomRepeatsTheSequenceForTheSameSeed(t *testing.T) {
	a, b := fake.NewRandom(42), fake.NewRandom(42)

	first, second := a.Bytes(16), b.Bytes(16)

	if len(first) != 16 {
		t.Fatalf("len = %d, want 16", len(first))
	}
	if !bytes.Equal(first, second) {
		t.Errorf("same seed gave %x and %x", first, second)
	}
	if bytes.Equal(first, a.Bytes(16)) {
		t.Error("consecutive calls returned the same bytes")
	}
	if bytes.Equal(first, fake.NewRandom(7).Bytes(16)) {
		t.Error("different seeds returned the same bytes")
	}
}
