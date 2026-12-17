package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"math/big"
	"net/http"
	"strings"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/domain"
)

type exportSession struct {
	Title     string           `json:"title"`
	Code      string           `json:"code"`
	State     string           `json:"state"`
	Questions []exportQuestion `json:"questions"`
	Persons   []exportPerson   `json:"persons"`
	Results   *exportResults   `json:"results"`
}

type exportQuestion struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Options     []exportOption `json:"options"`
}

type exportOption struct {
	Label string `json:"label"`
}

type exportPerson struct {
	Name        string             `json:"name"`
	Answers     []exportAnswer     `json:"answers"`
	Predictions []exportPrediction `json:"predictions"`
}

type exportAnswer struct {
	Question string `json:"question"`
	Option   string `json:"option"`
}

type exportPrediction struct {
	Target   string        `json:"target"`
	Question string        `json:"question"`
	Answer   string        `json:"answer"`
	Options  []exportShare `json:"options"`
	Score    *float64      `json:"score,omitempty"`
}

type exportShare struct {
	Option      string  `json:"option"`
	Probability float64 `json:"probability"`
	Set         bool    `json:"set"`
}

type exportResults struct {
	Reference      float64          `json:"reference"`
	Ranking        []exportStanding `json:"ranking"`
	Predictability []exportStanding `json:"predictability"`
	Unranked       []string         `json:"unranked"`
}

type exportStanding struct {
	Name  string  `json:"name"`
	Rank  int     `json:"rank"`
	Score float64 `json:"score"`
}

func (s *server) exportJSON(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Export(r.Context(), adminToken(r), r.PathValue("code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	attach(w, v.Session.Code, "json", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(exportOf(v)); err != nil {
		s.logger.Error("write export", "error", err)
	}
}

func (s *server) exportCSV(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Export(r.Context(), adminToken(r), r.PathValue("code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	attach(w, v.Session.Code, "csv", "text/csv; charset=utf-8")
	names := personNames(v.Session)
	out := csv.NewWriter(w)
	_ = out.Write([]string{"predictor", "target", "question", "option", "probability", "set by predictor", "real answer"})
	for _, c := range v.Results.Calls {
		q := questionOf(v.Session, c.Question)
		for i, o := range q.Options {
			_ = out.Write([]string{
				cell(names[c.Predictor]), cell(names[c.Target]), cell(q.Title), cell(o.Label),
				percentText(c.Probabilities[i]), yesNo(c.Set[i]), yesNo(o.ID == c.Answer),
			})
		}
	}
	out.Flush()
	if err := out.Error(); err != nil {
		s.logger.Error("write export", "error", err)
	}
}

func attach(w http.ResponseWriter, code, extension, contentType string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="predictably-`+code+`.`+extension+`"`)
}

// Spreadsheets run a cell that starts with one of these as a formula.
func cell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func percentText(r *big.Rat) string {
	text := new(big.Rat).Mul(r, big.NewRat(100, 1)).FloatString(4)
	return strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
}

func personNames(s domain.Session) map[int64]string {
	names := map[int64]string{}
	for _, p := range s.Persons {
		names[p.ID] = p.Name
	}
	return names
}

func questionOf(s domain.Session, id int64) domain.Question {
	for _, q := range s.Questions {
		if q.ID == id {
			return q
		}
	}
	return domain.Question{}
}

func exportOf(v app.ExportView) exportSession {
	names := personNames(v.Session)
	out := exportSession{
		Title: v.Session.Title, Code: v.Session.Code, State: string(v.Session.State),
		Questions: []exportQuestion{}, Persons: []exportPerson{},
	}
	for _, q := range v.Session.Questions {
		eq := exportQuestion{Title: q.Title, Description: q.Description, Options: []exportOption{}}
		for _, o := range q.Options {
			eq.Options = append(eq.Options, exportOption{Label: o.Label})
		}
		out.Questions = append(out.Questions, eq)
	}
	byPredictor := map[int64][]exportPrediction{}
	for _, c := range v.Results.Calls {
		q := questionOf(v.Session, c.Question)
		p := exportPrediction{Target: names[c.Target], Question: q.Title, Answer: label(q, c.Answer), Options: []exportShare{}}
		for i, o := range q.Options {
			p.Options = append(p.Options, exportShare{Option: o.Label, Probability: percentOf(c.Probabilities[i]), Set: c.Set[i]})
		}
		if v.Revealed() {
			score := float(c.Brier)
			p.Score = &score
		}
		byPredictor[c.Predictor] = append(byPredictor[c.Predictor], p)
	}
	for _, p := range v.Session.Persons {
		ep := exportPerson{Name: p.Name, Answers: []exportAnswer{}, Predictions: []exportPrediction{}}
		for _, q := range v.Session.Questions {
			if id, ok := v.Answers[p.ID][q.ID]; ok {
				ep.Answers = append(ep.Answers, exportAnswer{Question: q.Title, Option: label(q, id)})
			}
		}
		if mine, ok := byPredictor[p.ID]; ok {
			ep.Predictions = mine
		}
		out.Persons = append(out.Persons, ep)
	}
	if v.Revealed() {
		out.Results = &exportResults{
			Reference: float(v.Results.Reference),
			Ranking:   standings(v.Results.Ranking, names), Predictability: standings(v.Results.Predictability, names),
			Unranked: []string{},
		}
		for _, id := range v.Results.Unranked {
			out.Results.Unranked = append(out.Results.Unranked, names[id])
		}
	}
	return out
}

func standings(in []domain.Standing, names map[int64]string) []exportStanding {
	out := make([]exportStanding, len(in))
	for i, st := range in {
		out[i] = exportStanding{Name: names[st.PersonID], Rank: st.Rank, Score: float(st.Score)}
	}
	return out
}
