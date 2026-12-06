package httpapi_test

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/omarkohl/predictably/internal/httpapi"
)

func (g group) results(t *testing.T, phone *http.Cookie) (int, string) {
	t.Helper()
	var cookies []*http.Cookie
	if phone != nil {
		cookies = append(cookies, phone)
	}
	rec := send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", "", cookies...)
	return rec.Code, rec.Body.String()
}

func (g group) adminResults(t *testing.T) (int, string) {
	t.Helper()
	rec := send(t, g.env.handler, http.MethodGet, "/api/admin/sessions/"+g.session.Code+"/results", "", g.admin)
	return rec.Code, rec.Body.String()
}

// scoredGroup: everyone answers the same; Ana predicts Ben right and leaves Cem
// at uniform, Ben locks without setting anything, Cem never locks.
func scoredGroup(t *testing.T) group {
	t.Helper()
	g := newGroup(t, "Ana", "Ben", "Cem")
	g.lockAnswersOf(t, 0, 1, 2)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]
	ben := g.id(1)
	if status := g.lockPredictions(t, 0, []httpapi.Prediction{
		{TargetID: ben, QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "100"},
		{TargetID: ben, QuestionID: q2.ID, OptionID: q2.Options[1].ID, Probability: "100"},
	}); status != http.StatusOK {
		t.Fatalf("lock predictions of Ana: %d", status)
	}
	if status := g.lockPredictions(t, 1, nil); status != http.StatusOK {
		t.Fatalf("lock predictions of Ben: %d", status)
	}
	if status := g.draft(t, 2, httpapi.PredictionDraft{
		TargetID: g.id(0), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 0, "100")},
	}); status != http.StatusOK {
		t.Fatalf("draft of Cem: %d", status)
	}
	return g
}

func TestNoResultsLeaveTheServerBeforeTheReveal(t *testing.T) {
	g := scoredGroup(t)
	check := func(stage string) {
		t.Helper()
		for i, phone := range append(slices.Clone(g.phones), nil) {
			status, body := g.results(t, phone)
			if status != http.StatusConflict || strings.Contains(body, "score") || strings.Contains(body, "Ben") {
				t.Errorf("%s: results for phone %d = %d %s, want 409 without results", stage, i, status, body)
			}
		}
		if status, body := g.adminResults(t); status != http.StatusConflict || strings.Contains(body, "score") {
			t.Errorf("%s: admin results = %d %s, want 409 without results", stage, status, body)
		}
		for i := range g.phones {
			if rec := g.personResults(t, g.id(i)); rec.Code != http.StatusConflict || strings.Contains(rec.Body.String(), "Ben") {
				t.Errorf("%s: results of person %d = %d %s, want 409 without results", stage, i, rec.Code, rec.Body.String())
			}
			if rec := g.adminPersonResults(t, g.id(i)); rec.Code != http.StatusConflict || strings.Contains(rec.Body.String(), "Ben") {
				t.Errorf("%s: admin results of person %d = %d %s, want 409 without results", stage, i, rec.Code, rec.Body.String())
			}
		}
	}

	check("open")
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	check("ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")
	if status, _ := g.results(t, g.phones[0]); status != http.StatusOK {
		t.Errorf("revealed: results = %d, want 200", status)
	}
	if status, _ := g.adminResults(t); status != http.StatusOK {
		t.Errorf("revealed: admin results = %d, want 200", status)
	}
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	check("hidden again")
}

func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func calls(cs []httpapi.ScoredCall) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, fmt.Sprintf("%s/%s=%s %.0f%% %.4f", c.TargetName, c.QuestionTitle, c.Answer, c.Probability, c.Score))
	}
	return out
}

func TestAfterTheRevealEveryoneSeesTheRankingAndTheirOwnScore(t *testing.T) {
	g := scoredGroup(t)
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")

	rec := send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", "", g.phones[0])
	if rec.Code != http.StatusOK {
		t.Fatalf("results: %d %s", rec.Code, rec.Body.String())
	}
	got := decode[httpapi.Results](t, rec)

	if got.Title != "Newcomb night" || !near(got.Reference, 7.0/12) {
		t.Errorf("title %q, reference %v, want Newcomb night, 7/12", got.Title, got.Reference)
	}
	ranking := []string{}
	for _, r := range got.Ranking {
		ranking = append(ranking, fmt.Sprintf("#%d %s %.4f", r.Rank, r.Name, r.Score))
	}
	if want := []string{"#1 Ana 0.2917", "#2 Ben 0.5833"}; !slices.Equal(ranking, want) {
		t.Errorf("ranking = %v, want %v (Cem never locked)", ranking, want)
	}
	me := got.Me
	if me.Name != "Ana" || !me.Scored || me.Rank != 1 || !near(me.Score, 7.0/24) {
		t.Errorf("me = %+v, want Ana scored 7/24 at rank 1", me)
	}
	if want := []string{"Ben/One box or two?=One box 100% 0.0000", "Ben/Tea or coffee?=Coffee 100% 0.0000"}; !slices.Equal(calls(me.BestCalls), want) {
		t.Errorf("best calls = %v, want %v", calls(me.BestCalls), want)
	}
	if want := []string{"Cem/Tea or coffee?=Coffee 33% 0.6667", "Cem/One box or two?=One box 50% 0.5000"}; !slices.Equal(calls(me.BiggestMisses), want) {
		t.Errorf("biggest misses = %v, want %v", calls(me.BiggestMisses), want)
	}

	cem := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", "", g.phones[2]))
	if cem.Me.Name != "Cem" || cem.Me.Scored || len(cem.Me.BestCalls) != 0 {
		t.Errorf("Cem's results = %+v, want Cem without a score", cem.Me)
	}
	stranger := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", ""))
	if stranger.Me.PersonID != 0 || len(stranger.Ranking) != 2 {
		t.Errorf("results without a name = %+v, want the ranking and no own results", stranger)
	}
}

func TestTheGroupResultsShowAnswersRankingAndPredictability(t *testing.T) {
	g := scoredGroup(t)
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")

	got := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", ""))

	answers := []string{}
	for _, q := range got.Questions {
		for _, o := range q.Options {
			answers = append(answers, fmt.Sprintf("%s %s=%d", q.Title, o.Label, o.Count))
		}
	}
	want := []string{
		"One box or two? One box=3", "One box or two? Two boxes=0",
		"Tea or coffee? Tea=0", "Tea or coffee? Coffee=3", "Tea or coffee? Neither=0",
	}
	if !slices.Equal(answers, want) {
		t.Errorf("answers = %v, want %v", answers, want)
	}
	predictable := []string{}
	for _, p := range got.Predictability {
		predictable = append(predictable, fmt.Sprintf("#%d %s %.4f", p.Rank, p.Name, p.Score))
	}
	if want := []string{"#1 Ben 0.0000", "#2 Ana 0.5833", "#2 Cem 0.5833"}; !slices.Equal(predictable, want) {
		t.Errorf("predictability = %v, want %v", predictable, want)
	}
	if len(got.Unranked) != 1 || got.Unranked[0].Name != "Cem" {
		t.Errorf("unranked = %+v, want Cem", got.Unranked)
	}
}

func revealedGroup(t *testing.T) group {
	t.Helper()
	g := scoredGroup(t)
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")
	return g
}

func (g group) personResults(t *testing.T, personID int64) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, g.env.handler, http.MethodGet, fmt.Sprintf("/api/sessions/%s/results/persons/%d", g.session.Code, personID), "")
}

func (g group) adminPersonResults(t *testing.T, personID int64) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, g.env.handler, http.MethodGet,
		fmt.Sprintf("/api/admin/sessions/%s/results/persons/%d", g.session.Code, personID), "", g.admin)
}

func TestTheAdminSeesTheSamePersonResultsAsTheParticipants(t *testing.T) {
	g := revealedGroup(t)

	rec := g.adminPersonResults(t, g.id(0))

	if want := g.personResults(t, g.id(0)).Body.String(); rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("admin person results = %d %s, want 200 %s", rec.Code, rec.Body.String(), want)
	}
	if rec := g.adminPersonResults(t, 999999); rec.Code != http.StatusNotFound {
		t.Errorf("unknown person: %d, want 404", rec.Code)
	}
}

func TestThePeopleAreListedByRankWithTheirAnswers(t *testing.T) {
	g := revealedGroup(t)

	got := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, "/api/sessions/"+g.session.Code+"/results", ""))

	people := []string{}
	for _, p := range got.People {
		people = append(people, fmt.Sprintf("%s scored=%t #%d %.4f %v", p.Name, p.Scored, p.Rank, p.Score, p.Answers))
	}
	want := []string{
		"Ana scored=true #1 0.2917 [One box Coffee]",
		"Ben scored=true #2 0.5833 [One box Coffee]",
		"Cem scored=false #0 0.0000 [One box Coffee]",
	}
	if !slices.Equal(people, want) {
		t.Errorf("people = %v, want %v", people, want)
	}
}

func TestAPersonsResultsShowTheirAnswersTheGroupsMeanAndAllTheirPredictions(t *testing.T) {
	g := revealedGroup(t)

	rec := g.personResults(t, g.id(0))
	if rec.Code != http.StatusOK {
		t.Fatalf("person results: %d %s", rec.Code, rec.Body.String())
	}
	got := decode[httpapi.PersonResults](t, rec)

	answers := []string{}
	for _, a := range got.Answers {
		answers = append(answers, fmt.Sprintf("%s=%s answered=%t predicted=%t %.1f%%", a.QuestionTitle, a.Answer, a.Answered, a.Predicted, a.GroupProbability))
	}
	if want := []string{
		"One box or two?=One box answered=true predicted=true 50.0%",
		"Tea or coffee?=Coffee answered=true predicted=true 33.3%",
	}; got.Name != "Ana" || !slices.Equal(answers, want) {
		t.Errorf("%s's answers = %v, want Ana's %v (only Ben's uniform guess counts)", got.Name, answers, want)
	}
	predictions := []string{}
	for _, q := range got.Predictions {
		for _, c := range q.Calls {
			shares := []string{}
			for _, o := range c.Options {
				shares = append(shares, fmt.Sprintf("%s %.0f", o.Label, o.Probability))
			}
			predictions = append(predictions, fmt.Sprintf("%s/%s=%s %v %.4f", q.Title, c.TargetName, c.Answer, shares, c.Score))
		}
	}
	if want := []string{
		"One box or two?/Ben=One box [One box 100 Two boxes 0] 0.0000",
		"One box or two?/Cem=One box [One box 50 Two boxes 50] 0.5000",
		"Tea or coffee?/Ben=Coffee [Tea 0 Coffee 100 Neither 0] 0.0000",
		"Tea or coffee?/Cem=Coffee [Tea 33 Coffee 33 Neither 33] 0.6667",
	}; !slices.Equal(predictions, want) {
		t.Errorf("predictions = %v, want %v", predictions, want)
	}

	cem := decode[httpapi.PersonResults](t, g.personResults(t, g.id(2)))
	if len(cem.Predictions) != 0 || len(cem.Answers) != 2 || !near(cem.Answers[0].GroupProbability, 50) {
		t.Errorf("Cem = %+v, want no predictions (never locked) and answers with the group's 50%%", cem)
	}
}

func TestTheResultsOfAnUnknownPersonAreNotFound(t *testing.T) {
	g := revealedGroup(t)
	if rec := g.personResults(t, 999999); rec.Code != http.StatusNotFound {
		t.Errorf("unknown person: %d, want 404", rec.Code)
	}
}

func TestAVisitorWithoutANamePicksWhoseResultsTheMeTabShows(t *testing.T) {
	g := scoredGroup(t)
	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	path := "/api/sessions/" + g.session.Code + "/results?as="
	asAna := path + strconv.FormatInt(g.id(0), 10)
	if rec := send(t, g.env.handler, http.MethodGet, asAna, ""); rec.Code != http.StatusConflict {
		t.Errorf("before the reveal: %d, want 409", rec.Code)
	}
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")

	own := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, path, "", g.phones[0])).Me
	visitor := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, asAna, ""))
	if visitor.Me.Name != "Ana" || !reflect.DeepEqual(visitor.Me, own) {
		t.Errorf("visitor as Ana = %+v, want what Ana's phone shows: %+v", visitor.Me, own)
	}
	if cem := decode[httpapi.Results](t, send(t, g.env.handler, http.MethodGet, asAna, "", g.phones[2])); cem.Me.Name != "Cem" {
		t.Errorf("Cem's phone asking as Ana sees %q, want its own name", cem.Me.Name)
	}
	if rec := send(t, g.env.handler, http.MethodGet, path+"999", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown person: %d, want 404", rec.Code)
	}
	if rec := send(t, g.env.handler, http.MethodGet, path+"abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("as=abc: %d, want 400", rec.Code)
	}
}
