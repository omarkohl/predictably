package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/httpapi"
	"github.com/omarkohl/predictably/internal/store/storetest"
)

func newSessionInput() httpapi.SessionInput {
	return httpapi.SessionInput{
		Title: "Newcomb night",
		Questions: []httpapi.QuestionInput{{
			Title:       "One box or two?",
			Description: "The *predictor* is never wrong.",
			Options:     []httpapi.OptionInput{{Label: "One box"}, {Label: "Two boxes"}},
		}},
		Persons: []httpapi.PersonInput{{Name: "Ana"}, {Name: "Ben"}},
	}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func sendJSON(t *testing.T, h http.Handler, method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return send(t, h, method, path, string(b), cookies...)
}

func createSession(t *testing.T, h http.Handler, c *http.Cookie, input httpapi.SessionInput) httpapi.Session {
	t.Helper()
	rec := sendJSON(t, h, http.MethodPost, "/api/admin/sessions", input, c)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %q, want 201", rec.Code, rec.Body.String())
	}
	return decode[httpapi.Session](t, rec)
}

func listSessions(t *testing.T, h http.Handler, c *http.Cookie) []httpapi.SessionSummary {
	t.Helper()
	rec := send(t, h, http.MethodGet, "/api/admin/sessions", "", c)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d %q, want 200", rec.Code, rec.Body.String())
	}
	return decode[httpapi.SessionList](t, rec).Sessions
}

func getSession(t *testing.T, h http.Handler, c *http.Cookie, code string) httpapi.Session {
	t.Helper()
	rec := send(t, h, http.MethodGet, "/api/admin/sessions/"+code, "", c)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %s: %d %q, want 200", code, rec.Code, rec.Body.String())
	}
	return decode[httpapi.Session](t, rec)
}

func TestAdminCreatesADraftSession(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	created := createSession(t, env.handler, c, newSessionInput())

	got := getSession(t, env.handler, c, created.Code)
	if got.Title != "Newcomb night" || got.State != "draft" || got.CreatedAt != "2026-11-28T18:00:00Z" {
		t.Errorf("session = %+v", got)
	}
	if len(got.Code) != 5 {
		t.Errorf("code %q, want 5 characters", got.Code)
	}
	q := got.Questions
	if len(q) != 1 || q[0].Title != "One box or two?" || q[0].Description != "The *predictor* is never wrong." ||
		len(q[0].Options) != 2 || q[0].Options[0].Label != "One box" || q[0].Options[1].Label != "Two boxes" {
		t.Errorf("questions = %+v", q)
	}
	if len(got.Persons) != 2 || got.Persons[0].Name != "Ana" || got.Persons[1].Name != "Ben" {
		t.Errorf("persons = %+v", got.Persons)
	}
}

func TestCreateRefusesAnInvalidSessionWithAMessage(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	input := newSessionInput()
	input.Questions[0].Options = input.Questions[0].Options[:1]

	rec := sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions", input, c)

	if rec.Code != http.StatusBadRequest || errorMessage(t, rec) != "Question 1 needs at least 2 options." {
		t.Errorf("got %d %q, want 400 with the reason", rec.Code, rec.Body.String())
	}
	if got := listSessions(t, env.handler, c); len(got) != 0 {
		t.Errorf("stored an invalid session: %+v", got)
	}
}

func TestCreateRefusesABodyThatIsNotASession(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	rec := send(t, env.handler, http.MethodPost, "/api/admin/sessions", `{"title": 3}`, c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got %d %q, want 400", rec.Code, rec.Body.String())
	}
}

func TestSessionListShowsTheNewestFirstWithStateDateAndCounts(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	first := newSessionInput()
	first.Title = "First"
	createSession(t, env.handler, c, first)
	env.clock.Advance(24 * time.Hour)
	second := newSessionInput()
	second.Title = "Second"
	second.Questions = append(second.Questions, second.Questions[0])
	second.Persons = nil
	createSession(t, env.handler, c, second)
	third := newSessionInput()
	third.Title = "Third, same time"
	createSession(t, env.handler, c, third)

	got := listSessions(t, env.handler, c)

	var titles []string
	for _, s := range got {
		titles = append(titles, s.Title)
	}
	if !slices.Equal(titles, []string{"Third, same time", "Second", "First"}) {
		t.Fatalf("titles = %v, want newest first", titles)
	}
	if s := got[1]; s.State != "draft" || s.CreatedAt != "2026-11-29T18:00:00Z" || s.QuestionCount != 2 || s.PersonCount != 0 {
		t.Errorf("second = %+v", s)
	}
}

func TestEverySessionGetsItsOwnCode(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	codes := map[string]bool{}

	for range 20 {
		codes[createSession(t, env.handler, c, newSessionInput()).Code] = true
	}

	if len(codes) != 20 {
		t.Errorf("20 sessions got %d codes", len(codes))
	}
}

// scriptedRandom answers each 8-byte request (a code) with the next given
// value, so a test can make two sessions draw the same code.
type scriptedRandom struct {
	codes [][]byte
}

func (r *scriptedRandom) Bytes(n int) []byte {
	if n != 8 || len(r.codes) == 0 {
		return make([]byte, n)
	}
	next := r.codes[0]
	r.codes = r.codes[1:]
	return next
}

func TestACodeIsNeverReusedEvenAfterTheSessionIsDeleted(t *testing.T) {
	same := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	second := []byte{8, 7, 6, 5, 4, 3, 2, 1}
	third := []byte{9, 9, 9, 9, 9, 9, 9, 9}
	env := newTestEnvWithRandom(t, storetest.New(t), &scriptedRandom{codes: [][]byte{same, same, second, same, third}})
	c := adminCookie(t, env.handler)
	first := createSession(t, env.handler, c, newSessionInput())
	if got := createSession(t, env.handler, c, newSessionInput()); got.Code == first.Code {
		t.Fatalf("two sessions share the code %s", first.Code)
	}
	if rec := sendJSON(t, env.handler, http.MethodDelete, "/api/admin/sessions/"+first.Code, struct{}{}, c); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %q", rec.Code, rec.Body.String())
	}

	got := createSession(t, env.handler, c, newSessionInput())

	if got.Code == first.Code {
		t.Errorf("a new session reused the code %s of a deleted one", got.Code)
	}
}

func TestAdminEditsADraftSession(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	created := createSession(t, env.handler, c, newSessionInput())
	q := created.Questions[0]
	edit := httpapi.SessionInput{
		Title: "Newcomb night, take 2",
		Questions: []httpapi.QuestionInput{
			{Title: "Do you have free will?", Options: []httpapi.OptionInput{{Label: "Yes"}, {Label: "No"}, {Label: "Unsure"}}},
			{ID: q.ID, Title: "One box or two boxes?", Options: []httpapi.OptionInput{
				{ID: q.Options[1].ID, Label: "Two boxes"}, {ID: q.Options[0].ID, Label: "Just one box"},
			}},
		},
		Persons: []httpapi.PersonInput{{ID: created.Persons[1].ID, Name: "Ben"}, {Name: "Cleo"}},
	}

	rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+created.Code, edit, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("edit: %d %q, want 200", rec.Code, rec.Body.String())
	}

	got := getSession(t, env.handler, c, created.Code)
	if got.Title != "Newcomb night, take 2" || got.Code != created.Code || got.CreatedAt != created.CreatedAt {
		t.Errorf("session = %+v", got)
	}
	if len(got.Questions) != 2 || got.Questions[0].Title != "Do you have free will?" || len(got.Questions[0].Options) != 3 {
		t.Fatalf("questions = %+v", got.Questions)
	}
	moved := got.Questions[1]
	if moved.ID != q.ID || moved.Description != "" || moved.Options[0].ID != q.Options[1].ID || moved.Options[1].Label != "Just one box" {
		t.Errorf("edited question = %+v", moved)
	}
	if len(got.Persons) != 2 || got.Persons[0].ID != created.Persons[1].ID || got.Persons[1].Name != "Cleo" {
		t.Errorf("persons = %+v", got.Persons)
	}
}

func TestEditRefusesAnInvalidChangeAndKeepsTheSession(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	created := createSession(t, env.handler, c, newSessionInput())
	other := createSession(t, env.handler, c, newSessionInput())
	for name, edit := range map[string]httpapi.SessionInput{
		"no title": {Questions: newSessionInput().Questions},
		"question of another session": {Title: "x", Questions: []httpapi.QuestionInput{{
			ID: other.Questions[0].ID, Title: "x", Options: []httpapi.OptionInput{{Label: "a"}, {Label: "b"}},
		}}},
	} {
		rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+created.Code, edit, c)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %q, want 400", name, rec.Code, rec.Body.String())
		}
	}
	if got := getSession(t, env.handler, c, created.Code); got.Title != "Newcomb night" || len(got.Persons) != 2 {
		t.Errorf("session changed: %+v", got)
	}
}

func TestAdminDeletesASession(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	kept := createSession(t, env.handler, c, newSessionInput())
	deleted := createSession(t, env.handler, c, newSessionInput())

	rec := sendJSON(t, env.handler, http.MethodDelete, "/api/admin/sessions/"+deleted.Code, struct{}{}, c)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %q, want 204", rec.Code, rec.Body.String())
	}
	if got := listSessions(t, env.handler, c); len(got) != 1 || got[0].Code != kept.Code {
		t.Errorf("list = %+v, want only %s", got, kept.Code)
	}
	if rec := send(t, env.handler, http.MethodGet, "/api/admin/sessions/"+deleted.Code, "", c); rec.Code != http.StatusNotFound {
		t.Errorf("get deleted: %d, want 404", rec.Code)
	}
}

func TestUnknownSessionCodesAnswerNotFound(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	for _, rec := range []*httptest.ResponseRecorder{
		send(t, env.handler, http.MethodGet, "/api/admin/sessions/zzzzz", "", c),
		sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/zzzzz", newSessionInput(), c),
		sendJSON(t, env.handler, http.MethodDelete, "/api/admin/sessions/zzzzz", struct{}{}, c),
		sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions/zzzzz/duplicate", struct{}{}, c),
	} {
		if rec.Code != http.StatusNotFound || errorMessage(t, rec) != "session not found" {
			t.Errorf("got %d %q, want 404 session not found", rec.Code, rec.Body.String())
		}
	}
}

func TestAdminDuplicatesASessionWithoutItsData(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	original := createSession(t, env.handler, c, newSessionInput())
	env.clock.Advance(time.Hour)

	rec := sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions/"+original.Code+"/duplicate", struct{}{}, c)

	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicate: %d %q, want 201", rec.Code, rec.Body.String())
	}
	copied := getSession(t, env.handler, c, decode[httpapi.Session](t, rec).Code)
	if copied.Code == original.Code || copied.Title != "Newcomb night (copy)" || copied.State != "draft" ||
		copied.CreatedAt != "2026-11-28T19:00:00Z" {
		t.Errorf("copy = %+v", copied)
	}
	if len(copied.Questions) != 1 || copied.Questions[0].ID == original.Questions[0].ID ||
		copied.Questions[0].Description != original.Questions[0].Description ||
		copied.Questions[0].Options[1].Label != "Two boxes" || len(copied.Persons) != 2 || copied.Persons[1].Name != "Ben" {
		t.Errorf("copy content = %+v", copied)
	}
	if got := listSessions(t, env.handler, c); len(got) != 2 || got[0].Code != copied.Code {
		t.Errorf("list = %+v, want the copy first", got)
	}
}
