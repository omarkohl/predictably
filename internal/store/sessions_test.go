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

func TestRemovingAPersonDeletesThePredictionsByAndAboutThem(t *testing.T) {
	s := storetest.New(t)
	created, err := s.CreateSession(t.Context(), domain.Session{
		Code: "abcde", Title: "T", State: domain.StateOpen, CreatedAt: time.Unix(0, 0),
		Questions: []domain.Question{{Title: "Q", Options: []domain.Option{{Label: "A"}, {Label: "B"}}}},
		Persons:   []domain.Person{{Name: "Ana", Device: "ana"}, {Name: "Ben", Device: "ben"}, {Name: "Cem", Device: "cem"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	q, ana, ben, cem := created.Questions[0], created.Persons[0], created.Persons[1], created.Persons[2]
	predict := func(device string, target int64) {
		t.Helper()
		_, _, err := s.UpdatePredictions(t.Context(), "abcde", device,
			func(_ domain.Session, mine domain.Predictions) (domain.Predictions, error) {
				mine.Values[domain.PredictionKey{Target: target, Question: q.ID, Option: q.Options[0].ID}] = "60"
				return mine, nil
			})
		if err != nil {
			t.Fatal(err)
		}
	}
	predict("ana", ben.ID)
	predict("ana", cem.ID)
	predict("ben", ana.ID)

	if _, err := s.UpdateSession(t.Context(), "abcde", func(cur domain.Session) (domain.Session, error) {
		cur.Persons = []domain.Person{cur.Persons[0], cur.Persons[2]}
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}

	if n, err := s.CountRows(t.Context(), "prediction"); err != nil || n != 1 {
		t.Errorf("prediction rows: %d (%v), want only Ana's about Cem", n, err)
	}
	if p, err := s.Predictions(t.Context(), ana.ID); err != nil || len(p.Values) != 1 {
		t.Errorf("Ana's predictions = %+v (%v), want the one about Cem", p, err)
	}
}

func TestAPersonKeepsTheTimeTheyWereAdded(t *testing.T) {
	s := storetest.New(t)
	t0 := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	if _, err := s.CreateSession(t.Context(), domain.Session{
		Code: "abcde", Title: "T", State: domain.StateOpen, CreatedAt: t0,
		Questions: []domain.Question{{Title: "Q", Options: []domain.Option{{Label: "A"}, {Label: "B"}}}},
		Persons:   []domain.Person{{Name: "Ana", AddedAt: t0}},
	}); err != nil {
		t.Fatal(err)
	}

	updated, err := s.UpdateSession(t.Context(), "abcde", func(cur domain.Session) (domain.Session, error) {
		cur.Persons[0].AddedAt = t0.Add(time.Hour)
		cur.Persons = append(cur.Persons, domain.Person{Name: "Ben", AddedAt: t0.Add(time.Minute)})
		return cur, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := updated.Persons; !got[0].AddedAt.Equal(t0) || !got[1].AddedAt.Equal(t0.Add(time.Minute)) {
		t.Errorf("added at %v and %v, want %v (never changes) and a minute later", got[0].AddedAt, got[1].AddedAt, t0)
	}
}
