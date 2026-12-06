package httpapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/httpapi"
)

type group struct {
	env     testEnv
	admin   *http.Cookie
	session httpapi.Session
	phones  []*http.Cookie
}

// newGroup opens a two-question session where every person has chosen a name.
func newGroup(t *testing.T, names ...string) group {
	t.Helper()
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	in := twoQuestionInput()
	in.Persons = nil
	for _, n := range names {
		in.Persons = append(in.Persons, httpapi.PersonInput{Name: n})
	}
	s := changeState(t, env.handler, c, createSession(t, env.handler, c, in).Code, "open")
	g := group{env: env, admin: c, session: s}
	for _, p := range s.Persons {
		g.phones = append(g.phones, mustJoin(t, env.handler, s.Code, p.ID))
	}
	return g
}

func (g group) lockAnswersOf(t *testing.T, persons ...int) {
	t.Helper()
	answers := []httpapi.Answer{choose(g.session.Questions[0], 0), choose(g.session.Questions[1], 1)}
	for _, i := range persons {
		if status := lockAnswers(t, g.env.handler, g.session.Code, answers, g.phones[i]); status != http.StatusOK {
			t.Fatalf("lock answers of person %d: %d", i, status)
		}
	}
}

func (g group) view(t *testing.T, person int) httpapi.ParticipantSession {
	t.Helper()
	return viewSession(t, g.env.handler, g.session.Code, g.phones[person])
}

func (g group) id(person int) int64 {
	return g.session.Persons[person].ID
}

func (g group) draft(t *testing.T, person int, d httpapi.PredictionDraft) int {
	t.Helper()
	return sendJSON(t, g.env.handler, http.MethodPost, "/api/sessions/"+g.session.Code+"/prediction", d, g.phones[person]).Code
}

func (g group) lockPredictions(t *testing.T, person int, p []httpapi.Prediction) int {
	t.Helper()
	return sendJSON(t, g.env.handler, http.MethodPost, "/api/sessions/"+g.session.Code+"/lock-predictions",
		httpapi.LockPredictionsRequest{Predictions: p}, g.phones[person]).Code
}

func value(q httpapi.Question, option int, p string) httpapi.OptionValue {
	return httpapi.OptionValue{OptionID: q.Options[option].ID, Probability: p}
}

func (g group) addPerson(t *testing.T, name string) int64 {
	t.Helper()
	edit := openInput(getSession(t, g.env.handler, g.admin, g.session.Code))
	edit.Persons = append(edit.Persons, httpapi.PersonInput{Name: name})
	rec := sendJSON(t, g.env.handler, http.MethodPut, "/api/admin/sessions/"+g.session.Code, edit, g.admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("add %s: %d %q", name, rec.Code, rec.Body.String())
	}
	got := decode[httpapi.Session](t, rec)
	return got.Persons[len(got.Persons)-1].ID
}

func TestThePersonsToPredictAreAllOthersInAStableOrder(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem", "Dan", "Eve", "Fay")
	if got := g.view(t, 0); len(got.Targets) != 0 {
		t.Errorf("targets before the own answers are locked = %v, want none", got.Targets)
	}
	g.lockAnswersOf(t, 0, 1, 2, 3, 4)

	orders := map[string]bool{}
	for p := range 5 {
		got := g.view(t, p)
		want := []int64{}
		for o := range 6 {
			if o != p {
				want = append(want, g.id(o))
			}
		}
		if !sameMembers(got.Targets, want) {
			t.Fatalf("person %d predicts %v, want all others %v, Fay without answers too", p, got.Targets, want)
		}
		if again := g.view(t, p); !slices.Equal(again.Targets, got.Targets) {
			t.Errorf("person %d: order changed on reload: %v, then %v", p, got.Targets, again.Targets)
		}
		orders[relativeOrder(got.Targets)] = true
	}
	if len(orders) == 1 {
		t.Error("every predictor got the same order, want a random order per predictor")
	}

	g.env.clock.Advance(time.Minute)
	before := g.view(t, 0).Targets
	g.lockAnswersOf(t, 5)
	if got := g.view(t, 0).Targets; !slices.Equal(got, before) {
		t.Errorf("after Fay locks late: %v, want the order unchanged %v", got, before)
	}
	gus := g.addPerson(t, "Gus")
	if got := g.view(t, 0).Targets; !slices.Equal(got, append(slices.Clone(before), gus)) {
		t.Errorf("after the admin adds Gus: %v, want %v with Gus at the end", got, before)
	}
}

func sameMembers(a, b []int64) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

// relativeOrder ignores the own ID, so orders of different predictors compare.
func relativeOrder(ids []int64) string {
	var b []byte
	for i := range ids {
		for j := i + 1; j < len(ids); j++ {
			if ids[i] < ids[j] {
				b = append(b, '<')
			} else {
				b = append(b, '>')
			}
		}
	}
	return string(b)
}

func TestAPredictionDraftIsKeptOnTheServerAndSeenOnlyByThePredictor(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1, 2)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]

	for _, d := range []httpapi.PredictionDraft{
		{TargetID: g.id(1), QuestionID: q2.ID, Values: []httpapi.OptionValue{value(q2, 0, "50"), value(q2, 2, "12.5")}},
		{TargetID: g.id(2), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 1, "70")}},
		{TargetID: g.id(1), QuestionID: q2.ID, Values: []httpapi.OptionValue{value(q2, 1, "33.333333333333333333")}},
	} {
		if status := g.draft(t, 0, d); status != http.StatusOK {
			t.Fatalf("draft %+v: %d, want 200", d, status)
		}
	}

	got := g.view(t, 0)
	want := []httpapi.Prediction{
		{TargetID: g.id(1), QuestionID: q2.ID, OptionID: q2.Options[1].ID, Probability: "33.333333333333333333"},
		{TargetID: g.id(2), QuestionID: q1.ID, OptionID: q1.Options[1].ID, Probability: "70"},
	}
	if !slices.Equal(got.Predictions, want) || got.PredictionsLocked {
		t.Errorf("predictions = %+v (locked %v), want %+v", got.Predictions, got.PredictionsLocked, want)
	}
	for _, other := range []int{1, 2} {
		if p := g.view(t, other).Predictions; len(p) != 0 {
			t.Errorf("person %d sees predictions %+v, want none", other, p)
		}
	}
}

func sortedPredictions(p []httpapi.Prediction) []httpapi.Prediction {
	return slices.SortedFunc(slices.Values(p), func(a, b httpapi.Prediction) int {
		if a.TargetID != b.TargetID {
			return int(a.TargetID - b.TargetID)
		}
		if a.QuestionID != b.QuestionID {
			return int(a.QuestionID - b.QuestionID)
		}
		return int(a.OptionID - b.OptionID)
	})
}

func TestAPredictionDraftIsRefusedWhenItBreaksTheRules(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]
	ok := httpapi.PredictionDraft{TargetID: g.id(1), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "60")}}

	cases := []struct {
		name   string
		person int
		draft  httpapi.PredictionDraft
		want   int
	}{
		{"before the own answers are locked", 2, ok, http.StatusConflict},
		{"about oneself", 0, httpapi.PredictionDraft{TargetID: g.id(0), QuestionID: q1.ID}, http.StatusBadRequest},
		{"about a person of another session", 0, httpapi.PredictionDraft{TargetID: 9999, QuestionID: q1.ID}, http.StatusBadRequest},
		{"with an option of another question", 0, httpapi.PredictionDraft{
			TargetID: g.id(1), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q2, 0, "10")},
		}, http.StatusBadRequest},
		{"above 100", 0, httpapi.PredictionDraft{
			TargetID: g.id(1), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "100.5")},
		}, http.StatusBadRequest},
		{"not a number", 0, httpapi.PredictionDraft{
			TargetID: g.id(1), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "NaN")},
		}, http.StatusBadRequest},
	}
	for _, tc := range cases {
		if status := g.draft(t, tc.person, tc.draft); status != tc.want {
			t.Errorf("draft %s: %d, want %d", tc.name, status, tc.want)
		}
	}
	stranger := sendJSON(t, g.env.handler, http.MethodPost, "/api/sessions/"+g.session.Code+"/prediction", ok)
	if stranger.Code != http.StatusForbidden {
		t.Errorf("draft without a name: %d, want 403", stranger.Code)
	}

	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	if status := g.draft(t, 0, ok); status != http.StatusConflict {
		t.Errorf("draft in an ended session: %d, want 409", status)
	}
}

func TestLockingPredictionsNeedsEveryTotalAt100AndIsFinal(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1, 2)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]
	ben, cem := g.id(1), g.id(2)
	p := func(target int64, q httpapi.Question, option int, v string) httpapi.Prediction {
		return httpapi.Prediction{TargetID: target, QuestionID: q.ID, OptionID: q.Options[option].ID, Probability: v}
	}

	if status := g.lockPredictions(t, 0, []httpapi.Prediction{p(ben, q1, 0, "60"), p(ben, q1, 1, "30")}); status != http.StatusBadRequest {
		t.Errorf("lock with a total of 90: %d, want 400", status)
	}
	if status := g.lockPredictions(t, 0, []httpapi.Prediction{p(ben, q2, 0, "80"), p(ben, q2, 1, "30")}); status != http.StatusBadRequest {
		t.Errorf("lock with set values above 100: %d, want 400", status)
	}

	final := []httpapi.Prediction{
		p(ben, q1, 0, "60"), p(ben, q1, 1, "40"),
		p(ben, q2, 2, "75"),
		p(cem, q2, 0, "33.333333333333333333"), p(cem, q2, 1, "33.333333333333333333"), p(cem, q2, 2, "33.333333333333333333"),
	}
	if status := g.draft(t, 0, httpapi.PredictionDraft{TargetID: cem, QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "90")}}); status != http.StatusOK {
		t.Fatalf("draft: %d", status)
	}
	if status := g.lockPredictions(t, 0, final); status != http.StatusOK {
		t.Fatalf("lock: %d, want 200", status)
	}
	got := g.view(t, 0)
	if !got.PredictionsLocked || !slices.Equal(sortedPredictions(got.Predictions), sortedPredictions(final)) {
		t.Errorf("after lock = %+v (locked %v), want exactly the locked predictions", got.Predictions, got.PredictionsLocked)
	}

	if status := g.lockPredictions(t, 0, final); status != http.StatusOK {
		t.Errorf("the same lock again (a retry): %d, want 200", status)
	}
	if status := g.lockPredictions(t, 0, final[:2]); status != http.StatusConflict {
		t.Errorf("another lock with other predictions: %d, want 409", status)
	}
	if status := g.draft(t, 0, httpapi.PredictionDraft{TargetID: ben, QuestionID: q1.ID}); status != http.StatusConflict {
		t.Errorf("draft after the lock: %d, want 409", status)
	}
	if status := g.lockPredictions(t, 1, nil); status != http.StatusOK {
		t.Errorf("lock with nothing set (all uniform): %d, want 200", status)
	}
}

func TestAnEditByTheAdminKeepsPredictions(t *testing.T) {
	g := newGroup(t, "Ana", "Ben")
	g.lockAnswersOf(t, 0, 1)
	q1 := g.session.Questions[0]
	if status := g.draft(t, 0, httpapi.PredictionDraft{TargetID: g.id(1), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "60")}}); status != http.StatusOK {
		t.Fatalf("draft: %d", status)
	}

	edit := openInput(g.session)
	edit.Questions[0].Title = "One box, or two?"
	if rec := sendJSON(t, g.env.handler, http.MethodPut, "/api/admin/sessions/"+g.session.Code, edit, g.admin); rec.Code != http.StatusOK {
		t.Fatalf("edit: %d %q", rec.Code, rec.Body.String())
	}

	got := g.view(t, 0)
	if len(got.Predictions) != 1 || len(got.Targets) != 1 {
		t.Errorf("after the edit = %+v, want the draft and the order kept", got)
	}
}

func TestAPredictionLockWithNoOneToPredictStaysLocked(t *testing.T) {
	g := newGroup(t, "Ana")
	g.lockAnswersOf(t, 0)

	if status := g.lockPredictions(t, 0, nil); status != http.StatusOK {
		t.Fatalf("lock with nobody to predict: %d, want 200", status)
	}

	if got := g.view(t, 0); !got.PredictionsLocked {
		t.Errorf("after a reload = %+v, want the predictions locked", got)
	}
}

func TestEveryoneSeesWhoAnsweredAndPredictedButNoValues(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1)
	q1 := g.session.Questions[0]
	if status := g.lockPredictions(t, 0, []httpapi.Prediction{
		{TargetID: g.id(1), QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "100"},
	}); status != http.StatusOK {
		t.Fatalf("lock predictions: %d", status)
	}

	for _, viewer := range []int{1, 2} {
		got := g.view(t, viewer)
		checks := []string{}
		for _, p := range got.Persons {
			checks = append(checks, fmt.Sprintf("%s %v %v", p.Name, p.Answered, p.Predicted))
		}
		want := []string{"Ana true true", "Ben true false", "Cem false false"}
		if !slices.Equal(checks, want) {
			t.Errorf("person %d sees %v, want %v", viewer, checks, want)
		}
		if len(got.Predictions) != 0 {
			t.Errorf("person %d sees predictions %+v, want none", viewer, got.Predictions)
		}
	}
}

func TestAfterTheLockOnlyPersonsTheAdminAddedLaterCanBeAdded(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1)
	q1 := g.session.Questions[0]
	ben, cem := g.id(1), g.id(2)
	p := func(target int64, option int, v string) httpapi.Prediction {
		return httpapi.Prediction{TargetID: target, QuestionID: q1.ID, OptionID: q1.Options[option].ID, Probability: v}
	}
	first := []httpapi.Prediction{p(ben, 0, "70"), p(ben, 1, "30"), p(cem, 0, "20"), p(cem, 1, "80")}
	if status := g.lockPredictions(t, 0, first); status != http.StatusOK {
		t.Fatalf("lock predictions about Ben and Cem, who has not answered: %d", status)
	}

	g.env.clock.Advance(time.Minute)
	g.lockAnswersOf(t, 2)
	if got := g.view(t, 0).NewTargets; len(got) != 0 {
		t.Errorf("new persons after Cem answered = %v, want none", got)
	}
	g.env.clock.Advance(time.Minute)
	dan := g.addPerson(t, "Dan")
	if got := g.view(t, 0).NewTargets; !slices.Equal(got, []int64{dan}) {
		t.Fatalf("new persons after the admin added Dan = %v, want [Dan]", got)
	}
	if status := g.draft(t, 0, httpapi.PredictionDraft{TargetID: ben, QuestionID: q1.ID}); status != http.StatusConflict {
		t.Errorf("draft about Ben, locked before: %d, want 409", status)
	}
	if status := g.draft(t, 0, httpapi.PredictionDraft{
		TargetID: dan, QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "60")},
	}); status != http.StatusOK {
		t.Errorf("draft about Dan, new: %d, want 200", status)
	}
	changed := append([]httpapi.Prediction{p(ben, 0, "10"), p(ben, 1, "90")}, first[2:]...)
	changed = append(changed, p(dan, 0, "60"), p(dan, 1, "40"))
	if status := g.lockPredictions(t, 0, changed); status != http.StatusConflict {
		t.Errorf("lock that changes Ben: %d, want 409", status)
	}
	added := append(slices.Clone(first), p(dan, 0, "60"), p(dan, 1, "40"))
	if status := g.lockPredictions(t, 0, added); status != http.StatusOK {
		t.Fatalf("lock that adds Dan: %d, want 200", status)
	}
	got := g.view(t, 0)
	if len(got.NewTargets) != 0 || !slices.Equal(sortedPredictions(got.Predictions), sortedPredictions(added)) {
		t.Errorf("after adding Dan = %+v, want Dan locked and no new persons", got)
	}
	if status := g.lockPredictions(t, 0, added); status != http.StatusOK {
		t.Errorf("the same lock again (a retry): %d, want 200", status)
	}

	g.env.clock.Advance(time.Minute)
	eve := g.addPerson(t, "Eve")
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	if got := g.view(t, 0).NewTargets; len(got) != 0 {
		t.Errorf("new persons once ended = %v, want none", got)
	}
	if status := g.draft(t, 0, httpapi.PredictionDraft{TargetID: eve, QuestionID: q1.ID}); status != http.StatusConflict {
		t.Errorf("draft about Eve once ended: %d, want 409", status)
	}
}
