package devseed_test

import (
	"slices"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/devseed"
	"github.com/omarkohl/predictably/internal/domain"
	"github.com/omarkohl/predictably/internal/fake"
	"github.com/omarkohl/predictably/internal/store/storetest"
)

const password = "dev"

func newApp(t *testing.T) *app.App {
	t.Helper()
	a, err := app.New(t.Context(), app.Config{
		Store:         storetest.New(t),
		Clock:         fake.NewClock(time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC)),
		Random:        fake.NewRandom(1),
		AdminPassword: password,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	return a
}

func seededSessions(t *testing.T, a *app.App) (string, []domain.SessionSummary) {
	t.Helper()
	admin, err := a.LogIn(password)
	if err != nil {
		t.Fatalf("log in: %v", err)
	}
	list, err := a.ListSessions(t.Context(), admin.Token)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	return admin.Token, list
}

func codeIn(t *testing.T, list []domain.SessionSummary, state domain.State) string {
	t.Helper()
	i := slices.IndexFunc(list, func(s domain.SessionSummary) bool { return s.State == state })
	if i < 0 {
		t.Fatalf("no %s session in %v", state, list)
	}
	return list[i].Code
}

func TestSeedCreatesOneSessionInEachStateWithProgressAndResults(t *testing.T) {
	a := newApp(t)
	created, err := devseed.Seed(t.Context(), a, password)
	if err != nil || !created {
		t.Fatalf("seed: created %v, %v", created, err)
	}

	token, list := seededSessions(t, a)
	var states []domain.State
	for _, s := range list {
		states = append(states, s.State)
	}
	slices.Sort(states)
	want := []domain.State{domain.StateDraft, domain.StateEnded, domain.StateOpen, domain.StateRevealed}
	if !slices.Equal(states, want) {
		t.Fatalf("states = %v, want one of each: %v", states, want)
	}

	overview, err := a.Overview(t.Context(), token, codeIn(t, list, domain.StateOpen))
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	var answered, predicted, free int
	for _, p := range overview.Persons {
		if p.Answered {
			answered++
		}
		if p.Predicted {
			predicted++
		}
		if !p.Claimed {
			free++
		}
	}
	if answered < 2 || predicted < 1 || free < 1 {
		t.Errorf("open session: %d answered, %d predicted, %d free names; want some of each to try the app",
			answered, predicted, free)
	}

	results, err := a.AdminResults(t.Context(), token, codeIn(t, list, domain.StateRevealed))
	if err != nil {
		t.Fatalf("results: %v", err)
	}
	if len(results.Results.Ranking) < 3 {
		t.Errorf("revealed session ranks %d persons, want at least 3", len(results.Results.Ranking))
	}
}

func TestSeedLeavesADatabaseWithSessionsAlone(t *testing.T) {
	a := newApp(t)
	if _, err := devseed.Seed(t.Context(), a, password); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	created, err := devseed.Seed(t.Context(), a, password)
	if err != nil || created {
		t.Fatalf("second seed: created %v, %v; want no change", created, err)
	}
	if _, list := seededSessions(t, a); len(list) != 4 {
		t.Errorf("got %d sessions after seeding twice, want 4", len(list))
	}
}

func TestSeedIsTheSameOnEveryFreshDatabase(t *testing.T) {
	codes := func() []string {
		a := newApp(t)
		if _, err := devseed.Seed(t.Context(), a, password); err != nil {
			t.Fatalf("seed: %v", err)
		}
		_, list := seededSessions(t, a)
		var out []string
		for _, s := range list {
			out = append(out, s.Code+" "+s.Title)
		}
		return out
	}
	if first, second := codes(), codes(); !slices.Equal(first, second) {
		t.Errorf("two seeds differ: %v and %v", first, second)
	}
}
