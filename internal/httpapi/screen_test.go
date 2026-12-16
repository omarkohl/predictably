package httpapi_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"
)

func screen(t *testing.T, h http.Handler, code string) (int, map[string]any) {
	t.Helper()
	rec := send(t, h, http.MethodGet, "/api/sessions/"+code+"/screen", "")
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body
}

func keys(m map[string]any) []string {
	return slices.Sorted(maps.Keys(m))
}

// The beamer is public: whatever it gets, everyone in the room gets.
func TestTheScreenGetsOnlyTitleCodeStateAndTheChecksOfEachName(t *testing.T) {
	g := scoredGroup(t)
	for _, state := range []string{"open", "ended", "revealed", "ended"} {
		if state != "open" {
			changeState(t, g.env.handler, g.admin, g.session.Code, state)
		}
		status, body := screen(t, g.env.handler, g.session.Code)
		if status != http.StatusOK {
			t.Fatalf("%s: screen = %d %v", state, status, body)
		}
		if want := []string{"code", "persons", "state", "title"}; !slices.Equal(keys(body), want) {
			t.Errorf("%s: screen fields = %v, want only %v", state, keys(body), want)
		}
		persons := []string{}
		for _, p := range body["persons"].([]any) {
			p := p.(map[string]any)
			if want := []string{"answered", "name", "predicted"}; !slices.Equal(keys(p), want) {
				t.Errorf("%s: person fields = %v, want only %v", state, keys(p), want)
			}
			persons = append(persons, fmt.Sprintf("%v %v %v", p["name"], p["answered"], p["predicted"]))
		}
		if want := []string{"Ana true true", "Ben true true", "Cem true false"}; !slices.Equal(persons, want) {
			t.Errorf("%s: persons = %v, want %v", state, persons, want)
		}
		if body["state"] != state || body["title"] != "Newcomb night" || body["code"] != g.session.Code {
			t.Errorf("%s: screen = %v", state, body)
		}
	}
}

func TestTheScreenOfADraftShowsNoNames(t *testing.T) {
	env := newTestEnv(t)
	s := createSession(t, env.handler, adminCookie(t, env.handler), twoQuestionInput())

	status, body := screen(t, env.handler, s.Code)

	if status != http.StatusOK || body["state"] != "draft" || len(body["persons"].([]any)) != 0 {
		t.Errorf("draft screen = %d %v, want no names", status, body)
	}
	if status, _ := screen(t, env.handler, "zzzzz"); status != http.StatusNotFound {
		t.Errorf("unknown code: %d, want 404", status)
	}
}
