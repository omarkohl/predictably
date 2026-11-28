package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/omarkohl/predictably/internal/httpapi"
)

func twoQuestionInput() httpapi.SessionInput {
	in := newSessionInput()
	in.Questions = append(in.Questions, httpapi.QuestionInput{
		Title:   "Tea or coffee?",
		Options: []httpapi.OptionInput{{Label: "Tea"}, {Label: "Coffee"}, {Label: "Neither"}},
	})
	return in
}

func openTwoQuestions(t *testing.T, env testEnv) httpapi.Session {
	t.Helper()
	c := adminCookie(t, env.handler)
	return changeState(t, env.handler, c, createSession(t, env.handler, c, twoQuestionInput()).Code, "open")
}

func saveAnswer(t *testing.T, h http.Handler, code string, questionID, optionID int64, device *http.Cookie) int {
	t.Helper()
	rec := sendJSON(t, h, http.MethodPost, "/api/sessions/"+code+"/answer",
		httpapi.Answer{QuestionID: questionID, OptionID: optionID}, device)
	return rec.Code
}

func lockAnswers(t *testing.T, h http.Handler, code string, answers []httpapi.Answer, device *http.Cookie) int {
	t.Helper()
	rec := sendJSON(t, h, http.MethodPost, "/api/sessions/"+code+"/lock-answers",
		httpapi.LockAnswersRequest{Answers: answers}, device)
	return rec.Code
}

func choose(q httpapi.Question, option int) httpapi.Answer {
	return httpapi.Answer{QuestionID: q.ID, OptionID: q.Options[option].ID}
}

func TestAParticipantSeesTheQuestionsAndKeepsADraftAnswerOnTheServer(t *testing.T) {
	env := newTestEnv(t)
	s := openTwoQuestions(t, env)
	ana := mustJoin(t, env.handler, s.Code, s.Persons[0].ID)
	q1, q2 := s.Questions[0], s.Questions[1]

	view := viewSession(t, env.handler, s.Code, ana)
	if len(view.Questions) != 2 || view.Questions[0].Description != "The *predictor* is never wrong." ||
		len(view.Questions[1].Options) != 3 || len(view.Answers) != 0 || view.AnswersLocked {
		t.Fatalf("view = %+v, want both questions and no answers", view)
	}

	for _, a := range []httpapi.Answer{choose(q2, 0), choose(q1, 1), choose(q2, 2)} {
		if status := saveAnswer(t, env.handler, s.Code, a.QuestionID, a.OptionID, ana); status != http.StatusOK {
			t.Fatalf("save %+v: %d, want 200", a, status)
		}
	}

	got := viewSession(t, env.handler, s.Code, ana)
	if want := []httpapi.Answer{choose(q1, 1), choose(q2, 2)}; len(got.Answers) != 2 || got.Answers[0] != want[0] || got.Answers[1] != want[1] {
		t.Errorf("answers = %+v, want %+v in question order", got.Answers, want)
	}
	if got.AnswersLocked {
		t.Error("a draft answer locked the answers")
	}
}

func TestAParticipantNeverSeesTheAnswersOfOthers(t *testing.T) {
	env := newTestEnv(t)
	s := openTwoQuestions(t, env)
	ana := mustJoin(t, env.handler, s.Code, s.Persons[0].ID)
	ben := mustJoin(t, env.handler, s.Code, s.Persons[1].ID)
	answers := []httpapi.Answer{choose(s.Questions[0], 0), choose(s.Questions[1], 1)}
	if status := lockAnswers(t, env.handler, s.Code, answers, ana); status != http.StatusOK {
		t.Fatalf("lock: %d", status)
	}

	for name, device := range map[string]*http.Cookie{"Ben": ben, "a phone without a name": nil} {
		cookies := []*http.Cookie{}
		if device != nil {
			cookies = append(cookies, device)
		}
		if got := viewSession(t, env.handler, s.Code, cookies...); len(got.Answers) != 0 || got.AnswersLocked {
			t.Errorf("%s sees answers %+v (locked %v), want none", name, got.Answers, got.AnswersLocked)
		}
	}
}

func TestLockingNeedsAnAnswerToEveryQuestionAndIsFinal(t *testing.T) {
	env := newTestEnv(t)
	s := openTwoQuestions(t, env)
	ana := mustJoin(t, env.handler, s.Code, s.Persons[0].ID)
	q1, q2 := s.Questions[0], s.Questions[1]

	if status := lockAnswers(t, env.handler, s.Code, []httpapi.Answer{choose(q1, 0)}, ana); status != http.StatusBadRequest {
		t.Errorf("lock with one question open: %d, want 400", status)
	}
	if status := lockAnswers(t, env.handler, s.Code, []httpapi.Answer{choose(q1, 0), {QuestionID: q2.ID, OptionID: q1.Options[1].ID}}, ana); status != http.StatusBadRequest {
		t.Errorf("lock with an option of another question: %d, want 400", status)
	}
	if got := viewSession(t, env.handler, s.Code, ana); got.AnswersLocked || len(got.Answers) != 0 {
		t.Fatalf("a refused lock changed the answers: %+v", got)
	}

	answers := []httpapi.Answer{choose(q1, 1), choose(q2, 0)}
	if status := lockAnswers(t, env.handler, s.Code, answers, ana); status != http.StatusOK {
		t.Fatalf("lock: %d, want 200", status)
	}
	got := viewSession(t, env.handler, s.Code, ana)
	if !got.AnswersLocked || len(got.Answers) != 2 || got.Answers[0] != answers[0] || got.Answers[1] != answers[1] {
		t.Errorf("after lock = %+v, want the locked answers", got)
	}

	if status := saveAnswer(t, env.handler, s.Code, q1.ID, q1.Options[0].ID, ana); status != http.StatusConflict {
		t.Errorf("change after lock: %d, want 409", status)
	}
	if status := lockAnswers(t, env.handler, s.Code, answers, ana); status != http.StatusOK {
		t.Errorf("the same lock again (a retry): %d, want 200", status)
	}
	if status := lockAnswers(t, env.handler, s.Code, []httpapi.Answer{choose(q1, 0), choose(q2, 0)}, ana); status != http.StatusConflict {
		t.Errorf("another lock with other answers: %d, want 409", status)
	}
	if got := viewSession(t, env.handler, s.Code, ana); got.Answers[0] != answers[0] {
		t.Errorf("answers after the refused changes = %+v, want %+v", got.Answers, answers)
	}
}

func TestAnsweringNeedsAChosenNameAndAnOpenSession(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	s := openTwoQuestions(t, env)
	ana := mustJoin(t, env.handler, s.Code, s.Persons[0].ID)
	q1 := s.Questions[0]
	stranger := &http.Cookie{Name: deviceCookieName, Value: "not-a-device-of-this-session"}

	if status := saveAnswer(t, env.handler, s.Code, q1.ID, q1.Options[0].ID, stranger); status != http.StatusForbidden {
		t.Errorf("save without a name: %d, want 403", status)
	}
	if status := saveAnswer(t, env.handler, s.Code, q1.ID, 999999, ana); status != http.StatusBadRequest {
		t.Errorf("save an unknown option: %d, want 400", status)
	}
	if status := saveAnswer(t, env.handler, "zzzzz", q1.ID, q1.Options[0].ID, ana); status != http.StatusNotFound {
		t.Errorf("save in an unknown session: %d, want 404", status)
	}
	if rec := send(t, env.handler, http.MethodPost, "/api/sessions/"+s.Code+"/answer", "nope", ana); rec.Code != http.StatusBadRequest {
		t.Errorf("save with a body that is not JSON: %d, want 400", rec.Code)
	}

	changeState(t, env.handler, c, s.Code, "ended")
	if status := saveAnswer(t, env.handler, s.Code, q1.ID, q1.Options[0].ID, ana); status != http.StatusConflict {
		t.Errorf("save in an ended session: %d, want 409", status)
	}
	answers := []httpapi.Answer{choose(q1, 0), choose(s.Questions[1], 0)}
	if status := lockAnswers(t, env.handler, s.Code, answers, ana); status != http.StatusConflict {
		t.Errorf("lock in an ended session: %d, want 409", status)
	}
	if got := viewSession(t, env.handler, s.Code, ana); len(got.Questions) != 2 || got.MeID == 0 {
		t.Errorf("ended view = %+v, want the questions for the own name", got)
	}
}

func TestADraftSessionShowsNoQuestions(t *testing.T) {
	env := newTestEnv(t)
	draft := createSession(t, env.handler, adminCookie(t, env.handler), newSessionInput())

	if got := viewSession(t, env.handler, draft.Code); len(got.Questions) != 0 {
		t.Errorf("draft questions = %+v, want none", got.Questions)
	}
}

func TestAnEditByTheAdminKeepsTheAnswers(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	s := openTwoQuestions(t, env)
	ana := mustJoin(t, env.handler, s.Code, s.Persons[0].ID)
	ben := mustJoin(t, env.handler, s.Code, s.Persons[1].ID)
	answers := []httpapi.Answer{choose(s.Questions[0], 1), choose(s.Questions[1], 2)}
	if status := lockAnswers(t, env.handler, s.Code, answers, ana); status != http.StatusOK {
		t.Fatalf("lock: %d", status)
	}
	if status := saveAnswer(t, env.handler, s.Code, answers[0].QuestionID, answers[0].OptionID, ben); status != http.StatusOK {
		t.Fatalf("save: %d", status)
	}

	edit := openInput(s)
	edit.Questions[1].Options[2].Label = "Water"
	edit.Persons = edit.Persons[:1]
	if rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+s.Code, edit, c); rec.Code != http.StatusOK {
		t.Fatalf("edit: %d %q", rec.Code, rec.Body.String())
	}

	if got := viewSession(t, env.handler, s.Code, ana); !got.AnswersLocked || len(got.Answers) != 2 || got.Answers[1] != answers[1] {
		t.Errorf("Ana after the edit = %+v, want her locked answers", got)
	}
}
