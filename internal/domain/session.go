package domain

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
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

// Device identifies the phone that chose this name; empty while the name is
// free. Answers maps question IDs to option IDs.
type Person struct {
	ID              int64
	Name            string
	Device          string
	Answers         map[int64]int64
	AnswersLockedAt time.Time
	OrderSeed       []byte
	AddedAt         time.Time
	PIN             string
	// Read only: the store writes it with the predictions, never with the session.
	PredictionsLockedAt time.Time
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

var (
	ErrNotEditable = errors.New("only a draft or open session can be edited")
	ErrStateChange = errors.New("the session cannot change to that state now")
)

var transitions = map[State][]State{
	StateDraft:    {StateOpen},
	StateOpen:     {StateEnded},
	StateEnded:    {StateOpen, StateRevealed},
	StateRevealed: {StateEnded},
}

func NextStates(from State) []State {
	return slices.Clone(transitions[from])
}

// from is the state the admin saw, so a stale page cannot make a different move.
func ChangeState(s Session, from, to State) (Session, error) {
	if _, known := transitions[to]; !known {
		return Session{}, invalid("There is no session state %q.", to)
	}
	if s.State != from || !slices.Contains(transitions[s.State], to) {
		return Session{}, ErrStateChange
	}
	s.State = to
	return s, nil
}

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
func Edit(current, input Session, now time.Time) (Session, error) {
	switch current.State {
	case StateDraft:
	case StateOpen:
		if !sameStructure(current, input) {
			return Session{}, errStructureLocked
		}
	case StateEnded, StateRevealed:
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
	existing := map[int64]Person{}
	for _, p := range current.Persons {
		existing[p.ID] = p
	}
	persons := make([]Person, len(input.Persons))
	for i, p := range input.Persons {
		old, known := existing[p.ID]
		if p.ID != 0 && !known {
			return Session{}, errChangedElsewhere
		}
		delete(existing, p.ID)
		old.ID, old.Name = p.ID, p.Name
		if !known {
			old.AddedAt = now
		}
		persons[i] = old
	}
	input.Persons = persons

	input.ID, input.Code, input.State, input.CreatedAt = current.ID, current.Code, current.State, current.CreatedAt
	return Normalize(input)
}

// Answers and predictions refer to the questions and options, so an open
// session keeps them as they are.
var errStructureLocked = InvalidError{
	message: "While the session is open, questions and options can only be reworded. Duplicate the session to add, remove or reorder them.",
}

func sameStructure(current, input Session) bool {
	if len(current.Questions) != len(input.Questions) {
		return false
	}
	for i, q := range current.Questions {
		in := input.Questions[i]
		if in.ID != q.ID || len(in.Options) != len(q.Options) {
			return false
		}
		for j, o := range q.Options {
			if in.Options[j].ID != o.ID {
				return false
			}
		}
	}
	return true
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
		persons[i] = Person{Name: p.Name, AddedAt: now}
	}
	return Session{
		Title:     strings.TrimSpace(string(title)) + duplicateTitleEnd,
		State:     StateDraft,
		CreatedAt: now,
		Questions: questions,
		Persons:   persons,
	}
}
