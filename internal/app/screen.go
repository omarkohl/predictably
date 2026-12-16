package app

import (
	"context"
	"fmt"

	"github.com/omarkohl/predictably/internal/domain"
)

// ScreenView is what the beamer shows to the whole room: only the checks of
// each name, never answers or predictions. Results come from Results.
type ScreenView struct {
	Code    string
	Title   string
	State   domain.State
	Persons []NameStatus
}

func (a *App) Screen(ctx context.Context, code string) (ScreenView, error) {
	s, err := a.store.SessionByCode(ctx, code)
	if err != nil {
		return ScreenView{}, fmt.Errorf("screen of session %s: %w", code, err)
	}
	v := participantView(s, "")
	return ScreenView{Code: v.Code, Title: v.Title, State: v.State, Persons: v.Persons}, nil
}
