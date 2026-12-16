package httpapi

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
)

func (s *server) overview(w http.ResponseWriter, r *http.Request) {
	o, err := s.app.Overview(r.Context(), adminToken(r), r.PathValue("code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := AdminOverview{State: string(o.State), Persons: make([]PersonProgress, len(o.Persons))}
	for i, p := range o.Persons {
		resp.Persons[i] = PersonProgress(p)
	}
	s.writeJSON(w, http.StatusOK, resp)
}

func (s *server) personValues(w http.ResponseWriter, r *http.Request) {
	// No person has ID 0, so a malformed ID is not found, after the admin check.
	personID, _ := strconv.ParseInt(r.PathValue("person"), 10, 64)
	v, err := s.app.PersonValues(r.Context(), adminToken(r), r.PathValue("code"), personID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := PersonValues{
		Answers:           make([]Answer, 0, len(v.Answers)),
		AnswersLocked:     v.AnswersLocked,
		Predictions:       predictions(v.Predictions),
		PredictionsLocked: v.PredictionsLocked,
	}
	for q, o := range v.Answers {
		resp.Answers = append(resp.Answers, Answer{QuestionID: q, OptionID: o})
	}
	slices.SortFunc(resp.Answers, func(a, b Answer) int { return cmp.Compare(a.QuestionID, b.QuestionID) })
	s.writeJSON(w, http.StatusOK, resp)
}
