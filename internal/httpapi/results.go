package httpapi

import (
	"math/big"
	"net/http"
	"strconv"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/domain"
)

func (s *server) results(w http.ResponseWriter, r *http.Request) {
	var as int64
	if q := r.URL.Query().Get("as"); q != "" {
		var err error
		if as, err = strconv.ParseInt(q, 10, 64); err != nil {
			s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "as must be a person id"})
			return
		}
	}
	v, err := s.app.Results(r.Context(), r.PathValue("code"), deviceToken(r), as)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, results(v))
}

func (s *server) adminResults(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.AdminResults(r.Context(), adminToken(r), r.PathValue("code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, results(v))
}

func (s *server) personResults(w http.ResponseWriter, r *http.Request) {
	personID, _ := strconv.ParseInt(r.PathValue("person"), 10, 64)
	v, err := s.app.PersonResults(r.Context(), r.PathValue("code"), personID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, personResults(v))
}

func (s *server) adminPersonResults(w http.ResponseWriter, r *http.Request) {
	personID, _ := strconv.ParseInt(r.PathValue("person"), 10, 64)
	v, err := s.app.AdminPersonResults(r.Context(), adminToken(r), r.PathValue("code"), personID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, personResults(v))
}

func personResults(v app.PersonResultsView) PersonResults {
	names := map[int64]string{}
	for _, p := range v.Session.Persons {
		names[p.ID] = p.Name
	}
	resp := PersonResults{
		PersonID: v.Person.ID, Name: v.Person.Name,
		Answers: []PersonAnswer{}, Predictions: []QuestionPredictions{},
	}
	for _, q := range v.Session.Questions {
		a := PersonAnswer{QuestionID: q.ID, QuestionTitle: q.Title}
		if id, ok := v.Answers[q.ID]; ok {
			a.Answered, a.Answer = true, label(q, id)
		}
		if mean, ok := v.MeanOnAnswers[q.ID]; ok {
			a.Predicted, a.GroupProbability = true, percentOf(mean)
		}
		resp.Answers = append(resp.Answers, a)

		qp := QuestionPredictions{QuestionID: q.ID, Title: q.Title, Calls: []PredictionCall{}}
		for _, c := range v.Calls {
			if c.Question != q.ID {
				continue
			}
			pc := PredictionCall{
				TargetID: c.Target, TargetName: names[c.Target], AnswerID: c.Answer, Answer: label(q, c.Answer),
				Options: make([]OptionShare, len(q.Options)), Score: float(c.Brier),
			}
			for i, o := range q.Options {
				pc.Options[i] = OptionShare{OptionID: o.ID, Label: o.Label, Probability: percentOf(c.Probabilities[i])}
			}
			qp.Calls = append(qp.Calls, pc)
		}
		if len(qp.Calls) > 0 {
			resp.Predictions = append(resp.Predictions, qp)
		}
	}
	return resp
}

func label(q domain.Question, optionID int64) string {
	for _, o := range q.Options {
		if o.ID == optionID {
			return o.Label
		}
	}
	return ""
}

func percentOf(r *big.Rat) float64 {
	return float(new(big.Rat).Mul(r, big.NewRat(100, 1)))
}

func results(v app.ResultsView) Results {
	names := map[int64]string{}
	for _, p := range v.Session.Persons {
		names[p.ID] = p.Name
	}
	resp := Results{
		Title:     v.Session.Title,
		Reference: float(v.Results.Reference),
		Ranking:   make([]RankedPerson, len(v.Results.Ranking)),
		Questions: []QuestionResult{}, Unranked: []NamedPerson{}, Predictability: []RankedPerson{}, People: []PersonRow{},
		Me: MyResults{BiggestMisses: []ScoredCall{}, BestCalls: []ScoredCall{}},
	}
	for i, st := range v.Results.Ranking {
		resp.Ranking[i] = RankedPerson{PersonID: st.PersonID, Name: names[st.PersonID], Score: float(st.Score), Rank: st.Rank}
		if st.PersonID == v.MeID {
			resp.Me.Scored, resp.Me.Score, resp.Me.Rank = true, float(st.Score), st.Rank
		}
	}
	for _, st := range v.Results.Predictability {
		resp.Predictability = append(resp.Predictability,
			RankedPerson{PersonID: st.PersonID, Name: names[st.PersonID], Score: float(st.Score), Rank: st.Rank})
	}
	for _, st := range v.Results.Ranking {
		resp.People = append(resp.People, PersonRow{
			PersonID: st.PersonID, Name: names[st.PersonID], Scored: true, Rank: st.Rank, Score: float(st.Score),
			Answers: answerLabels(v.Session, v.Answers[st.PersonID]),
		})
	}
	for _, id := range v.Results.Unranked {
		resp.Unranked = append(resp.Unranked, NamedPerson{PersonID: id, Name: names[id]})
		resp.People = append(resp.People, PersonRow{PersonID: id, Name: names[id], Answers: answerLabels(v.Session, v.Answers[id])})
	}
	for _, q := range v.Session.Questions {
		qr := QuestionResult{QuestionID: q.ID, Title: q.Title, Options: make([]OptionCount, len(q.Options))}
		for i, o := range q.Options {
			qr.Options[i] = OptionCount{OptionID: o.ID, Label: o.Label, Count: v.Counts[q.ID][o.ID]}
		}
		resp.Questions = append(resp.Questions, qr)
	}
	if v.MeID == 0 {
		return resp
	}
	resp.Me.PersonID, resp.Me.Name = v.MeID, names[v.MeID]
	resp.Me.BiggestMisses = scoredCalls(v.Session, names, v.Misses)
	resp.Me.BestCalls = scoredCalls(v.Session, names, v.Best)
	return resp
}

func answerLabels(s domain.Session, answers map[int64]int64) []string {
	out := make([]string, len(s.Questions))
	for i, q := range s.Questions {
		if id, ok := answers[q.ID]; ok {
			out[i] = label(q, id)
		}
	}
	return out
}

func scoredCalls(s domain.Session, names map[int64]string, calls []domain.Call) []ScoredCall {
	out := make([]ScoredCall, len(calls))
	for i, c := range calls {
		out[i] = ScoredCall{
			TargetName:  names[c.Target],
			Probability: percentOf(c.Probability),
			Score:       float(c.Brier),
		}
		for _, q := range s.Questions {
			if q.ID != c.Question {
				continue
			}
			out[i].QuestionTitle, out[i].Answer = q.Title, label(q, c.Answer)
		}
	}
	return out
}

func float(r *big.Rat) float64 {
	f, _ := r.Float64()
	return f
}
