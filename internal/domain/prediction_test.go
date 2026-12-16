package domain_test

import (
	"maps"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

func TestLockedPredictionsLeaveOutDraftsAboutPersonsWhoAnsweredAfterTheLock(t *testing.T) {
	t0 := time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
	s := openSession()
	s.Persons = []domain.Person{
		{ID: 31, Name: "Ana", AnswersLockedAt: t0},
		{ID: 32, Name: "Ben", AnswersLockedAt: t0},
		{ID: 33, Name: "Cem", AnswersLockedAt: t0.Add(2 * time.Minute)},
	}
	ben := domain.PredictionKey{Target: 32, Question: 1, Option: 1}
	cem := domain.PredictionKey{Target: 33, Question: 1, Option: 1}
	mine := domain.Predictions{Values: map[domain.PredictionKey]string{ben: "60", cem: "70"}, LockedAt: t0.Add(time.Minute)}

	got := domain.LockedPredictions(s, mine)
	if want := map[domain.PredictionKey]string{ben: "60"}; !maps.Equal(got, want) {
		t.Errorf("locked = %v, want %v", got, want)
	}
	if got := domain.LockedPredictions(s, domain.Predictions{Values: mine.Values}); len(got) != 0 {
		t.Errorf("locked without a lock = %v, want none", got)
	}
}
