package httpapi

import (
	"math/big"
	"net/http"

	"github.com/omarkohl/predictably/internal/app"
	"github.com/omarkohl/predictably/internal/domain"
)

func (s *server) results(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Results(r.Context(), r.PathValue("code"), deviceToken(r))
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

func results(v app.ResultsView) Results {
	names := map[int64]string{}
	for _, p := range v.Session.Persons {
		names[p.ID] = p.Name
	}
	resp := Results{
		Title:     v.Session.Title,
		Reference: float(v.Results.Reference),
		Ranking:   make([]RankedPerson, len(v.Results.Ranking)),
		Me:        MyResults{BiggestMisses: []ScoredCall{}, BestCalls: []ScoredCall{}},
	}
	for i, st := range v.Results.Ranking {
		resp.Ranking[i] = RankedPerson{PersonID: st.PersonID, Name: names[st.PersonID], Score: float(st.Score), Rank: st.Rank}
		if st.PersonID == v.MeID {
			resp.Me.Scored, resp.Me.Score, resp.Me.Rank = true, float(st.Score), st.Rank
		}
	}
	if v.MeID == 0 {
		return resp
	}
	resp.Me.PersonID, resp.Me.Name = v.MeID, names[v.MeID]
	resp.Me.BiggestMisses = scoredCalls(v.Session, names, v.Misses)
	resp.Me.BestCalls = scoredCalls(v.Session, names, v.Best)
	return resp
}

func scoredCalls(s domain.Session, names map[int64]string, calls []domain.Call) []ScoredCall {
	out := make([]ScoredCall, len(calls))
	for i, c := range calls {
		out[i] = ScoredCall{
			TargetName:  names[c.Target],
			Probability: float(new(big.Rat).Mul(c.Probability, big.NewRat(100, 1))),
			Score:       float(c.Brier),
		}
		for _, q := range s.Questions {
			if q.ID != c.Question {
				continue
			}
			out[i].QuestionTitle = q.Title
			for _, o := range q.Options {
				if o.ID == c.Answer {
					out[i].Answer = o.Label
				}
			}
		}
	}
	return out
}

func float(r *big.Rat) float64 {
	f, _ := r.Float64()
	return f
}
