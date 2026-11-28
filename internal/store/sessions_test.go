package store_test

import (
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
	"github.com/omarkohl/predictably/internal/store/storetest"
)

func TestDeletingASessionDeletesItsQuestionsOptionsAndPersons(t *testing.T) {
	s := storetest.New(t)
	session := domain.Session{
		Code: "abcde", Title: "T", State: domain.StateDraft, CreatedAt: time.Unix(0, 0),
		Questions: []domain.Question{{Title: "Q", Options: []domain.Option{{Label: "A"}, {Label: "B"}}}},
		Persons:   []domain.Person{{Name: "Ana"}},
	}
	if _, err := s.CreateSession(t.Context(), session); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteSession(t.Context(), "abcde"); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{"session", "question", "question_option", "person"} {
		n, err := s.CountRows(t.Context(), table)
		if err != nil || n != 0 {
			t.Errorf("%s: %d rows (%v), want 0", table, n, err)
		}
	}
}
