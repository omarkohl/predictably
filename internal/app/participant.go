package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

const (
	DeviceLifetime  = 365 * 24 * time.Hour
	deviceTokenSize = 32
	orderSeedSize   = 16
)

type NameStatus struct {
	ID        int64
	Name      string
	Taken     bool
	Answered  bool
	Predicted bool
}

// ParticipantView holds only what this participant may see before the
// reveal: everyone's names, but answers and predictions of their own only.
type ParticipantView struct {
	Code          string
	Title         string
	State         domain.State
	Persons       []NameStatus
	MeID          int64
	MyCode        string
	Questions     []domain.Question
	MyAnswers     map[int64]int64
	AnswersLocked bool
	Targets       []int64
	MyPredictions domain.Predictions
	NewTargets    []int64
}

func (a *App) ParticipantSession(ctx context.Context, code, deviceToken string) (ParticipantView, error) {
	device := deviceID(deviceToken)
	s, err := a.store.SessionByCode(ctx, code)
	if me, ok := s.PersonOf(device); err == nil && ok && me.Code == "" {
		personal := a.personalCode()
		s, err = a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
			return domain.GiveCode(current, device, personal), nil
		})
	}
	if err != nil {
		return ParticipantView{}, fmt.Errorf("session %s: %w", code, err)
	}
	v := participantView(s, device)
	if v.AnswersLocked {
		mine, err := a.store.Predictions(ctx, v.MeID)
		if err != nil {
			return ParticipantView{}, fmt.Errorf("predictions in session %s: %w", code, err)
		}
		v.withPredictions(s, mine)
	}
	return v, nil
}

// Join claims a name; personal is the code of a name another phone chose.
func (a *App) Join(ctx context.Context, code, deviceToken string, personID int64, personal string) (ParticipantView, string, error) {
	if len(deviceToken) != base64.RawURLEncoding.EncodedLen(deviceTokenSize) {
		deviceToken = base64.RawURLEncoding.EncodeToString(a.random.Bytes(deviceTokenSize))
	}
	device := deviceID(deviceToken)
	now := a.clock.Now()
	if personal != "" && !a.codeTries.take(personID, now) {
		return ParticipantView{}, "", ErrTooManyTries
	}
	newCode := a.personalCode()
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.Claim(current, personID, device, personal, newCode)
	})
	if personal != "" && !errors.Is(err, domain.ErrWrongCode) {
		a.codeTries.forgive(personID, now)
	}
	if err != nil {
		return ParticipantView{}, "", fmt.Errorf("join session %s: %w", code, err)
	}
	return participantView(s, device), deviceToken, nil
}

func (a *App) Leave(ctx context.Context, code, deviceToken string) (ParticipantView, error) {
	device := deviceID(deviceToken)
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.Leave(current, device)
	})
	if err != nil {
		return ParticipantView{}, fmt.Errorf("leave session %s: %w", code, err)
	}
	return participantView(s, device), nil
}

func (a *App) ReleaseName(ctx context.Context, token, code string, personID int64) (domain.Session, error) {
	if err := a.requireAdmin(token); err != nil {
		return domain.Session{}, err
	}
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.Release(current, personID)
	})
	if err != nil {
		return domain.Session{}, fmt.Errorf("release a name in session %s: %w", code, err)
	}
	return s, nil
}

func (a *App) SaveAnswer(ctx context.Context, code, deviceToken string, questionID, optionID int64) (ParticipantView, error) {
	device := deviceID(deviceToken)
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.SaveAnswer(current, device, questionID, optionID)
	})
	if err != nil {
		return ParticipantView{}, fmt.Errorf("save an answer in session %s: %w", code, err)
	}
	return participantView(s, device), nil
}

func (a *App) LockAnswers(ctx context.Context, code, deviceToken string, answers map[int64]int64) (ParticipantView, error) {
	device := deviceID(deviceToken)
	now, seed := a.clock.Now(), a.random.Bytes(orderSeedSize)
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.LockAnswers(current, device, answers, now, seed)
	})
	if err != nil {
		return ParticipantView{}, fmt.Errorf("lock answers in session %s: %w", code, err)
	}
	return participantView(s, device), nil
}

func (a *App) SavePredictionDraft(ctx context.Context, code, deviceToken string,
	target, question int64, values map[int64]string,
) (ParticipantView, error) {
	return a.updatePredictions(ctx, code, deviceToken, func(s domain.Session, device string, mine domain.Predictions) (domain.Predictions, error) {
		return domain.SavePredictionDraft(s, device, mine, target, question, values)
	})
}

func (a *App) LockPredictions(ctx context.Context, code, deviceToken string,
	values map[domain.PredictionKey]string,
) (ParticipantView, error) {
	now := a.clock.Now()
	return a.updatePredictions(ctx, code, deviceToken, func(s domain.Session, device string, mine domain.Predictions) (domain.Predictions, error) {
		return domain.LockPredictions(s, device, mine, values, now)
	})
}

func (a *App) updatePredictions(ctx context.Context, code, deviceToken string,
	change func(domain.Session, string, domain.Predictions) (domain.Predictions, error),
) (ParticipantView, error) {
	device := deviceID(deviceToken)
	s, mine, err := a.store.UpdatePredictions(ctx, code, device, func(s domain.Session, mine domain.Predictions) (domain.Predictions, error) {
		return change(s, device, mine)
	})
	if err != nil {
		return ParticipantView{}, fmt.Errorf("predictions in session %s: %w", code, err)
	}
	v := participantView(s, device)
	v.withPredictions(s, mine)
	return v, nil
}

func (v *ParticipantView) withPredictions(s domain.Session, mine domain.Predictions) {
	v.MyPredictions = mine
	v.NewTargets = domain.NewTargets(s, v.MeID, mine)
	for i := range v.Persons {
		if v.Persons[i].ID == v.MeID {
			v.Persons[i].Predicted = mine.Locked()
		}
	}
}

func participantView(s domain.Session, device string) ParticipantView {
	v := ParticipantView{
		Code: s.Code, Title: s.Title, State: s.State,
		Persons: []NameStatus{}, Questions: []domain.Question{}, MyAnswers: map[int64]int64{}, Targets: []int64{},
		NewTargets: []int64{},
	}
	if s.State == domain.StateDraft {
		return v
	}
	v.Questions = s.Questions
	for _, p := range s.Persons {
		v.Persons = append(v.Persons, NameStatus{
			ID: p.ID, Name: p.Name, Taken: p.Claimed(),
			Answered: p.AnswersLocked(), Predicted: !p.PredictionsLockedAt.IsZero(),
		})
	}
	if me, ok := s.PersonOf(device); ok {
		v.MeID = me.ID
		v.MyCode = me.Code
		v.MyAnswers = me.Answers
		v.AnswersLocked = me.AnswersLocked()
		v.Targets = domain.PredictionTargets(s, me.ID)
	}
	return v
}

func (a *App) personalCode() string {
	return domain.PersonalCode([8]byte(a.random.Bytes(8)))
}

// Only a hash is stored, so the database alone cannot impersonate a phone.
func deviceID(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
