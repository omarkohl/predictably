package store

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

func (s *Store) Predictions(ctx context.Context, personID int64) (domain.Predictions, error) {
	return loadPredictions(ctx, s.db, personID)
}

// UpdatePredictions writes back only the changed rows of the one predictor, so a
// draft save stays cheap however many persons there are.
func (s *Store) UpdatePredictions(ctx context.Context, code, device string,
	change func(domain.Session, domain.Predictions) (domain.Predictions, error),
) (domain.Session, domain.Predictions, error) {
	var session domain.Session
	var updated domain.Predictions
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		session, err = loadSession(ctx, tx, code)
		if err != nil {
			return err
		}
		me, joined := session.PersonOf(device)
		current := domain.Predictions{Values: map[domain.PredictionKey]string{}}
		if joined {
			if current, err = loadPredictions(ctx, tx, me.ID); err != nil {
				return err
			}
		}
		next, err := change(session, copyPredictions(current))
		if err != nil {
			return err
		}
		if !joined {
			return fmt.Errorf("predictions changed without a person on device %q", device)
		}
		if err := writePredictions(ctx, tx, me.ID, current, next); err != nil {
			return err
		}
		updated, err = loadPredictions(ctx, tx, me.ID)
		return err
	})
	return session, updated, err
}

func copyPredictions(p domain.Predictions) domain.Predictions {
	p.Values = maps.Clone(p.Values)
	return p
}

func loadPredictions(ctx context.Context, q querier, personID int64) (domain.Predictions, error) {
	p := domain.Predictions{Values: map[domain.PredictionKey]string{}}
	var locked int64
	if err := q.QueryRowContext(ctx, "SELECT predictions_locked_at FROM person WHERE id = ?", personID).
		Scan(&locked); err != nil {
		return domain.Predictions{}, fmt.Errorf("load predictions lock: %w", err)
	}
	if locked != 0 {
		p.LockedAt = time.Unix(0, locked).UTC()
	}
	err := scanEach(ctx, q, `SELECT target_id, question_id, option_id, probability FROM prediction
		WHERE predictor_id = ?`, personID, func(rows *sql.Rows) error {
		var k domain.PredictionKey
		var v string
		if err := rows.Scan(&k.Target, &k.Question, &k.Option, &v); err != nil {
			return err //nolint:wrapcheck // scanEach wraps it
		}
		p.Values[k] = v
		return nil
	})
	if err != nil {
		return domain.Predictions{}, err
	}
	return p, nil
}

func writePredictions(ctx context.Context, q querier, personID int64, current, next domain.Predictions) error {
	for k := range current.Values {
		if _, keep := next.Values[k]; !keep {
			if err := exec(ctx, q, `DELETE FROM prediction
				WHERE predictor_id = ? AND target_id = ? AND question_id = ? AND option_id = ?`,
				personID, k.Target, k.Question, k.Option); err != nil {
				return err
			}
		}
	}
	for k, v := range next.Values {
		if old, ok := current.Values[k]; ok && old == v {
			continue
		}
		if err := exec(ctx, q, `INSERT INTO prediction (predictor_id, target_id, question_id, option_id, probability)
			VALUES (?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET probability = excluded.probability`,
			personID, k.Target, k.Question, k.Option, v); err != nil {
			return err
		}
	}
	if current.LockedAt.Equal(next.LockedAt) {
		return nil
	}
	var locked int64
	if next.Locked() {
		locked = next.LockedAt.UnixNano()
	}
	return exec(ctx, q, "UPDATE person SET predictions_locked_at = ? WHERE id = ?", locked, personID)
}

// SessionPredictions reads the session and everyone's predictions in one
// transaction, so the counts match the checks.
func (s *Store) SessionPredictions(ctx context.Context, code string) (domain.Session, map[int64]domain.Predictions, error) {
	var session domain.Session
	var all map[int64]domain.Predictions
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		if session, err = loadSession(ctx, tx, code); err != nil {
			return err
		}
		all, err = loadAllPredictions(ctx, tx, session)
		return err
	})
	if err != nil {
		return domain.Session{}, nil, err
	}
	return session, all, nil
}

func (s *Store) UpdateSessionPredictions(ctx context.Context, code string,
	change func(domain.Session, map[int64]domain.Predictions) (domain.Session, map[int64]domain.Predictions, error),
) (domain.Session, error) {
	var updated domain.Session
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		current, err := loadSession(ctx, tx, code)
		if err != nil {
			return err
		}
		all, err := loadAllPredictions(ctx, tx, current)
		if err != nil {
			return err
		}
		copies := make(map[int64]domain.Predictions, len(all))
		for id, p := range all {
			copies[id] = copyPredictions(p)
		}
		next, nextAll, err := change(copyPersons(current), copies)
		if err != nil {
			return err
		}
		if err := writeSession(ctx, tx, current, next); err != nil {
			return err
		}
		for _, p := range next.Persons {
			if mine, ok := nextAll[p.ID]; ok && p.ID != 0 {
				if err := writePredictions(ctx, tx, p.ID, all[p.ID], mine); err != nil {
					return err
				}
			}
		}
		updated, err = loadSession(ctx, tx, code)
		return err
	})
	return updated, err
}

func loadAllPredictions(ctx context.Context, q querier, session domain.Session) (map[int64]domain.Predictions, error) {
	all := map[int64]domain.Predictions{}
	for _, p := range session.Persons {
		all[p.ID] = domain.Predictions{Values: map[domain.PredictionKey]string{}, LockedAt: p.PredictionsLockedAt}
	}
	err := scanEach(ctx, q, `SELECT pr.predictor_id, pr.target_id, pr.question_id, pr.option_id, pr.probability
		FROM prediction pr JOIN person p ON p.id = pr.predictor_id WHERE p.session_id = ?`,
		session.ID, func(rows *sql.Rows) error {
			var predictor int64
			var k domain.PredictionKey
			var v string
			if err := rows.Scan(&predictor, &k.Target, &k.Question, &k.Option, &v); err != nil {
				return err //nolint:wrapcheck // scanEach wraps it
			}
			all[predictor].Values[k] = v
			return nil
		})
	if err != nil {
		return nil, err
	}
	return all, nil
}
