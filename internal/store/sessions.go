package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/domain"
)

type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (s *Store) inTx(ctx context.Context, f func(tx *sql.Tx) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tx.Rollback())
		}
	}()
	if err := f(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, session domain.Session) (domain.Session, error) {
	var created domain.Session
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			"INSERT INTO session_code (code) VALUES (?) ON CONFLICT (code) DO NOTHING", session.Code)
		if err != nil {
			return fmt.Errorf("reserve code: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("reserve code: %w", err)
		} else if n == 0 {
			return app.ErrCodeTaken
		}
		res, err = tx.ExecContext(ctx, "INSERT INTO session (code, title, state, created_at) VALUES (?, ?, ?, ?)",
			session.Code, session.Title, string(session.State), session.CreatedAt.UnixNano())
		if err != nil {
			return fmt.Errorf("insert session: %w", err)
		}
		session.ID, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("session id: %w", err)
		}
		if err := writeContent(ctx, tx, domain.Session{ID: session.ID}, session); err != nil {
			return err
		}
		created, err = loadSession(ctx, tx, session.Code)
		return err
	})
	return created, err
}

func (s *Store) ListSessions(ctx context.Context) ([]domain.SessionSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT code, title, state, created_at,
			(SELECT count(*) FROM question WHERE session_id = session.id),
			(SELECT count(*) FROM person WHERE session_id = session.id)
		FROM session ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	list := []domain.SessionSummary{}
	for rows.Next() {
		var sum domain.SessionSummary
		var created int64
		if err := rows.Scan(&sum.Code, &sum.Title, &sum.State, &created, &sum.Questions, &sum.Persons); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sum.CreatedAt = time.Unix(0, created).UTC()
		list = append(list, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	return list, nil
}

func (s *Store) SessionByCode(ctx context.Context, code string) (domain.Session, error) {
	return loadSession(ctx, s.db, code)
}

func (s *Store) UpdateSession(ctx context.Context, code string,
	change func(domain.Session) (domain.Session, error),
) (domain.Session, error) {
	var updated domain.Session
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		current, err := loadSession(ctx, tx, code)
		if err != nil {
			return err
		}
		next, err := change(copyPersons(current))
		if err != nil {
			return err
		}
		if err := writeSession(ctx, tx, current, next); err != nil {
			return err
		}
		updated, err = loadSession(ctx, tx, code)
		return err
	})
	return updated, err
}

func writeSession(ctx context.Context, q querier, current, next domain.Session) error {
	if err := exec(ctx, q, "UPDATE session SET title = ?, state = ? WHERE id = ?",
		next.Title, string(next.State), current.ID); err != nil {
		return err
	}
	return writeContent(ctx, q, current, next)
}

// writeContent compares against current, so change must not reach its answer maps.
func copyPersons(s domain.Session) domain.Session {
	persons := make([]domain.Person, len(s.Persons))
	for i, p := range s.Persons {
		p.Answers = maps.Clone(p.Answers)
		persons[i] = p
	}
	s.Persons = persons
	return s
}

func (s *Store) DeleteSession(ctx context.Context, code string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM session WHERE code = ?", code)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("delete session: %w", err)
	} else if n == 0 {
		return app.ErrNotFound
	}
	return nil
}

func loadSession(ctx context.Context, q querier, code string) (domain.Session, error) {
	s := domain.Session{Code: code, Questions: []domain.Question{}, Persons: []domain.Person{}}
	var created int64
	err := q.QueryRowContext(ctx, "SELECT id, title, state, created_at FROM session WHERE code = ?", code).
		Scan(&s.ID, &s.Title, &s.State, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Session{}, fmt.Errorf("load session: %w", err)
	}
	s.CreatedAt = time.Unix(0, created).UTC()

	err = scanEach(ctx, q, `SELECT id, title, description FROM question WHERE session_id = ? ORDER BY position`,
		s.ID, func(rows *sql.Rows) error {
			qu := domain.Question{Options: []domain.Option{}}
			s.Questions = append(s.Questions, qu)
			last := &s.Questions[len(s.Questions)-1]
			return rows.Scan(&last.ID, &last.Title, &last.Description)
		})
	if err != nil {
		return domain.Session{}, err
	}
	index := map[int64]int{}
	for i, qu := range s.Questions {
		index[qu.ID] = i
	}
	err = scanEach(ctx, q, `SELECT o.question_id, o.id, o.label FROM question_option o
		JOIN question qu ON qu.id = o.question_id WHERE qu.session_id = ? ORDER BY o.position`,
		s.ID, func(rows *sql.Rows) error {
			var questionID int64
			var o domain.Option
			if err := rows.Scan(&questionID, &o.ID, &o.Label); err != nil {
				return err //nolint:wrapcheck // scanEach wraps it
			}
			qu := &s.Questions[index[questionID]]
			qu.Options = append(qu.Options, o)
			return nil
		})
	if err != nil {
		return domain.Session{}, err
	}
	persons := map[int64]int{}
	err = scanEach(ctx, q, `SELECT id, name, device, answers_locked_at, order_seed, predictions_locked_at, added_at, code
		FROM person WHERE session_id = ? ORDER BY position`,
		s.ID, func(rows *sql.Rows) error {
			p := domain.Person{Answers: map[int64]int64{}}
			var locked, predicted, added int64
			if err := rows.Scan(&p.ID, &p.Name, &p.Device, &locked, &p.OrderSeed, &predicted, &added, &p.Code); err != nil {
				return err //nolint:wrapcheck // scanEach wraps it
			}
			if added != 0 {
				p.AddedAt = time.Unix(0, added).UTC()
			}
			if locked != 0 {
				p.AnswersLockedAt = time.Unix(0, locked).UTC()
			}
			if predicted != 0 {
				p.PredictionsLockedAt = time.Unix(0, predicted).UTC()
			}
			persons[p.ID] = len(s.Persons)
			s.Persons = append(s.Persons, p)
			return nil
		})
	if err != nil {
		return domain.Session{}, err
	}
	err = scanEach(ctx, q, `SELECT a.person_id, a.question_id, a.option_id FROM answer a
		JOIN person p ON p.id = a.person_id WHERE p.session_id = ?`,
		s.ID, func(rows *sql.Rows) error {
			var personID, questionID, optionID int64
			if err := rows.Scan(&personID, &questionID, &optionID); err != nil {
				return err //nolint:wrapcheck // scanEach wraps it
			}
			s.Persons[persons[personID]].Answers[questionID] = optionID
			return nil
		})
	if err != nil {
		return domain.Session{}, err
	}
	return s, nil
}

func scanEach(ctx context.Context, q querier, query string, arg any, scan func(*sql.Rows) error) error {
	rows, err := q.QueryContext(ctx, query, arg)
	if err != nil {
		return fmt.Errorf("query: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows: %w", err)
	}
	return nil
}

// writeContent updates rows with an ID in place, inserts rows without one and
// deletes the rest, with everything that hangs on them.
func writeContent(ctx context.Context, q querier, current, next domain.Session) error {
	keepQuestions := map[int64]bool{}
	keepOptions := map[int64]bool{}
	for _, qu := range next.Questions {
		keepQuestions[qu.ID] = true
		for _, o := range qu.Options {
			keepOptions[o.ID] = true
		}
	}
	for _, qu := range current.Questions {
		if !keepQuestions[qu.ID] {
			if err := exec(ctx, q, "DELETE FROM question WHERE id = ?", qu.ID); err != nil {
				return err
			}
			continue
		}
		for _, o := range qu.Options {
			if !keepOptions[o.ID] {
				if err := exec(ctx, q, "DELETE FROM question_option WHERE id = ?", o.ID); err != nil {
					return err
				}
			}
		}
	}
	for i, qu := range next.Questions {
		id, err := upsert(ctx, q, qu.ID,
			"INSERT INTO question (session_id, position, title, description) VALUES (?, ?, ?, ?)",
			[]any{current.ID, i, qu.Title, qu.Description},
			"UPDATE question SET position = ?, title = ?, description = ? WHERE id = ?",
			[]any{i, qu.Title, qu.Description, qu.ID})
		if err != nil {
			return err
		}
		for j, o := range qu.Options {
			if _, err := upsert(ctx, q, o.ID,
				"INSERT INTO question_option (question_id, position, label) VALUES (?, ?, ?)",
				[]any{id, j, o.Label},
				"UPDATE question_option SET position = ?, label = ? WHERE id = ?",
				[]any{j, o.Label, o.ID}); err != nil {
				return err
			}
		}
	}

	keepPersons := map[int64]bool{}
	for _, p := range next.Persons {
		keepPersons[p.ID] = true
	}
	oldAnswers := map[int64]map[int64]int64{}
	for _, p := range current.Persons {
		oldAnswers[p.ID] = p.Answers
	}
	for _, p := range current.Persons {
		if !keepPersons[p.ID] {
			if err := exec(ctx, q, "DELETE FROM person WHERE id = ?", p.ID); err != nil {
				return err
			}
		}
	}
	for i, p := range next.Persons {
		var locked, added int64
		if p.AnswersLocked() {
			locked = p.AnswersLockedAt.UnixNano()
		}
		if !p.AddedAt.IsZero() {
			added = p.AddedAt.UnixNano()
		}
		id, err := upsert(ctx, q, p.ID,
			"INSERT INTO person (session_id, position, name, device, answers_locked_at, order_seed, added_at, code) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			[]any{current.ID, i, p.Name, p.Device, locked, seed(p), added, p.Code},
			"UPDATE person SET position = ?, name = ?, device = ?, answers_locked_at = ?, order_seed = ?, code = ? WHERE id = ?",
			[]any{i, p.Name, p.Device, locked, seed(p), p.Code, p.ID})
		if err != nil {
			return err
		}
		if p.ID != 0 && maps.Equal(oldAnswers[p.ID], p.Answers) {
			continue
		}
		if err := writeAnswers(ctx, q, id, p.Answers); err != nil {
			return err
		}
	}
	return nil
}

// A nil seed would be NULL, which the column refuses.
func seed(p domain.Person) []byte {
	if p.OrderSeed == nil {
		return []byte{}
	}
	return p.OrderSeed
}

func writeAnswers(ctx context.Context, q querier, personID int64, answers map[int64]int64) error {
	if err := exec(ctx, q, "DELETE FROM answer WHERE person_id = ?", personID); err != nil {
		return err
	}
	for questionID, optionID := range answers {
		if err := exec(ctx, q, "INSERT INTO answer (person_id, question_id, option_id) VALUES (?, ?, ?)",
			personID, questionID, optionID); err != nil {
			return err
		}
	}
	return nil
}

func exec(ctx context.Context, q querier, query string, args ...any) error {
	if _, err := q.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", query, err)
	}
	return nil
}

func upsert(ctx context.Context, q querier, id int64, insert string, insertArgs []any, update string, updateArgs []any) (int64, error) {
	if id != 0 {
		return id, exec(ctx, q, update, updateArgs...)
	}
	res, err := q.ExecContext(ctx, insert, insertArgs...)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", insert, err)
	}
	id, err = res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", insert, err)
	}
	return id, nil
}
