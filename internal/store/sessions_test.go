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

func TestRemovingAPersonDeletesTheirAnswersOnly(t *testing.T) {
	s := storetest.New(t)
	created, err := s.CreateSession(t.Context(), domain.Session{
		Code: "abcde", Title: "T", State: domain.StateOpen, CreatedAt: time.Unix(0, 0),
		Questions: []domain.Question{{Title: "Q", Options: []domain.Option{{Label: "A"}, {Label: "B"}}}},
		Persons:   []domain.Person{{Name: "Ana"}, {Name: "Ben"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	q := created.Questions[0]
	_, err = s.UpdateSession(t.Context(), "abcde", func(cur domain.Session) (domain.Session, error) {
		cur.Persons[0].Answers = map[int64]int64{q.ID: q.Options[0].ID}
		cur.Persons[1].Answers = map[int64]int64{q.ID: q.Options[1].ID}
		return cur, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := s.UpdateSession(t.Context(), "abcde", func(cur domain.Session) (domain.Session, error) {
		cur.Persons = cur.Persons[:1]
		return cur, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if n, err := s.CountRows(t.Context(), "answer"); err != nil || n != 1 {
		t.Errorf("answer rows: %d (%v), want only Ana's", n, err)
	}
	if got := updated.Persons[0].Answers[q.ID]; got != q.Options[0].ID {
		t.Errorf("Ana's answer = %d, want %d", got, q.Options[0].ID)
	}
}
