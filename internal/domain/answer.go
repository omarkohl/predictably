package domain

import (
	"errors"
	"maps"
	"time"
)

var (
	ErrNotJoined     = errors.New("choose your name first")
	ErrAnswersLocked = errors.New("your answers are locked and can no longer change")
)

var errAnswerMissing = InvalidError{message: "Answer every question before you lock your answers."}

func (p Person) AnswersLocked() bool {
	return !p.AnswersLockedAt.IsZero()
}

func SaveAnswer(s Session, device string, questionID, optionID int64) (Session, error) {
	i, err := answeringPerson(s, device)
	if err != nil {
		return Session{}, err
	}
	if !s.hasOption(questionID, optionID) {
		return Session{}, errChangedElsewhere
	}
	answers := maps.Clone(s.Persons[i].Answers)
	if answers == nil {
		answers = map[int64]int64{}
	}
	answers[questionID] = optionID
	return withPerson(s, i, func(p *Person) { p.Answers = answers }), nil
}

// LockAnswers stores the confirmed answers, so a late draft save cannot change
// them. The same lock again succeeds, because phones retry lost responses.
func LockAnswers(s Session, device string, answers map[int64]int64, now time.Time, seed []byte) (Session, error) {
	i, err := answeringPerson(s, device)
	if errors.Is(err, ErrAnswersLocked) && maps.Equal(s.Persons[i].Answers, answers) {
		return s, nil
	}
	if err != nil {
		return Session{}, err
	}
	if len(answers) != len(s.Questions) {
		return Session{}, errAnswerMissing
	}
	for _, q := range s.Questions {
		optionID, answered := answers[q.ID]
		if !answered {
			return Session{}, errAnswerMissing
		}
		if !s.hasOption(q.ID, optionID) {
			return Session{}, errChangedElsewhere
		}
	}
	return withPerson(s, i, func(p *Person) {
		p.Answers = maps.Clone(answers)
		p.AnswersLockedAt = now
		if len(p.OrderSeed) == 0 {
			p.OrderSeed = seed
		}
	}), nil
}

func answeringPerson(s Session, device string) (int, error) {
	if s.State != StateOpen {
		return 0, ErrNotOpen
	}
	me, ok := s.PersonOf(device)
	if !ok {
		return 0, ErrNotJoined
	}
	i, err := personIndex(s, me.ID)
	if err == nil && me.AnswersLocked() {
		err = ErrAnswersLocked
	}
	return i, err
}

func (s Session) hasOption(questionID, optionID int64) bool {
	for _, q := range s.Questions {
		if q.ID != questionID {
			continue
		}
		for _, o := range q.Options {
			if o.ID == optionID {
				return true
			}
		}
	}
	return false
}

// AnswerCounts maps question IDs to option IDs to the number of locked answers.
func AnswerCounts(s Session) map[int64]map[int64]int {
	counts := map[int64]map[int64]int{}
	for _, q := range s.Questions {
		counts[q.ID] = map[int64]int{}
	}
	for _, p := range s.Persons {
		if !p.AnswersLocked() {
			continue
		}
		for q, o := range p.Answers {
			if counts[q] != nil {
				counts[q][o]++
			}
		}
	}
	return counts
}

// LockedAnswers maps person IDs to question IDs to option IDs; persons with
// draft answers only are left out.
func LockedAnswers(s Session) map[int64]map[int64]int64 {
	out := map[int64]map[int64]int64{}
	for _, p := range s.Persons {
		if p.AnswersLocked() {
			out[p.ID] = maps.Clone(p.Answers)
		}
	}
	return out
}
