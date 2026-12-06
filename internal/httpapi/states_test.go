package httpapi_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/httpapi"
)

func changeState(t *testing.T, h http.Handler, c *http.Cookie, code, state string) httpapi.Session {
	t.Helper()
	from := getSession(t, h, c, code).State
	rec := sendJSON(t, h, http.MethodPost, "/api/admin/sessions/"+code+"/state", httpapi.StateChange{From: from, State: state}, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("change to %s: %d %q, want 200", state, rec.Code, rec.Body.String())
	}
	return decode[httpapi.Session](t, rec)
}

func TestAdminMovesASessionThroughItsStatesAndBack(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	created := createSession(t, env.handler, c, newSessionInput())
	if !slices.Equal(created.NextStates, []string{"open"}) {
		t.Errorf("draft next states = %v, want [open]", created.NextStates)
	}

	for _, step := range []struct {
		to   string
		next []string
	}{
		{"open", []string{"ended"}},
		{"ended", []string{"open", "revealed"}},
		{"open", []string{"ended"}},
		{"ended", []string{"open", "revealed"}},
		{"revealed", []string{"ended"}},
		{"ended", []string{"open", "revealed"}},
	} {
		got := changeState(t, env.handler, c, created.Code, step.to)

		if got.State != step.to || !slices.Equal(got.NextStates, step.next) {
			t.Errorf("after %s: state %s, next %v; want next %v", step.to, got.State, got.NextStates, step.next)
		}
		if got := getSession(t, env.handler, c, created.Code); got.State != step.to || len(got.Persons) != 2 {
			t.Errorf("stored after %s: %+v", step.to, got)
		}
	}
}

func TestAStateChangeThatIsNotAllowedIsRefused(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	created := createSession(t, env.handler, c, newSessionInput())

	for _, tt := range []struct {
		state string
		want  int
	}{{"revealed", http.StatusConflict}, {"ended", http.StatusConflict}, {"draft", http.StatusConflict}, {"archived", http.StatusBadRequest}} {
		rec := sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions/"+created.Code+"/state",
			httpapi.StateChange{From: "draft", State: tt.state}, c)

		if rec.Code != tt.want {
			t.Errorf("draft -> %s: %d %q, want %d", tt.state, rec.Code, rec.Body.String(), tt.want)
		}
	}
	if rec := sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions/zzzzz/state",
		httpapi.StateChange{From: "draft", State: "open"}, c); rec.Code != http.StatusNotFound {
		t.Errorf("unknown code: %d, want 404", rec.Code)
	}
	if got := getSession(t, env.handler, c, created.Code); got.State != "draft" {
		t.Errorf("state = %s, want draft", got.State)
	}
}

func TestAStateChangeFromAStaleStateIsRefused(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	code := createSession(t, env.handler, c, newSessionInput()).Code
	changeState(t, env.handler, c, code, "open")
	changeState(t, env.handler, c, code, "ended")
	changeState(t, env.handler, c, code, "revealed")

	rec := sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions/"+code+"/state",
		httpapi.StateChange{From: "open", State: "ended"}, c)

	if rec.Code != http.StatusConflict {
		t.Errorf("open -> ended on a revealed session: %d %q, want 409", rec.Code, rec.Body.String())
	}
	if got := getSession(t, env.handler, c, code); got.State != "revealed" {
		t.Errorf("state = %s, want revealed", got.State)
	}
}

func openInput(s httpapi.Session) httpapi.SessionInput {
	in := httpapi.SessionInput{Title: s.Title}
	for _, q := range s.Questions {
		qi := httpapi.QuestionInput{ID: q.ID, Title: q.Title, Description: q.Description}
		for _, o := range q.Options {
			qi.Options = append(qi.Options, httpapi.OptionInput(o))
		}
		in.Questions = append(in.Questions, qi)
	}
	for _, p := range s.Persons {
		in.Persons = append(in.Persons, httpapi.PersonInput{ID: p.ID, Name: p.Name})
	}
	return in
}

func TestWhileOpenTheAdminFixesTextAndAddsAndDeletesPersons(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	created := changeState(t, env.handler, c, createSession(t, env.handler, c, newSessionInput()).Code, "open")
	edit := openInput(created)
	edit.Questions[0].Title = "One box, or two boxes?"
	edit.Questions[0].Options[1].Label = "Both boxes"
	edit.Persons = []httpapi.PersonInput{edit.Persons[1], {Name: "Cleo"}}

	rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+created.Code, edit, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("edit: %d %q, want 200", rec.Code, rec.Body.String())
	}

	got := getSession(t, env.handler, c, created.Code)
	if got.State != "open" || got.Questions[0].Title != "One box, or two boxes?" || got.Questions[0].Options[1].Label != "Both boxes" {
		t.Errorf("session = %+v", got)
	}
	if len(got.Persons) != 2 || got.Persons[0].Name != "Ben" || got.Persons[1].Name != "Cleo" {
		t.Errorf("persons = %+v", got.Persons)
	}
}

func TestWhileOpenAddingAnOptionIsRefused(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	created := changeState(t, env.handler, c, createSession(t, env.handler, c, newSessionInput()).Code, "open")
	edit := openInput(created)
	edit.Questions[0].Options = append(edit.Questions[0].Options, httpapi.OptionInput{Label: "Neither"})

	rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+created.Code, edit, c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("edit: %d %q, want 400", rec.Code, rec.Body.String())
	}
	if got := getSession(t, env.handler, c, created.Code); len(got.Questions[0].Options) != 2 {
		t.Errorf("options = %+v", got.Questions[0].Options)
	}
}

func TestAnEndedSessionCannotBeEdited(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	code := createSession(t, env.handler, c, newSessionInput()).Code
	changeState(t, env.handler, c, code, "open")
	ended := changeState(t, env.handler, c, code, "ended")
	edit := openInput(ended)
	edit.Title = "Too late"

	rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+code, edit, c)

	if rec.Code != http.StatusConflict {
		t.Errorf("edit: %d %q, want 409", rec.Code, rec.Body.String())
	}
}

func TestEndingKeepsDraftsForAReopenButNeverCountsThem(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem", "Dan")
	g.lockAnswersOf(t, 0, 1)
	q1 := g.session.Questions[0]
	locked := []httpapi.Prediction{{TargetID: g.id(1), QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "100"}}
	if status := g.lockPredictions(t, 0, locked); status != http.StatusOK {
		t.Fatalf("lock predictions of Ana: %d", status)
	}
	g.env.clock.Advance(time.Minute)
	g.lockAnswersOf(t, 2)
	eve := g.addPerson(t, "Eve")
	anaAboutEve := httpapi.PredictionDraft{TargetID: eve, QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 1, "90")}}
	benAboutAna := httpapi.PredictionDraft{TargetID: g.id(0), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "90")}}
	for person, d := range map[int]httpapi.PredictionDraft{0: anaAboutEve, 1: benAboutAna} {
		if status := g.draft(t, person, d); status != http.StatusOK {
			t.Fatalf("draft of person %d: %d", person, status)
		}
	}
	if status := saveAnswer(t, g.env.handler, g.session.Code, q1.ID, q1.Options[1].ID, g.phones[3]); status != http.StatusOK {
		t.Fatalf("draft answer of Dan: %d", status)
	}

	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	if _, ben := g.values(t, g.id(1)); len(ben.Predictions) != 0 {
		t.Errorf("Ben's values after the end = %+v, want no drafts", ben.Predictions)
	}
	if _, dan := g.values(t, g.id(3)); len(dan.Answers) != 0 {
		t.Errorf("Dan's values after the end = %+v, want no draft answer", dan.Answers)
	}
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")
	results := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", ""))
	if got := results.Questions[0].Options[1].Count; got != 0 {
		t.Errorf("%s counts %d answers, want Dan's draft left out", q1.Options[1].Label, got)
	}
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "open")

	if got := g.view(t, 0); !got.PredictionsLocked || len(got.Predictions) != 2 || !slices.Equal(got.NewTargets, []int64{eve}) {
		t.Errorf("Ana after a reopen = %+v, new %v; want her lock, her draft about Eve, and Eve to predict", got.Predictions, got.NewTargets)
	}
	if got := g.view(t, 1).Predictions; len(got) != 1 || got[0].TargetID != g.id(0) {
		t.Errorf("Ben after a reopen = %+v, want his draft back", got)
	}
	if got := g.view(t, 3); got.AnswersLocked || len(got.Answers) != 1 {
		t.Errorf("Dan after a reopen = %+v, want his draft answer back", got.Answers)
	}
	if got := g.view(t, 2); !got.AnswersLocked {
		t.Error("Cem's locked answers must stay")
	}
}
