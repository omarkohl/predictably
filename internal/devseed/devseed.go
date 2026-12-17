// Package devseed fills an empty development database with one session in each
// state, through the app's use cases.
package devseed

import (
	"context"
	"fmt"
	"strconv"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/domain"
)

type style int

const (
	noPredictions style = iota
	likeMe
	knowsThem
	unsure
)

type guest struct {
	name string
	// answers holds an option index per question; nil = the name was not chosen.
	answers []int
	locked  bool
	style   style
}

type plan struct {
	title  string
	state  domain.State
	guests []guest
}

var questions = []domain.Question{
	{
		Title: "One box or two?",
		Description: "A predictor that is almost always right has filled two boxes. " +
			"Box A holds 1,000 €. Box B holds 1,000,000 € **only if** it predicted you take box B alone.\n\n" +
			"See [Newcomb's paradox](https://en.wikipedia.org/wiki/Newcomb%27s_paradox).",
		Options: []domain.Option{{Label: "One box"}, {Label: "Two boxes"}},
	},
	{
		Title:   "Tea or coffee?",
		Options: []domain.Option{{Label: "Tea"}, {Label: "Coffee"}, {Label: "Neither"}},
	},
}

var plans = []plan{
	{title: "Board game night", state: domain.StateDraft, guests: []guest{
		{name: "Ana"}, {name: "Ben"}, {name: "Cy"},
	}},
	{title: "Newcomb meetup", state: domain.StateOpen, guests: []guest{
		{name: "Ana", answers: []int{0, 1}, locked: true, style: knowsThem},
		{name: "Ben", answers: []int{1, 0}, locked: true},
		{name: "Cy", answers: []int{0, 2}},
		{name: "Dee"},
		{name: "Eve"},
	}},
	{title: "Philosophy pub", state: domain.StateEnded, guests: []guest{
		{name: "Ana", answers: []int{0, 1}, locked: true, style: likeMe},
		{name: "Ben", answers: []int{1, 1}, locked: true, style: knowsThem},
		{name: "Cy", answers: []int{0, 0}, locked: true, style: unsure},
		{name: "Dee", answers: []int{1, 2}, locked: true},
	}},
	{title: "Team offsite", state: domain.StateRevealed, guests: []guest{
		{name: "Ana", answers: []int{0, 1}, locked: true, style: knowsThem},
		{name: "Ben", answers: []int{1, 0}, locked: true, style: likeMe},
		{name: "Cy", answers: []int{0, 1}, locked: true, style: unsure},
		{name: "Dee", answers: []int{1, 1}, locked: true, style: likeMe},
		{name: "Eve", answers: []int{0, 2}, locked: true},
	}},
}

// Seed reports whether it created the sessions; it changes nothing in a
// database that already has sessions.
func Seed(ctx context.Context, a *app.App, password string) (bool, error) {
	admin, err := a.LogIn(password)
	if err != nil {
		return false, fmt.Errorf("log in: %w", err)
	}
	existing, err := a.ListSessions(ctx, admin.Token)
	if err != nil {
		return false, fmt.Errorf("list sessions: %w", err)
	}
	if len(existing) > 0 {
		return false, nil
	}
	for _, p := range plans {
		if err := seedSession(ctx, a, admin.Token, p); err != nil {
			return false, fmt.Errorf("seed %q: %w", p.title, err)
		}
	}
	return true, nil
}

func seedSession(ctx context.Context, a *app.App, token string, p plan) error {
	input := domain.Session{Title: p.title, Questions: questions}
	for _, g := range p.guests {
		input.Persons = append(input.Persons, domain.Person{Name: g.name})
	}
	s, err := a.CreateSession(ctx, token, input)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	if p.state == domain.StateDraft {
		return nil
	}
	if s, err = a.ChangeState(ctx, token, s.Code, domain.StateDraft, domain.StateOpen); err != nil {
		return fmt.Errorf("open: %w", err)
	}
	devices := make([]string, len(p.guests))
	for i, g := range p.guests {
		if g.answers == nil {
			continue
		}
		if _, devices[i], err = a.Join(ctx, s.Code, "", s.Persons[i].ID, ""); err != nil {
			return fmt.Errorf("join as %s: %w", g.name, err)
		}
		if err := answer(ctx, a, s, devices[i], g); err != nil {
			return fmt.Errorf("answers of %s: %w", g.name, err)
		}
	}
	for i, g := range p.guests {
		if g.style == noPredictions {
			continue
		}
		if _, err := a.LockPredictions(ctx, s.Code, devices[i], predictions(s, p.guests, i)); err != nil {
			return fmt.Errorf("lock predictions of %s: %w", g.name, err)
		}
	}
	for _, step := range [][2]domain.State{
		{domain.StateOpen, domain.StateEnded},
		{domain.StateEnded, domain.StateRevealed},
	} {
		if p.state == step[0] {
			return nil
		}
		if _, err := a.ChangeState(ctx, token, s.Code, step[0], step[1]); err != nil {
			return fmt.Errorf("move to %s: %w", step[1], err)
		}
	}
	return nil
}

func answer(ctx context.Context, a *app.App, s domain.Session, device string, g guest) error {
	answers := map[int64]int64{}
	for q, option := range g.answers {
		answers[s.Questions[q].ID] = s.Questions[q].Options[option].ID
	}
	if g.locked {
		if _, err := a.LockAnswers(ctx, s.Code, device, answers); err != nil {
			return fmt.Errorf("lock: %w", err)
		}
		return nil
	}
	for question, option := range answers {
		if _, err := a.SaveAnswer(ctx, s.Code, device, question, option); err != nil {
			return fmt.Errorf("save a draft: %w", err)
		}
	}
	return nil
}

func predictions(s domain.Session, guests []guest, predictor int) map[domain.PredictionKey]string {
	values := map[domain.PredictionKey]string{}
	me := guests[predictor]
	for t, target := range guests {
		if t == predictor || !target.locked {
			continue
		}
		for q, question := range s.Questions {
			guess, percent := target.answers[q], 70
			switch me.style {
			case likeMe:
				guess, percent = me.answers[q], 80
			case unsure:
				percent = 50
			case noPredictions, knowsThem:
			}
			for o, p := range spread(len(question.Options), guess, percent) {
				key := domain.PredictionKey{Target: s.Persons[t].ID, Question: question.ID, Option: question.Options[o].ID}
				values[key] = strconv.Itoa(p)
			}
		}
	}
	return values
}

// spread puts percent on one option and splits the rest in whole percents, so
// every total is exactly 100.
func spread(options, on, percent int) []int {
	out := make([]int, options)
	rest := 100 - percent
	for o := range out {
		if o != on {
			out[o] = rest / (options - 1)
		}
	}
	out[on] = 100
	for o, p := range out {
		if o != on {
			out[on] -= p
		}
	}
	return out
}
