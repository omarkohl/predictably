package httpapi_test

import (
	"net/http"
	"slices"
	"testing"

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
