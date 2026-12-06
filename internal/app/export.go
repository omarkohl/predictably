package app

import (
	"context"
	"fmt"

	"github.com/omarkohl/predictably/internal/domain"
)

// ExportView holds locked data only; its scores go out once the session is revealed.
type ExportView struct {
	Session domain.Session
	Answers map[int64]map[int64]int64
	Results domain.Results
}

func (v ExportView) Revealed() bool {
	return v.Session.State == domain.StateRevealed
}

func (a *App) Export(ctx context.Context, token, code string) (ExportView, error) {
	if err := a.requireAdmin(token); err != nil {
		return ExportView{}, err
	}
	s, all, err := a.store.SessionPredictions(ctx, code)
	if err != nil {
		return ExportView{}, fmt.Errorf("export of session %s: %w", code, err)
	}
	return ExportView{Session: s, Answers: domain.LockedAnswers(s), Results: domain.Score(s, all)}, nil
}
