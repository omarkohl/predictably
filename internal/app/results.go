package app

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"slices"

	"github.com/omarkohl/predictably/internal/domain"
)

const extremeCalls = 3

var ErrNotRevealed = errors.New("the results are shown after the reveal")

// ResultsView has MeID 0 for the admin and for a phone without a name that
// picked nobody.
type ResultsView struct {
	Session domain.Session
	Results domain.Results
	MeID    int64
	// The extreme calls of MeID, worst first and best first.
	Misses, Best []domain.Call
	Counts       map[int64]map[int64]int
	Answers      map[int64]map[int64]int64
}

// PersonResultsView has the locked answers of Person and the calls they made.
type PersonResultsView struct {
	Session       domain.Session
	Person        domain.Person
	Answers       map[int64]int64
	Calls         []domain.Call
	MeanOnAnswers map[int64]*big.Rat
}

func (a *App) AdminPersonResults(ctx context.Context, token, code string, personID int64) (PersonResultsView, error) {
	if err := a.requireAdmin(token); err != nil {
		return PersonResultsView{}, err
	}
	return a.PersonResults(ctx, code, personID)
}

func (a *App) PersonResults(ctx context.Context, code string, personID int64) (PersonResultsView, error) {
	s, all, err := a.revealed(ctx, code)
	if err != nil {
		return PersonResultsView{}, err
	}
	i := slices.IndexFunc(s.Persons, func(p domain.Person) bool { return p.ID == personID })
	if i < 0 {
		return PersonResultsView{}, domain.ErrUnknownPerson
	}
	r := domain.Score(s, all)
	v := PersonResultsView{
		Session: s, Person: s.Persons[i], Answers: domain.LockedAnswers(s)[personID],
		Calls: []domain.Call{}, MeanOnAnswers: domain.MeanOnAnswers(r.Calls, personID),
	}
	for _, c := range r.Calls {
		if c.Predictor == personID {
			v.Calls = append(v.Calls, c)
		}
	}
	return v, nil
}

func (a *App) revealed(ctx context.Context, code string) (domain.Session, map[int64]domain.Predictions, error) {
	s, all, err := a.store.SessionPredictions(ctx, code)
	if err != nil {
		return domain.Session{}, nil, fmt.Errorf("results of session %s: %w", code, err)
	}
	if s.State != domain.StateRevealed {
		return domain.Session{}, nil, ErrNotRevealed
	}
	return s, all, nil
}

// Results shows the Me data of the phone's own name, else of as: everything
// is public after the reveal, so a visitor may pick anyone.
func (a *App) Results(ctx context.Context, code, deviceToken string, as int64) (ResultsView, error) {
	return a.results(ctx, code, deviceID(deviceToken), as)
}

func (a *App) AdminResults(ctx context.Context, token, code string) (ResultsView, error) {
	if err := a.requireAdmin(token); err != nil {
		return ResultsView{}, err
	}
	return a.results(ctx, code, "", 0)
}

func (a *App) results(ctx context.Context, code, device string, as int64) (ResultsView, error) {
	s, all, err := a.revealed(ctx, code)
	if err != nil {
		return ResultsView{}, err
	}
	v := ResultsView{
		Session: s, Results: domain.Score(s, all), Counts: domain.AnswerCounts(s), Answers: domain.LockedAnswers(s),
	}
	if me, ok := s.PersonOf(device); ok {
		v.MeID = me.ID
	} else if as != 0 {
		if !slices.ContainsFunc(s.Persons, func(p domain.Person) bool { return p.ID == as }) {
			return ResultsView{}, domain.ErrUnknownPerson
		}
		v.MeID = as
	}
	if v.MeID != 0 {
		var mine []domain.Call
		for _, c := range v.Results.Calls {
			if c.Predictor == v.MeID {
				mine = append(mine, c)
			}
		}
		v.Misses, v.Best = domain.ExtremeCalls(mine, extremeCalls)
	}
	return v, nil
}
