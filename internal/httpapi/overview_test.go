package httpapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/httpapi"
)

func (g group) overview(t *testing.T) httpapi.AdminOverview {
	t.Helper()
	rec := send(t, g.env.handler, http.MethodGet, "/api/admin/sessions/"+g.session.Code+"/overview", "", g.admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("overview: %d %q, want 200", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "probability") || strings.Contains(rec.Body.String(), "optionId") {
		t.Errorf("overview %s holds values, want only checks and counts", rec.Body.String())
	}
	return decode[httpapi.AdminOverview](t, rec)
}

func (g group) values(t *testing.T, personID int64) (int, httpapi.PersonValues) {
	t.Helper()
	rec := send(t, g.env.handler, http.MethodGet,
		fmt.Sprintf("/api/admin/sessions/%s/persons/%d/values", g.session.Code, personID), "", g.admin)
	if rec.Code != http.StatusOK {
		return rec.Code, httpapi.PersonValues{}
	}
	return rec.Code, decode[httpapi.PersonValues](t, rec)
}

func progress(o httpapi.AdminOverview) []string {
	rows := []string{}
	for _, p := range o.Persons {
		rows = append(rows, fmt.Sprintf("%s claimed=%v answered=%v predicted=%v %d/%d",
			p.Name, p.Claimed, p.Answered, p.Predicted, p.PredictedTargets, p.Targets))
	}
	return rows
}

func TestTheAdminOverviewShowsWhoIsDoneAndHowManyWerePredicted(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem", "Dan")
	g.lockAnswersOf(t, 0, 1, 2)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]
	ben, cem := g.id(1), g.id(2)
	if status := g.lockPredictions(t, 0, []httpapi.Prediction{
		{TargetID: ben, QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "100"},
		{TargetID: ben, QuestionID: q2.ID, OptionID: q2.Options[1].ID, Probability: "50"},
	}); status != http.StatusOK {
		t.Fatalf("lock predictions of Ana: %d", status)
	}
	if status := g.draft(t, 1, httpapi.PredictionDraft{
		TargetID: cem, QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "60")},
	}); status != http.StatusOK {
		t.Fatalf("draft of Ben: %d", status)
	}

	got := g.overview(t)
	want := []string{
		"Ana claimed=true answered=true predicted=true 1/3",
		"Ben claimed=true answered=true predicted=false 0/3",
		"Cem claimed=true answered=true predicted=false 0/3",
		"Dan claimed=true answered=false predicted=false 0/0",
	}
	if got.State != "open" || !slices.Equal(progress(got), want) {
		t.Errorf("overview = %s %v, want open %v", got.State, progress(got), want)
	}

	g.env.clock.Advance(time.Minute)
	if status := g.draft(t, 0, httpapi.PredictionDraft{
		TargetID: g.addPerson(t, "Eve"), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "60")},
	}); status != http.StatusOK {
		t.Fatalf("draft of Ana about Eve, added late: %d", status)
	}
	if row := progress(g.overview(t))[0]; row != "Ana claimed=true answered=true predicted=true 1/4" {
		t.Errorf("after Eve was added: %s, want Ana 1/4 (the draft about Eve is not locked)", row)
	}

	unclaimed := newGroup(t)
	edit := openInput(unclaimed.session)
	edit.Persons = append(edit.Persons, httpapi.PersonInput{Name: "Eve"})
	if rec := sendJSON(t, unclaimed.env.handler, http.MethodPut, "/api/admin/sessions/"+unclaimed.session.Code, edit, unclaimed.admin); rec.Code != http.StatusOK {
		t.Fatalf("add Eve: %d", rec.Code)
	}
	if got := progress(unclaimed.overview(t)); !slices.Equal(got, []string{"Eve claimed=false answered=false predicted=false 0/0"}) {
		t.Errorf("a name nobody chose yet: %v", got)
	}
}

func TestShowValuesGivesTheAdminOnlyTheLockedDataOfOnePerson(t *testing.T) {
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]
	locked := []httpapi.Prediction{
		{TargetID: g.id(1), QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "70"},
		{TargetID: g.id(1), QuestionID: q1.ID, OptionID: q1.Options[1].ID, Probability: "30"},
	}
	if status := g.lockPredictions(t, 0, locked); status != http.StatusOK {
		t.Fatalf("lock predictions of Ana: %d", status)
	}
	g.env.clock.Advance(time.Minute)
	if status := g.draft(t, 0, httpapi.PredictionDraft{
		TargetID: g.addPerson(t, "Dan"), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 1, "90")},
	}); status != http.StatusOK {
		t.Fatalf("draft of Ana about Dan, added late: %d", status)
	}

	if status := g.draft(t, 1, httpapi.PredictionDraft{
		TargetID: g.id(0), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "90")},
	}); status != http.StatusOK {
		t.Fatalf("draft of Ben about Ana: %d", status)
	}

	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")

	status, ana := g.values(t, g.id(0))
	wantAnswers := []httpapi.Answer{choose(q1, 0), choose(q2, 1)}
	if status != http.StatusOK || !ana.AnswersLocked || !slices.Equal(ana.Answers, wantAnswers) {
		t.Errorf("answers of Ana = %d %+v, want %+v locked", status, ana, wantAnswers)
	}
	if !ana.PredictionsLocked || !slices.Equal(sortedPredictions(ana.Predictions), sortedPredictions(locked)) {
		t.Errorf("predictions of Ana = %+v, want only the locked ones %+v", ana.Predictions, locked)
	}
	if _, ben := g.values(t, g.id(1)); ben.PredictionsLocked || len(ben.Predictions) != 0 {
		t.Errorf("Ben locked no predictions, got %+v", ben)
	}

	other := createSession(t, g.env.handler, g.admin, newSessionInput())
	if status, _ := g.values(t, other.Persons[0].ID); status != http.StatusNotFound {
		t.Errorf("a person of another session: %d, want 404", status)
	}
	if rec := send(t, g.env.handler, http.MethodGet, "/api/admin/sessions/"+g.session.Code+"/persons/ana/values", "", g.admin); rec.Code != http.StatusNotFound {
		t.Errorf("a person ID that is not a number: %d, want 404", rec.Code)
	}
}

func TestShowValuesLeavesOutAnswersThatAreNotLocked(t *testing.T) {
	g := newGroup(t, "Ana")
	q1 := g.session.Questions[0]
	if status := saveAnswer(t, g.env.handler, g.session.Code, q1.ID, q1.Options[1].ID, g.phones[0]); status != http.StatusOK {
		t.Fatalf("draft answer: %d", status)
	}

	if _, ana := g.values(t, g.id(0)); ana.AnswersLocked || len(ana.Answers) != 0 {
		t.Errorf("values with a draft answer = %+v, want no answers", ana)
	}
}

func TestEndingDiscardsEveryDraftSoAReopenStartsWithoutThem(t *testing.T) {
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
	for _, d := range []struct {
		person int
		draft  httpapi.PredictionDraft
	}{
		{0, httpapi.PredictionDraft{TargetID: eve, QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 1, "90")}}},
		{1, httpapi.PredictionDraft{TargetID: g.id(0), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "90")}}},
	} {
		if status := g.draft(t, d.person, d.draft); status != http.StatusOK {
			t.Fatalf("draft of person %d: %d", d.person, status)
		}
	}
	if status := saveAnswer(t, g.env.handler, g.session.Code, q1.ID, q1.Options[1].ID, g.phones[3]); status != http.StatusOK {
		t.Fatalf("draft answer of Dan: %d", status)
	}

	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "open")

	if got := g.view(t, 0); !got.PredictionsLocked || !slices.Equal(got.Predictions, locked) {
		t.Errorf("Ana after a reopen = %+v, want only her locked prediction", got.Predictions)
	}
	if got := g.view(t, 1).Predictions; len(got) != 0 {
		t.Errorf("Ben after a reopen = %+v, want his draft gone", got)
	}
	if got := g.view(t, 3); got.AnswersLocked || len(got.Answers) != 0 {
		t.Errorf("Dan after a reopen = %+v, want his draft answer gone", got.Answers)
	}
	if got := g.view(t, 2); !got.AnswersLocked {
		t.Error("Cem's locked answers must stay")
	}
}
