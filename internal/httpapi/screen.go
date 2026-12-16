package httpapi

import "net/http"

func (s *server) screen(w http.ResponseWriter, r *http.Request) {
	v, err := s.app.Screen(r.Context(), r.PathValue("code"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := Screen{Code: v.Code, Title: v.Title, State: string(v.State), Persons: make([]ScreenPerson, len(v.Persons))}
	for i, p := range v.Persons {
		resp.Persons[i] = ScreenPerson{Name: p.Name, Answered: p.Answered, Predicted: p.Predicted}
	}
	s.writeJSON(w, http.StatusOK, resp)
}
