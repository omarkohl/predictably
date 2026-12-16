package domain_test

import (
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

func TestAnswerCountsCountOnlyLockedAnswersPerOption(t *testing.T) {
	draft := person(4, 11, time.Time{})
	draft.Answers[yesNo.ID] = 11
	s := domain.Session{Questions: []domain.Question{yesNo, threeWays}, Persons: []domain.Person{
		person(1, 11, scoringT0), person(2, 12, scoringT0), person(3, 11, scoringT0), draft,
	}}

	got := domain.AnswerCounts(s)

	if got[yesNo.ID][11] != 2 || got[yesNo.ID][12] != 1 || len(got[threeWays.ID]) != 0 {
		t.Errorf("counts = %v, want 2 × option 11, 1 × option 12, none for the unanswered question", got)
	}
}

func TestLockedAnswersLeaveOutPersonsWithDraftsOnly(t *testing.T) {
	draft := person(2, 11, time.Time{})
	draft.Answers[yesNo.ID] = 12
	s := domain.Session{Questions: []domain.Question{yesNo}, Persons: []domain.Person{person(1, 11, scoringT0), draft}}

	got := domain.LockedAnswers(s)

	if len(got) != 1 || got[1][yesNo.ID] != 11 {
		t.Errorf("locked answers = %v, want only person 1 with option 11", got)
	}
}
