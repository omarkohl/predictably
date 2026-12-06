package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/omarkohl/predictably/internal/domain"
)

const codeAttempts = 10

func (a *App) ListSessions(ctx context.Context, token string) ([]domain.SessionSummary, error) {
	if err := a.requireAdmin(token); err != nil {
		return nil, err
	}
	list, err := a.store.ListSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	return list, nil
}

func (a *App) Session(ctx context.Context, token, code string) (domain.Session, error) {
	if err := a.requireAdmin(token); err != nil {
		return domain.Session{}, err
	}
	s, err := a.store.SessionByCode(ctx, code)
	if err != nil {
		return domain.Session{}, fmt.Errorf("session %s: %w", code, err)
	}
	return s, nil
}

func (a *App) CreateSession(ctx context.Context, token string, input domain.Session) (domain.Session, error) {
	if err := a.requireAdmin(token); err != nil {
		return domain.Session{}, err
	}
	s, err := domain.Normalize(input)
	if err != nil {
		return domain.Session{}, fmt.Errorf("create session: %w", err)
	}
	s.ID, s.State, s.CreatedAt = 0, domain.StateDraft, a.clock.Now()
	for i := range s.Persons {
		s.Persons[i].AddedAt = s.CreatedAt
	}
	return a.insertWithNewCode(ctx, s)
}

func (a *App) UpdateSession(ctx context.Context, token, code string, input domain.Session) (domain.Session, error) {
	if err := a.requireAdmin(token); err != nil {
		return domain.Session{}, err
	}
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.Edit(current, input, a.clock.Now())
	})
	if err != nil {
		return domain.Session{}, fmt.Errorf("update session %s: %w", code, err)
	}
	return s, nil
}

func (a *App) ChangeState(ctx context.Context, token, code string, from, to domain.State) (domain.Session, error) {
	if err := a.requireAdmin(token); err != nil {
		return domain.Session{}, err
	}
	s, err := a.store.UpdateSessionPredictions(ctx, code, func(current domain.Session, all map[int64]domain.Predictions) (domain.Session, map[int64]domain.Predictions, error) {
		next, err := domain.ChangeState(current, from, to)
		if err != nil {
			return domain.Session{}, nil, err //nolint:wrapcheck // wrapped below
		}
		if next.State == domain.StateEnded && current.State == domain.StateOpen {
			next, all = domain.DiscardDrafts(next, all)
		}
		return next, all, nil
	})
	if err != nil {
		return domain.Session{}, fmt.Errorf("change state of session %s: %w", code, err)
	}
	return s, nil
}

func (a *App) DeleteSession(ctx context.Context, token, code string) error {
	if err := a.requireAdmin(token); err != nil {
		return err
	}
	if err := a.store.DeleteSession(ctx, code); err != nil {
		return fmt.Errorf("delete session %s: %w", code, err)
	}
	return nil
}

func (a *App) DuplicateSession(ctx context.Context, token, code string) (domain.Session, error) {
	if err := a.requireAdmin(token); err != nil {
		return domain.Session{}, err
	}
	original, err := a.store.SessionByCode(ctx, code)
	if err != nil {
		return domain.Session{}, fmt.Errorf("session %s: %w", code, err)
	}
	return a.insertWithNewCode(ctx, domain.Duplicate(original, a.clock.Now()))
}

func (a *App) insertWithNewCode(ctx context.Context, s domain.Session) (domain.Session, error) {
	for range codeAttempts {
		s.Code = domain.Code([8]byte(a.random.Bytes(8)))
		created, err := a.store.CreateSession(ctx, s)
		if errors.Is(err, ErrCodeTaken) {
			continue
		}
		if err != nil {
			return domain.Session{}, fmt.Errorf("create session: %w", err)
		}
		return created, nil
	}
	return domain.Session{}, fmt.Errorf("no free session code after %d attempts", codeAttempts)
}
