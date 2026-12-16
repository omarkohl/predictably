package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/omarkohl/predictably/internal/app"
)

const deviceCookie = "predictably_device"

func (s *server) participantSession(w http.ResponseWriter, r *http.Request) {
	view, err := s.app.ParticipantSession(r.Context(), r.PathValue("code"), deviceToken(r))
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, participantSession(view))
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
	var in JoinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be JSON with a personId"})
		return
	}
	view, token, err := s.app.Join(r.Context(), r.PathValue("code"), deviceToken(r), in.PersonID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is set whenever the browser uses HTTPS
		Name:     deviceCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(app.DeviceLifetime / time.Second),
		HttpOnly: true,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
	})
	s.writeJSON(w, http.StatusOK, participantSession(view))
}

func (s *server) saveAnswer(w http.ResponseWriter, r *http.Request) {
	var in Answer
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be JSON with a questionId and an optionId"})
		return
	}
	view, err := s.app.SaveAnswer(r.Context(), r.PathValue("code"), deviceToken(r), in.QuestionID, in.OptionID)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, participantSession(view))
}

func (s *server) lockAnswers(w http.ResponseWriter, r *http.Request) {
	var in LockAnswersRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&in); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be JSON with the answers"})
		return
	}
	answers := make(map[int64]int64, len(in.Answers))
	for _, a := range in.Answers {
		answers[a.QuestionID] = a.OptionID
	}
	view, err := s.app.LockAnswers(r.Context(), r.PathValue("code"), deviceToken(r), answers)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, participantSession(view))
}

func (s *server) releaseName(w http.ResponseWriter, r *http.Request) {
	if err := s.app.AdminSessionStatus(adminToken(r)); err != nil {
		s.writeError(w, err)
		return
	}
	var in ReleaseRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		s.writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "the body must be JSON with a personId"})
		return
	}
	session, err := s.app.ReleaseName(r.Context(), adminToken(r), r.PathValue("code"), in.PersonID)
	s.writeSession(w, http.StatusOK, session, err)
}

func deviceToken(r *http.Request) string {
	c, err := r.Cookie(deviceCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func participantSession(v app.ParticipantView) ParticipantSession {
	resp := ParticipantSession{
		Code:    v.Code,
		Title:   v.Title,
		State:   string(v.State),
		Persons: make([]ParticipantPerson, len(v.Persons)),
		MeID:    v.MeID,
	}
	for i, p := range v.Persons {
		resp.Persons[i] = ParticipantPerson(p)
	}
	resp.Questions = make([]Question, len(v.Questions))
	resp.Answers = []Answer{}
	for i, q := range v.Questions {
		resp.Questions[i] = question(q)
		if optionID, ok := v.MyAnswers[q.ID]; ok {
			resp.Answers = append(resp.Answers, Answer{QuestionID: q.ID, OptionID: optionID})
		}
	}
	resp.AnswersLocked = v.AnswersLocked
	return resp
}
