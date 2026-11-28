package domain

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type State string

const (
	StateDraft    State = "draft"
	StateOpen     State = "open"
	StateEnded    State = "ended"
	StateRevealed State = "revealed"
)

type Session struct {
	ID        int64
	Code      string
	Title     string
	State     State
	CreatedAt time.Time
	Questions []Question
	Persons   []Person
}

type Question struct {
	ID          int64
	Title       string
	Description string
	Options     []Option
}

type Option struct {
	ID    int64
	Label string
}

type Person struct {
	ID   int64
	Name string
}

type SessionSummary struct {
	Code      string
	Title     string
	State     State
	CreatedAt time.Time
	Questions int
	Persons   int
}

const (
	MinOptions        = 2
	MaxOptions        = 8
	maxTitle          = 120
	maxQuestionTitle  = 200
	maxDescription    = 5000
	maxOptionLabel    = 80
	maxPersonName     = 50
	duplicateTitleEnd = " (copy)"
)

var ErrNotEditable = errors.New("only a draft session can be edited")

// InvalidError says in words the admin understands what to fix.
type InvalidError struct {
	message string
}

func (e InvalidError) Error() string {
	return e.message
}

// Unknown IDs come from a form loaded before another tab changed the session.
var errChangedElsewhere = InvalidError{message: "This session was changed elsewhere. Reload the page."}

func invalid(format string, args ...any) error {
	return InvalidError{message: fmt.Sprintf(format, args...)}
}

const (
	codeAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"
	CodeLength   = 5
)

// Code turns random bytes into a short code without 0/O, 1/l/I. The modulo
// bias over 64 bits is far too small to matter.
func Code(random [8]byte) string {
	n := binary.LittleEndian.Uint64(random[:])
	code := make([]byte, CodeLength)
	for i := range code {
		code[i] = codeAlphabet[n%uint64(len(codeAlphabet))]
		n /= uint64(len(codeAlphabet))
	}
	return string(code)
}

func Normalize(s Session) (Session, error) {
	s.Title = strings.TrimSpace(s.Title)
	if err := checkText(s.Title, maxTitle, "The session needs a title.", "The session title"); err != nil {
		return Session{}, err
	}
	if len(s.Questions) == 0 {
		return Session{}, invalid("Add at least one question.")
	}
	questions := make([]Question, len(s.Questions))
	for i, q := range s.Questions {
		nq, err := normalizeQuestion(i+1, q)
		if err != nil {
			return Session{}, err
		}
		questions[i] = nq
	}
	s.Questions = questions

	persons := make([]Person, len(s.Persons))
	seen := map[string]bool{}
	for i, p := range s.Persons {
		p.Name = strings.TrimSpace(p.Name)
		if err := checkText(p.Name, maxPersonName, fmt.Sprintf("Person %d needs a name.", i+1),
			fmt.Sprintf("Person %d: the name", i+1)); err != nil {
			return Session{}, err
		}
		key := strings.ToLower(p.Name)
		if seen[key] {
			return Session{}, invalid("The name %q is in the list twice.", p.Name)
		}
		seen[key] = true
		persons[i] = p
	}
	s.Persons = persons
	return s, nil
}

func normalizeQuestion(n int, q Question) (Question, error) {
	q.Title = strings.TrimSpace(q.Title)
	q.Description = strings.TrimSpace(q.Description)
	if err := checkText(q.Title, maxQuestionTitle, fmt.Sprintf("Question %d needs a title.", n),
		fmt.Sprintf("Question %d: the title", n)); err != nil {
		return Question{}, err
	}
	if utf8.RuneCountInString(q.Description) > maxDescription {
		return Question{}, invalid("Question %d: the description can have at most %d characters.", n, maxDescription)
	}
	if len(q.Options) < MinOptions {
		return Question{}, invalid("Question %d needs at least %d options.", n, MinOptions)
	}
	if len(q.Options) > MaxOptions {
		return Question{}, invalid("Question %d can have at most %d options.", n, MaxOptions)
	}
	options := make([]Option, len(q.Options))
	seen := map[string]bool{}
	for i, o := range q.Options {
		o.Label = strings.TrimSpace(o.Label)
		if err := checkText(o.Label, maxOptionLabel, fmt.Sprintf("Question %d: option %d needs a label.", n, i+1),
			fmt.Sprintf("Question %d: option %d", n, i+1)); err != nil {
			return Question{}, err
		}
		key := strings.ToLower(o.Label)
		if seen[key] {
			return Question{}, invalid("Question %d has the option %q twice.", n, o.Label)
		}
		seen[key] = true
		options[i] = o
	}
	q.Options = options
	return q, nil
}

func checkText(text string, limit int, missing, subject string) error {
	if text == "" {
		return invalid("%s", missing)
	}
	if utf8.RuneCountInString(text) > limit {
		return invalid("%s can have at most %d characters.", subject, limit)
	}
	return nil
}

// Edit applies input to current. Items with an ID keep their identity, so
// later data (answers, claims) stays attached; items without one are new.
func Edit(current, input Session) (Session, error) {
	if current.State != StateDraft {
		return Session{}, ErrNotEditable
	}
	options := map[int64]map[int64]bool{}
	for _, q := range current.Questions {
		options[q.ID] = map[int64]bool{}
		for _, o := range q.Options {
			options[q.ID][o.ID] = true
		}
	}
	usedQuestions := map[int64]bool{}
	for _, q := range input.Questions {
		if q.ID == 0 {
			if err := checkNewOptions(nil, q.Options); err != nil {
				return Session{}, err
			}
			continue
		}
		if options[q.ID] == nil || usedQuestions[q.ID] {
			return Session{}, errChangedElsewhere
		}
		usedQuestions[q.ID] = true
		if err := checkNewOptions(options[q.ID], q.Options); err != nil {
			return Session{}, err
		}
	}
	persons := map[int64]bool{}
	for _, p := range current.Persons {
		persons[p.ID] = true
	}
	for _, p := range input.Persons {
		if p.ID == 0 {
			continue
		}
		if !persons[p.ID] {
			return Session{}, errChangedElsewhere
		}
		delete(persons, p.ID)
	}

	input.ID, input.Code, input.State, input.CreatedAt = current.ID, current.Code, current.State, current.CreatedAt
	return Normalize(input)
}

func checkNewOptions(known map[int64]bool, options []Option) error {
	used := map[int64]bool{}
	for _, o := range options {
		if o.ID == 0 {
			continue
		}
		if !known[o.ID] || used[o.ID] {
			return errChangedElsewhere
		}
		used[o.ID] = true
	}
	return nil
}

func Duplicate(s Session, now time.Time) Session {
	title := []rune(s.Title)
	if room := maxTitle - utf8.RuneCountInString(duplicateTitleEnd); len(title) > room {
		title = title[:room]
	}
	questions := make([]Question, len(s.Questions))
	for i, q := range s.Questions {
		options := make([]Option, len(q.Options))
		for j, o := range q.Options {
			options[j] = Option{Label: o.Label}
		}
		questions[i] = Question{Title: q.Title, Description: q.Description, Options: options}
	}
	persons := make([]Person, len(s.Persons))
	for i, p := range s.Persons {
		persons[i] = Person{Name: p.Name}
	}
	return Session{
		Title:     strings.TrimSpace(string(title)) + duplicateTitleEnd,
		State:     StateDraft,
		CreatedAt: now,
		Questions: questions,
		Persons:   persons,
	}
}
