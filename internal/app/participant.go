package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

const (
	DeviceLifetime  = 365 * 24 * time.Hour
	deviceTokenSize = 32
)

type NameStatus struct {
	ID    int64
	Name  string
	Taken bool
}

// ParticipantView holds only what this participant may see before the
// reveal: everyone's names, and answers only from their own name.
type ParticipantView struct {
	Code          string
	Title         string
	State         domain.State
	Persons       []NameStatus
	MeID          int64
	Questions     []domain.Question
	MyAnswers     map[int64]int64
	AnswersLocked bool
}

func (a *App) ParticipantSession(ctx context.Context, code, deviceToken string) (ParticipantView, error) {
	s, err := a.store.SessionByCode(ctx, code)
	if err != nil {
		return ParticipantView{}, fmt.Errorf("session %s: %w", code, err)
	}
	return participantView(s, deviceID(deviceToken)), nil
}

func (a *App) Join(ctx context.Context, code, deviceToken string, personID int64) (ParticipantView, string, error) {
	if len(deviceToken) != base64.RawURLEncoding.EncodedLen(deviceTokenSize) {
		deviceToken = base64.RawURLEncoding.EncodeToString(a.random.Bytes(deviceTokenSize))
	}
	device := deviceID(deviceToken)
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.Claim(current, personID, device)
	})
	if err != nil {
		return ParticipantView{}, "", fmt.Errorf("join session %s: %w", code, err)
	}
	return participantView(s, device), deviceToken, nil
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
	now := a.clock.Now()
	s, err := a.store.UpdateSession(ctx, code, func(current domain.Session) (domain.Session, error) {
		return domain.LockAnswers(current, device, answers, now)
	})
	if err != nil {
		return ParticipantView{}, fmt.Errorf("lock answers in session %s: %w", code, err)
	}
	return participantView(s, device), nil
}

func participantView(s domain.Session, device string) ParticipantView {
	v := ParticipantView{
		Code: s.Code, Title: s.Title, State: s.State,
		Persons: []NameStatus{}, Questions: []domain.Question{}, MyAnswers: map[int64]int64{},
	}
	if s.State == domain.StateDraft {
		return v
	}
	v.Questions = s.Questions
	for _, p := range s.Persons {
		v.Persons = append(v.Persons, NameStatus{ID: p.ID, Name: p.Name, Taken: p.Device != ""})
	}
	if me, ok := s.PersonOf(device); ok {
		v.MeID = me.ID
		v.MyAnswers = me.Answers
		v.AnswersLocked = me.AnswersLocked()
	}
	return v
}

// Only a hash is stored, so the database alone cannot impersonate a phone.
func deviceID(token string) string {
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
