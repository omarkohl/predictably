package domain_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

func TestCodeUsesOnlyUnambiguousCharacters(t *testing.T) {
	seen := map[string]bool{}
	for i := range 2000 {
		b := [8]byte{byte(i), byte(i >> 8), byte(i * 7), 3, byte(i * 13), 0, 9, byte(i >> 3)}

		code := domain.Code(b)

		if len(code) != domain.CodeLength {
			t.Fatalf("code %q has length %d, want %d", code, len(code), domain.CodeLength)
		}
		if strings.ContainsAny(code, "01ilo"+strings.ToUpper("abcdefghijklmnopqrstuvwxyz")) {
			t.Fatalf("code %q contains an ambiguous or upper-case character", code)
		}
		seen[code] = true
	}
	if len(seen) < 1990 {
		t.Errorf("2000 different inputs gave only %d different codes", len(seen))
	}
}

func validSession() domain.Session {
	return domain.Session{
		Title: "Newcomb night",
		Questions: []domain.Question{{
			Title:   "One box or two?",
			Options: []domain.Option{{Label: "One box"}, {Label: "Two boxes"}},
		}},
		Persons: []domain.Person{{Name: "Ana"}, {Name: "Ben"}},
	}
}

func TestNormalizeTrimsText(t *testing.T) {
	s := validSession()
	s.Title = "  Newcomb night \n"
	s.Questions[0].Title = " One box or two? "
	s.Questions[0].Description = "  Some *Markdown*  \n"
	s.Questions[0].Options[0].Label = " One box"
	s.Persons[1].Name = "Ben  "

	got, err := domain.Normalize(s)
	if err != nil {
		t.Fatal(err)
	}

	q := got.Questions[0]
	if got.Title != "Newcomb night" || q.Title != "One box or two?" || q.Description != "Some *Markdown*" ||
		q.Options[0].Label != "One box" || got.Persons[1].Name != "Ben" {
		t.Errorf("not trimmed: %+v", got)
	}
}

func TestNormalizeAcceptsASessionWithoutPersons(t *testing.T) {
	s := validSession()
	s.Persons = nil

	if _, err := domain.Normalize(s); err != nil {
		t.Errorf("got %v, want no error: persons can be added later", err)
	}
}

func TestNormalizeRefusesAnInvalidSession(t *testing.T) {
	options := func(n int) []domain.Option {
		var o []domain.Option
		for i := range n {
			o = append(o, domain.Option{Label: string(rune('A' + i))})
		}
		return o
	}
	tests := []struct {
		name   string
		change func(*domain.Session)
		want   string
	}{
		{"no title", func(s *domain.Session) { s.Title = "  " }, "The session needs a title."},
		{"long title", func(s *domain.Session) { s.Title = strings.Repeat("ä", 121) }, "The session title can have at most 120 characters."},
		{"no questions", func(s *domain.Session) { s.Questions = nil }, "Add at least one question."},
		{"question without title", func(s *domain.Session) {
			s.Questions = append(s.Questions, domain.Question{Title: " ", Options: options(2)})
		}, "Question 2 needs a title."},
		{"long question title", func(s *domain.Session) { s.Questions[0].Title = strings.Repeat("x", 201) }, "Question 1: the title can have at most 200 characters."},
		{"long description", func(s *domain.Session) { s.Questions[0].Description = strings.Repeat("x", 5001) }, "Question 1: the description can have at most 5000 characters."},
		{"one option", func(s *domain.Session) { s.Questions[0].Options = options(1) }, "Question 1 needs at least 2 options."},
		{"nine options", func(s *domain.Session) { s.Questions[0].Options = options(9) }, "Question 1 can have at most 8 options."},
		{"empty option", func(s *domain.Session) { s.Questions[0].Options[1].Label = "" }, "Question 1: option 2 needs a label."},
		{"long option", func(s *domain.Session) { s.Questions[0].Options[1].Label = strings.Repeat("x", 81) }, "Question 1: option 2 can have at most 80 characters."},
		{"same option twice", func(s *domain.Session) { s.Questions[0].Options[1].Label = "one BOX " }, `Question 1 has the option "one BOX" twice.`},
		{"empty name", func(s *domain.Session) { s.Persons[0].Name = " " }, "Person 1 needs a name."},
		{"long name", func(s *domain.Session) { s.Persons[0].Name = strings.Repeat("x", 51) }, "Person 1: the name can have at most 50 characters."},
		{"same name twice", func(s *domain.Session) { s.Persons = append(s.Persons, domain.Person{Name: "ana"}) }, `The name "ana" is in the list twice.`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := validSession()
			tt.change(&s)

			_, err := domain.Normalize(s)

			var invalid domain.InvalidError
			if !errors.As(err, &invalid) || err.Error() != tt.want {
				t.Errorf("got %v, want InvalidError %q", err, tt.want)
			}
		})
	}
}

func storedSession() domain.Session {
	return domain.Session{
		ID: 7, Code: "k7m2p", State: domain.StateDraft, CreatedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		Title: "Newcomb night",
		Questions: []domain.Question{
			{ID: 1, Title: "Q1", Options: []domain.Option{{ID: 11, Label: "A"}, {ID: 12, Label: "B"}}},
			{ID: 2, Title: "Q2", Options: []domain.Option{{ID: 21, Label: "C"}, {ID: 22, Label: "D"}}},
		},
		Persons: []domain.Person{{ID: 31, Name: "Ana"}},
	}
}

func TestEditKeepsTheIdentityAndTakesTheNewContent(t *testing.T) {
	current := storedSession()
	input := domain.Session{
		ID: 99, Code: "zzzzz", State: domain.StateRevealed,
		Title: " Renamed ",
		Questions: []domain.Question{
			{ID: 2, Title: "Q2", Options: []domain.Option{{ID: 22, Label: "D"}, {Label: "New"}, {ID: 21, Label: "C"}}},
			{Title: "Q3", Options: []domain.Option{{Label: "E"}, {Label: "F"}}},
		},
		Persons: []domain.Person{{Name: "Ben"}, {ID: 31, Name: "Ana"}},
	}

	got, err := domain.Edit(current, input, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != 7 || got.Code != "k7m2p" || got.State != domain.StateDraft || !got.CreatedAt.Equal(current.CreatedAt) {
		t.Errorf("identity changed: %+v", got)
	}
	if got.Title != "Renamed" || len(got.Questions) != 2 || got.Questions[0].Options[1].Label != "New" || got.Persons[0].Name != "Ben" {
		t.Errorf("content not taken: %+v", got)
	}
}

func TestEditRefusesIDsThatAreNotPartOfTheSession(t *testing.T) {
	tests := []struct {
		name   string
		change func(*domain.Session)
	}{
		{"unknown question", func(s *domain.Session) { s.Questions[0].ID = 5 }},
		{"question twice", func(s *domain.Session) { s.Questions[1].ID = 1 }},
		{"option of another question", func(s *domain.Session) { s.Questions[0].Options[0].ID = 21 }},
		{"option twice", func(s *domain.Session) { s.Questions[0].Options[1].ID = 11 }},
		{"unknown person", func(s *domain.Session) { s.Persons[0].ID = 11 }},
		{"person twice", func(s *domain.Session) {
			s.Persons = append(s.Persons, domain.Person{ID: 31, Name: "Other"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := storedSession()
			tt.change(&input)

			_, err := domain.Edit(storedSession(), input, time.Time{})

			var invalid domain.InvalidError
			if !errors.As(err, &invalid) || err.Error() != "This session was changed elsewhere. Reload the page." {
				t.Errorf("got %v, want the InvalidError that asks for a reload", err)
			}
		})
	}
}

func TestEditRefusesASessionThatHasEnded(t *testing.T) {
	for _, state := range []domain.State{domain.StateEnded, domain.StateRevealed} {
		current := storedSession()
		current.State = state

		if _, err := domain.Edit(current, storedSession(), time.Time{}); !errors.Is(err, domain.ErrNotEditable) {
			t.Errorf("%s: got %v, want ErrNotEditable", state, err)
		}
	}
}

func openSession() domain.Session {
	s := storedSession()
	s.State = domain.StateOpen
	return s
}

func TestEditOfAnOpenSessionTakesTextFixesAndPersonChanges(t *testing.T) {
	input := openSession()
	input.Title = "Newcomb night, fixed"
	input.Questions[0].Title = "Q1 fixed"
	input.Questions[0].Description = "Now with a description"
	input.Questions[1].Options[1].Label = "D fixed"
	input.Persons = []domain.Person{{ID: 31, Name: "Anna"}, {Name: "Late Ben"}}

	now := time.Date(2026, 11, 28, 21, 0, 0, 0, time.UTC)
	got, err := domain.Edit(openSession(), input, now)
	if err != nil {
		t.Fatal(err)
	}

	if got.State != domain.StateOpen || got.Title != "Newcomb night, fixed" || got.Questions[0].Title != "Q1 fixed" ||
		got.Questions[0].Description != "Now with a description" || got.Questions[1].Options[1].Label != "D fixed" {
		t.Errorf("text fixes not taken: %+v", got)
	}
	if len(got.Persons) != 2 || got.Persons[0].Name != "Anna" || got.Persons[1].Name != "Late Ben" {
		t.Errorf("persons = %+v", got.Persons)
	}
	if !got.Persons[0].AddedAt.IsZero() || !got.Persons[1].AddedAt.Equal(now) {
		t.Errorf("added at %v and %v, want Ana unchanged and Late Ben now", got.Persons[0].AddedAt, got.Persons[1].AddedAt)
	}
}

func TestEditOfAnOpenSessionDeletesAPerson(t *testing.T) {
	input := openSession()
	input.Persons = nil

	got, err := domain.Edit(openSession(), input, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Persons) != 0 {
		t.Errorf("persons = %+v, want none", got.Persons)
	}
}

func TestEditOfAnOpenSessionRefusesStructuralChanges(t *testing.T) {
	tests := []struct {
		name   string
		change func(*domain.Session)
	}{
		{"add a question", func(s *domain.Session) {
			s.Questions = append(s.Questions, domain.Question{Title: "Q3", Options: []domain.Option{{Label: "E"}, {Label: "F"}}})
		}},
		{"remove a question", func(s *domain.Session) { s.Questions = s.Questions[:1] }},
		{"reorder questions", func(s *domain.Session) { s.Questions[0], s.Questions[1] = s.Questions[1], s.Questions[0] }},
		{"add an option", func(s *domain.Session) {
			s.Questions[0].Options = append(s.Questions[0].Options, domain.Option{Label: "New"})
		}},
		{"remove an option", func(s *domain.Session) {
			s.Questions[1].Options = append(s.Questions[1].Options[:1], domain.Option{Label: "D"})
		}},
		{"reorder options", func(s *domain.Session) {
			o := s.Questions[0].Options
			o[0], o[1] = o[1], o[0]
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := openSession()
			tt.change(&input)

			_, err := domain.Edit(openSession(), input, time.Time{})

			var invalid domain.InvalidError
			if !errors.As(err, &invalid) || !strings.Contains(err.Error(), "Duplicate the session") {
				t.Errorf("got %v, want an InvalidError that points to Duplicate", err)
			}
		})
	}
}

func TestChangeStateFollowsTheAllowedTransitions(t *testing.T) {
	allowed := map[domain.State][]domain.State{
		domain.StateDraft:    {domain.StateOpen},
		domain.StateOpen:     {domain.StateEnded},
		domain.StateEnded:    {domain.StateOpen, domain.StateRevealed},
		domain.StateRevealed: {domain.StateEnded},
	}
	all := []domain.State{domain.StateDraft, domain.StateOpen, domain.StateEnded, domain.StateRevealed}
	for _, from := range all {
		if got := domain.NextStates(from); !slices.Equal(got, allowed[from]) {
			t.Errorf("NextStates(%s) = %v, want %v", from, got, allowed[from])
		}
		for _, to := range all {
			current := storedSession()
			current.State = from

			got, err := domain.ChangeState(current, from, to)

			if slices.Contains(allowed[from], to) {
				if err != nil || got.State != to || got.Title != current.Title || len(got.Persons) != 1 {
					t.Errorf("%s -> %s: got %+v, %v", from, to, got, err)
				}
			} else if !errors.Is(err, domain.ErrStateChange) {
				t.Errorf("%s -> %s: got %v, want ErrStateChange", from, to, err)
			}
		}
	}
}

func TestChangeStateRefusesAStaleStartingState(t *testing.T) {
	current := storedSession()
	current.State = domain.StateRevealed

	if _, err := domain.ChangeState(current, domain.StateOpen, domain.StateEnded); !errors.Is(err, domain.ErrStateChange) {
		t.Errorf("got %v, want ErrStateChange", err)
	}
}

func TestChangeStateRefusesAnUnknownState(t *testing.T) {
	_, err := domain.ChangeState(storedSession(), domain.StateDraft, "archived")

	var invalid domain.InvalidError
	if !errors.As(err, &invalid) {
		t.Errorf("got %v, want InvalidError", err)
	}
}

func TestDuplicateCopiesTheContentAsANewDraft(t *testing.T) {
	original := storedSession()
	original.State = domain.StateRevealed
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	got := domain.Duplicate(original, now)

	if got.ID != 0 || got.Code != "" || got.State != domain.StateDraft || !got.CreatedAt.Equal(now) {
		t.Errorf("identity: %+v", got)
	}
	if got.Title != "Newcomb night (copy)" {
		t.Errorf("title = %q", got.Title)
	}
	if len(got.Questions) != 2 || got.Questions[1].Options[0].Label != "C" || got.Persons[0].Name != "Ana" {
		t.Errorf("content not copied: %+v", got)
	}
	for _, q := range got.Questions {
		for _, o := range q.Options {
			if q.ID != 0 || o.ID != 0 {
				t.Errorf("copied an ID: %+v", got)
			}
		}
	}
	if got.Persons[0].ID != 0 || !got.Persons[0].AddedAt.Equal(now) {
		t.Errorf("copied a person ID: %+v", got.Persons)
	}
	got.Questions[0].Options[0].Label = "changed"
	if original.Questions[0].Options[0].Label != "A" {
		t.Error("the copy shares options with the original")
	}
}

func TestDuplicateKeepsALongTitleWithinTheLimit(t *testing.T) {
	original := storedSession()
	original.Title = strings.Repeat("ü", 120)

	got := domain.Duplicate(original, time.Time{})

	if _, err := domain.Normalize(got); err != nil {
		t.Errorf("the copy is not valid: %v", err)
	}
	if !strings.HasSuffix(got.Title, " (copy)") {
		t.Errorf("title = %q", got.Title)
	}
}
