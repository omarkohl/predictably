package httpapi_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/omarkohl/predictably/internal/httpapi"
)

// exportGroup: Ana locks some values about Ben and none about Cem, Cem only
// drafts one about Ana, and =Dan picks an answer without locking it.
func exportGroup(t *testing.T) group {
	t.Helper()
	g := newGroup(t, "Ana", "Ben", "Cem", "=Dan")
	g.lockAnswersOf(t, 0, 1, 2)
	q1, q2 := g.session.Questions[0], g.session.Questions[1]
	if status := saveAnswer(t, g.env.handler, g.session.Code, q1.ID, q1.Options[1].ID, g.phones[3]); status != http.StatusOK {
		t.Fatalf("draft answer of Dan: %d", status)
	}
	if status := g.lockPredictions(t, 0, []httpapi.Prediction{
		{TargetID: g.id(1), QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "70"},
		{TargetID: g.id(1), QuestionID: q2.ID, OptionID: q2.Options[1].ID, Probability: "100"},
	}); status != http.StatusOK {
		t.Fatalf("lock predictions of Ana: %d", status)
	}
	if status := g.draft(t, 2, httpapi.PredictionDraft{
		TargetID: g.id(0), QuestionID: q1.ID, Values: []httpapi.OptionValue{value(q1, 1, "90")},
	}); status != http.StatusOK {
		t.Fatalf("draft of Cem: %d", status)
	}
	return g
}

func (g group) download(t *testing.T, format string, cookies ...*http.Cookie) (int, string, http.Header) {
	t.Helper()
	rec := send(t, g.env.handler, http.MethodGet, "/api/admin/sessions/"+g.session.Code+"/export."+format, "", cookies...)
	return rec.Code, rec.Body.String(), rec.Header()
}

type exported struct {
	Title, Code, State string
	Questions          []struct {
		Title   string
		Options []struct{ Label string }
	}
	Persons []struct {
		Name        string
		Answers     []struct{ Question, Option string }
		Predictions []struct {
			Target, Question, Answer string
			Options                  []struct {
				Option      string
				Probability float64
				Set         bool
			}
			Score *float64
		}
	}
	Results *struct {
		Reference float64
		Ranking   []struct {
			Name  string
			Rank  int
			Score float64
		}
		Predictability []struct{ Name string }
		Unranked       []string
	}
}

func TestOnlyTheAdminDownloadsASession(t *testing.T) {
	g := exportGroup(t)
	for _, format := range []string{"json", "csv"} {
		if status, body, _ := g.download(t, format, g.phones[0]); status != http.StatusUnauthorized || strings.Contains(body, "Ben") {
			t.Errorf("%s without admin cookie = %d %s, want 401 without data", format, status, body)
		}
	}
	rec := send(t, g.env.handler, http.MethodGet, "/api/admin/sessions/zzzzz/export.json", "", g.admin)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown session = %d, want 404", rec.Code)
	}
}

func TestTheJSONDownloadHasLockedDataAndScoresOnceRevealed(t *testing.T) {
	g := exportGroup(t)
	status, body, header := g.download(t, "json", g.admin)
	if status != http.StatusOK {
		t.Fatalf("json = %d %s", status, body)
	}
	if got, want := header.Get("Content-Disposition"), `attachment; filename="predictably-`+g.session.Code+`.json"`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
	for i := range g.phones {
		if code := g.view(t, i).MyCode; strings.Contains(body, code) {
			t.Errorf("json contains the personal code %s of person %d", code, i)
		}
	}
	var open exported
	if err := json.Unmarshal([]byte(body), &open); err != nil {
		t.Fatal(err)
	}
	if open.Title != "Newcomb night" || open.Code != g.session.Code || open.State != "open" || open.Results != nil {
		t.Errorf("head = %q %q %q results %v, want the open session without results", open.Title, open.Code, open.State, open.Results)
	}
	if len(open.Questions) != 2 || open.Questions[1].Title != "Tea or coffee?" || len(open.Questions[1].Options) != 3 {
		t.Errorf("questions = %+v", open.Questions)
	}
	ana, cem, dan := open.Persons[0], open.Persons[2], open.Persons[3]
	if len(ana.Answers) != 2 || ana.Answers[1].Question != "Tea or coffee?" || ana.Answers[1].Option != "Coffee" {
		t.Errorf("answers of Ana = %+v", ana.Answers)
	}
	if len(dan.Answers) != 0 || dan.Name != "=Dan" {
		t.Errorf("%s has unlocked answers %+v, want none", dan.Name, dan.Answers)
	}
	if len(cem.Predictions) != 0 {
		t.Errorf("draft predictions of Cem = %+v, want none", cem.Predictions)
	}
	if len(ana.Predictions) != 4 {
		t.Fatalf("predictions of Ana = %+v, want 2 targets × 2 questions", ana.Predictions)
	}
	aboutBen, aboutCem := ana.Predictions[0], ana.Predictions[2]
	if got := fmt.Sprintf("%s %s %v %v", aboutBen.Target, aboutBen.Answer, aboutBen.Options, aboutBen.Score == nil); got != "Ben One box [{One box 70 true} {Two boxes 30 false}] true" {
		t.Errorf("Ana about Ben = %s, want the unset option with the rest and no score before the reveal", got)
	}
	if got := fmt.Sprintf("%s %v", aboutCem.Target, aboutCem.Options); got != "Cem [{One box 50 false} {Two boxes 50 false}]" {
		t.Errorf("Ana about Cem = %s, want a uniform guess", got)
	}

	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	changeState(t, g.env.handler, g.admin, g.session.Code, "revealed")
	_, body, _ = g.download(t, "json", g.admin)
	var revealed exported
	if err := json.Unmarshal([]byte(body), &revealed); err != nil {
		t.Fatal(err)
	}
	if score := revealed.Persons[0].Predictions[0].Score; score == nil || math.Abs(*score-0.18) > 1e-9 {
		t.Errorf("score of Ana about Ben = %v, want 0.18", score)
	}
	r := revealed.Results
	if r == nil || len(r.Ranking) != 1 || r.Ranking[0].Name != "Ana" || r.Ranking[0].Rank != 1 || r.Reference == 0 ||
		len(r.Predictability) == 0 || !slices.Contains(r.Unranked, "Cem") {
		t.Errorf("results = %+v, want Ana ranked alone and Cem unranked", r)
	}
}

func TestTheCSVDownloadHasEveryScoredProbability(t *testing.T) {
	g := exportGroup(t)
	status, body, header := g.download(t, "csv", g.admin)
	if status != http.StatusOK {
		t.Fatalf("csv = %d %s", status, body)
	}
	if got, want := header.Get("Content-Disposition"), `attachment; filename="predictably-`+g.session.Code+`.csv"`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
	if !strings.HasPrefix(header.Get("Content-Type"), "text/csv") {
		t.Errorf("Content-Type = %q, want text/csv", header.Get("Content-Type"))
	}
	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"predictor", "target", "question", "option", "probability", "set by predictor", "real answer"},
		{"Ana", "Ben", "One box or two?", "One box", "70", "yes", "yes"},
		{"Ana", "Ben", "One box or two?", "Two boxes", "30", "no", "no"},
		{"Ana", "Ben", "Tea or coffee?", "Tea", "0", "no", "no"},
		{"Ana", "Ben", "Tea or coffee?", "Coffee", "100", "yes", "yes"},
		{"Ana", "Ben", "Tea or coffee?", "Neither", "0", "no", "no"},
		{"Ana", "Cem", "One box or two?", "One box", "50", "no", "yes"},
		{"Ana", "Cem", "One box or two?", "Two boxes", "50", "no", "no"},
		{"Ana", "Cem", "Tea or coffee?", "Tea", "33.3333", "no", "no"},
		{"Ana", "Cem", "Tea or coffee?", "Coffee", "33.3333", "no", "yes"},
		{"Ana", "Cem", "Tea or coffee?", "Neither", "33.3333", "no", "no"},
	}
	if !slices.EqualFunc(rows, want, slices.Equal) {
		t.Errorf("rows = %q, want %q", rows, want)
	}
}

func TestCSVCellsCannotStartAFormula(t *testing.T) {
	g := newGroup(t, "Ana", "=Dan")
	g.lockAnswersOf(t, 0, 1)
	q1 := g.session.Questions[0]
	if status := g.lockPredictions(t, 0, []httpapi.Prediction{
		{TargetID: g.id(1), QuestionID: q1.ID, OptionID: q1.Options[0].ID, Probability: "100"},
	}); status != http.StatusOK {
		t.Fatalf("lock predictions of Ana: %d", status)
	}
	_, body, _ := g.download(t, "csv", g.admin)
	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 6 || rows[1][1] != "'=Dan" {
		t.Errorf("rows = %q, want the target written as '=Dan", rows)
	}
}
