package app

import (
	"context"
	"fmt"
	"maps"

	"github.com/omarkohl/predictably/internal/domain"
)

type PersonProgress struct {
	ID               int64
	Name             string
	Claimed          bool
	Answered         bool
	Predicted        bool
	PredictedTargets int
	Targets          int
	Code             string
}

type Overview struct {
	State   domain.State
	Persons []PersonProgress
}

// PersonValues holds locked data only: drafts are discarded for scoring, so
// the admin never sees them either.
type PersonValues struct {
	Answers           map[int64]int64
	AnswersLocked     bool
	Predictions       map[domain.PredictionKey]string
	PredictionsLocked bool
}

func (a *App) Overview(ctx context.Context, token, code string) (Overview, error) {
	if err := a.requireAdmin(token); err != nil {
		return Overview{}, err
	}
	s, all, err := a.store.SessionPredictions(ctx, code)
	if err != nil {
		return Overview{}, fmt.Errorf("overview of session %s: %w", code, err)
	}
	o := Overview{State: s.State, Persons: make([]PersonProgress, len(s.Persons))}
	for i, p := range s.Persons {
		mine := all[p.ID]
		o.Persons[i] = PersonProgress{
			ID: p.ID, Name: p.Name, Claimed: p.Device != "", Code: p.Code,
			Answered: p.AnswersLocked(), Predicted: mine.Locked(),
			PredictedTargets: domain.PredictedTargets(s, p.ID, mine),
			Targets:          len(domain.PredictionTargets(s, p.ID)),
		}
	}
	return o, nil
}

func (a *App) PersonValues(ctx context.Context, token, code string, personID int64) (PersonValues, error) {
	if err := a.requireAdmin(token); err != nil {
		return PersonValues{}, err
	}
	s, all, err := a.store.SessionPredictions(ctx, code)
	if err != nil {
		return PersonValues{}, fmt.Errorf("values in session %s: %w", code, err)
	}
	mine, ok := all[personID]
	if !ok {
		return PersonValues{}, domain.ErrUnknownPerson
	}
	v := PersonValues{
		Answers:           map[int64]int64{},
		Predictions:       domain.LockedPredictions(s, mine),
		PredictionsLocked: mine.Locked(),
	}
	for _, p := range s.Persons {
		if p.ID == personID && p.AnswersLocked() {
			v.Answers, v.AnswersLocked = maps.Clone(p.Answers), true
		}
	}
	return v, nil
}
