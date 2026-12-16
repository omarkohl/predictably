package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

const maxSessionBody = 1 << 20

func (s *server) listSessions(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.ListSessions(r.Context(), adminToken(r))
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := SessionList{Sessions: make([]SessionSummary, len(list))}
	for i, sum := range list {
		resp.Sessions[i] = SessionSummary{
			Code:          sum.Code,
			Title:         sum.Title,
			State:         string(sum.State),
			CreatedAt:     formatTime(sum.CreatedAt),
			QuestionCount: sum.Questions,
			PersonCount:   sum.Persons,
		}
	}
	s.writeJSON(w, http.StatusOK, resp)
}

func (s *server) getSession(w http.ResponseWriter, r *http.Request) {
	session, err := s.app.Session(r.Context(), adminToken(r), r.PathValue("code"))
	s.writeSession(w, http.StatusOK, session, err)
}

func (s *server) createSession(w http.ResponseWriter, r *http.Request) {
	input, ok := s.readSessionInput(w, r)
	if !ok {
		return
	}
	session, err := s.app.CreateSession(r.Context(), adminToken(r), input)
	s.writeSession(w, http.StatusCreated, session, err)
}

func (s *server) updateSession(w http.ResponseWriter, r *http.Request) {
	input, ok := s.readSessionInput(w, r)
	if !ok {
		return
	}
	session, err := s.app.UpdateSession(r.Context(), adminToken(r), r.PathValue("code"), input)
	s.writeSession(w, http.StatusOK, session, err)
}

func (s *server) deleteSession(w http.ResponseWriter, r *http.Request) {
	if err := s.app.DeleteSession(r.Context(), adminToken(r), r.PathValue("code")); err != nil {
		s.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) duplicateSession(w http.ResponseWriter, r *http.Request) {
	session, err := s.app.DuplicateSession(r.Context(), adminToken(r), r.PathValue("code"))
	s.writeSession(w, http.StatusCreated, session, err)
}

func (s *server) changeState(w http.ResponseWriter, r *http.Request) {
	if err := s.app.AdminSessionStatus(adminToken(r)); err != nil {
		s.writeError(w, err)
		return
	}
	var in StateChange
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSessionBody)).Decode(&in); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be a JSON state change"})
		return
	}
	session, err := s.app.ChangeState(r.Context(), adminToken(r), r.PathValue("code"),
		domain.State(in.From), domain.State(in.State))
	s.writeSession(w, http.StatusOK, session, err)
}

// The admin check comes first, so a caller without the cookie learns nothing
// about the body format.
func (s *server) readSessionInput(w http.ResponseWriter, r *http.Request) (domain.Session, bool) {
	if err := s.app.AdminSessionStatus(adminToken(r)); err != nil {
		s.writeError(w, err)
		return domain.Session{}, false
	}
	var in SessionInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSessionBody)).Decode(&in); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be a JSON session"})
		return domain.Session{}, false
	}
	session := domain.Session{Title: in.Title}
	for _, q := range in.Questions {
		dq := domain.Question{ID: q.ID, Title: q.Title, Description: q.Description}
		for _, o := range q.Options {
			dq.Options = append(dq.Options, domain.Option{ID: o.ID, Label: o.Label})
		}
		session.Questions = append(session.Questions, dq)
	}
	for _, p := range in.Persons {
		session.Persons = append(session.Persons, domain.Person{ID: p.ID, Name: p.Name})
	}
	return session, true
}

func (s *server) writeSession(w http.ResponseWriter, status int, session domain.Session, err error) {
	if err != nil {
		s.writeError(w, err)
		return
	}
	resp := Session{
		Code:       session.Code,
		Title:      session.Title,
		State:      string(session.State),
		CreatedAt:  formatTime(session.CreatedAt),
		NextStates: []string{},
		Questions:  make([]Question, len(session.Questions)),
		Persons:    make([]Person, len(session.Persons)),
	}
	for _, next := range domain.NextStates(session.State) {
		resp.NextStates = append(resp.NextStates, string(next))
	}
	for i, q := range session.Questions {
		resp.Questions[i] = question(q)
	}
	for i, p := range session.Persons {
		resp.Persons[i] = Person{ID: p.ID, Name: p.Name, Claimed: p.Device != ""}
	}
	s.writeJSON(w, status, resp)
}

func question(q domain.Question) Question {
	options := make([]Option, len(q.Options))
	for j, o := range q.Options {
		options[j] = Option{ID: o.ID, Label: o.Label}
	}
	return Question{ID: q.ID, Title: q.Title, Description: q.Description, Options: options}
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
