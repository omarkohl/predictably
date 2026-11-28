package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/omarkohl/predictably/internal/domain"
)

const extremeCalls = 3

var ErrNotRevealed = errors.New("the results are shown after the reveal")

// ResultsView has MeID 0 for the admin and for a phone without a name.
type ResultsView struct {
	Session domain.Session
	Results domain.Results
	MeID    int64
	// The extreme calls of MeID, worst first and best first.
	Misses, Best []domain.Call
	Counts       map[int64]map[int64]int
}

func (a *App) Results(ctx context.Context, code, deviceToken string) (ResultsView, error) {
	return a.results(ctx, code, deviceID(deviceToken))
}

func (a *App) AdminResults(ctx context.Context, token, code string) (ResultsView, error) {
	if err := a.requireAdmin(token); err != nil {
		return ResultsView{}, err
	}
	return a.results(ctx, code, "")
}

func (a *App) results(ctx context.Context, code, device string) (ResultsView, error) {
	s, all, err := a.store.SessionPredictions(ctx, code)
	if err != nil {
		return ResultsView{}, fmt.Errorf("results of session %s: %w", code, err)
	}
	if s.State != domain.StateRevealed {
		return ResultsView{}, ErrNotRevealed
	}
	v := ResultsView{Session: s, Results: domain.Score(s, all), Counts: domain.AnswerCounts(s)}
	if me, ok := s.PersonOf(device); ok {
		v.MeID = me.ID
		var mine []domain.Call
		for _, c := range v.Results.Calls {
			if c.Predictor == me.ID {
				mine = append(mine, c)
			}
		}
		v.Misses, v.Best = domain.ExtremeCalls(mine, extremeCalls)
	}
	return v, nil
}
