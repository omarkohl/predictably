package httpapi_test

import (
	"net/http"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
	"github.com/omarkohl/predictably/internal/httpapi"
)

var fourDigits = regexp.MustCompile(`^[0-9]{4}$`)

func joinWithPIN(t *testing.T, h http.Handler, code string, personID int64, pin string, cookies ...*http.Cookie) (*http.Cookie, int) {
	t.Helper()
	rec := sendJSON(t, h, http.MethodPost, "/api/sessions/"+code+"/join",
		httpapi.JoinRequest{PersonID: personID, PIN: pin}, cookies...)
	for _, c := range rec.Result().Cookies() {
		if c.Name == deviceCookieName {
			return c, rec.Code
		}
	}
	return nil, rec.Code
}

func TestTheFirstChoiceOfANameGivesAFourDigitPINOnlyItsOwnerAndTheAdminSee(t *testing.T) {
	g := newGroup(t, "Ana", "Ben")

	ana := g.view(t, 0).MyPIN
	if !fourDigits.MatchString(ana) {
		t.Fatalf("Ana's PIN = %q, want 4 digits", ana)
	}
	if got := g.view(t, 1).MyPIN; got == ana || !fourDigits.MatchString(got) {
		t.Errorf("Ben's PIN = %q, want his own 4 digits", got)
	}
	if got := viewSession(t, g.env.handler, g.session.Code).MyPIN; got != "" {
		t.Errorf("a phone without a name sees PIN %q, want none", got)
	}
	overview := g.overview(t)
	if overview.Persons[0].PIN != ana || overview.Persons[1].PIN != g.view(t, 1).MyPIN {
		t.Errorf("overview PINs = %q, %q; want Ana's and Ben's", overview.Persons[0].PIN, overview.Persons[1].PIN)
	}
}

func TestThePINMovesTheNameToAnotherPhone(t *testing.T) {
	g := newGroup(t, "Ana", "Ben")
	g.lockAnswersOf(t, 0)
	pin := g.view(t, 0).MyPIN
	wrong := "0000"
	if pin == wrong {
		wrong = "1111"
	}

	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), ""); status != http.StatusUnauthorized {
		t.Errorf("new phone without the PIN: %d, want 401", status)
	}
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), wrong); status != http.StatusForbidden {
		t.Errorf("new phone with a wrong PIN: %d, want 403", status)
	}
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), pin, g.phones[1]); status != http.StatusConflict {
		t.Errorf("Ben's phone with Ana's PIN: %d, want 409", status)
	}
	phone, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), pin)
	if status != http.StatusOK || phone == nil {
		t.Fatalf("new phone with the PIN: %d, want 200 with a device cookie", status)
	}

	if got := viewSession(t, g.env.handler, g.session.Code, phone); got.MeID != g.id(0) || !got.AnswersLocked || got.MyPIN != pin {
		t.Errorf("new phone = %+v, want Ana with her locked answers and the same PIN", got)
	}
	if got := g.view(t, 0); got.MeID != 0 {
		t.Errorf("old phone is still %d, want no name", got.MeID)
	}
}

func TestFiveWrongPINsBlockTheNameForTenMinutes(t *testing.T) {
	g := newGroup(t, "Ana", "Ben")
	pin := g.view(t, 0).MyPIN
	wrong := "0000"
	if pin == wrong {
		wrong = "1111"
	}
	for i := range 5 {
		if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), wrong); status != http.StatusForbidden {
			t.Fatalf("wrong PIN %d: %d, want 403", i+1, status)
		}
	}

	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), pin); status != http.StatusTooManyRequests {
		t.Errorf("the right PIN after 5 wrong ones: %d, want 429", status)
	}
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(1), g.view(t, 1).MyPIN); status != http.StatusOK {
		t.Errorf("Ben's PIN meanwhile: %d, want 200 (only Ana is blocked)", status)
	}
	g.env.clock.Advance(10 * time.Minute)
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), pin); status != http.StatusOK {
		t.Errorf("the right PIN 10 minutes later: %d, want 200", status)
	}
}

func TestReleaseClearsThePINSoTheNextClaimIsFree(t *testing.T) {
	g := newGroup(t, "Ana")
	rec := sendJSON(t, g.env.handler, http.MethodPost, "/api/admin/sessions/"+g.session.Code+"/release",
		httpapi.ReleaseRequest{PersonID: g.id(0)}, g.admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("release: %d", rec.Code)
	}
	if got := g.overview(t).Persons[0].PIN; got != "" {
		t.Errorf("PIN after release = %q, want none", got)
	}

	phone, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), "")
	if status != http.StatusOK {
		t.Fatalf("claim after release: %d, want 200", status)
	}
	if got := viewSession(t, g.env.handler, g.session.Code, phone).MyPIN; !fourDigits.MatchString(got) {
		t.Errorf("new PIN = %q, want 4 digits", got)
	}
}

func TestANameClaimedBeforePINsExistedGetsOneAtTheNextLoad(t *testing.T) {
	g := newGroup(t, "Ana")
	if _, err := g.env.store.UpdateSession(t.Context(), g.session.Code, func(s domain.Session) (domain.Session, error) {
		s.Persons[0].PIN = ""
		return s, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), ""); status != http.StatusConflict {
		t.Errorf("another phone takes Ana without a PIN yet: %d, want 409", status)
	}

	if got := g.view(t, 0).MyPIN; !fourDigits.MatchString(got) {
		t.Errorf("PIN at the next load = %q, want 4 digits", got)
	}
	if got := g.overview(t).Persons[0].PIN; got != g.view(t, 0).MyPIN {
		t.Errorf("overview PIN = %q, want the new one", got)
	}
}

func TestParallelWrongPINsStillStopAfterFive(t *testing.T) {
	g := newGroup(t, "Ana")
	wrong := "0000"
	if g.view(t, 0).MyPIN == wrong {
		wrong = "1111"
	}
	statuses := make(chan int, 20)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			_, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), wrong)
			statuses <- status
		})
	}
	wg.Wait()
	close(statuses)

	refused := 0
	for status := range statuses {
		if status == http.StatusForbidden {
			refused++
		}
	}
	if refused > 5 {
		t.Errorf("%d wrong PINs reached the check, want at most 5", refused)
	}
}

func TestLeaveFreesThePhoneForTheNextPerson(t *testing.T) {
	g := newGroup(t, "Ana", "Ben")
	g.lockAnswersOf(t, 0)
	ana, ben := g.view(t, 0).MyPIN, g.view(t, 1).MyPIN
	leave := func(cookies ...*http.Cookie) int {
		return sendJSON(t, g.env.handler, http.MethodPost, "/api/sessions/"+g.session.Code+"/leave", struct{}{}, cookies...).Code
	}

	if status := leave(); status != http.StatusForbidden {
		t.Errorf("leave without a name: %d, want 403", status)
	}
	if status := leave(g.phones[0]); status != http.StatusOK {
		t.Fatalf("leave: %d, want 200", status)
	}

	if got := g.view(t, 0); got.MeID != 0 || got.MyPIN != "" || !got.Persons[0].Taken {
		t.Errorf("phone after leave = %+v, want no name, no PIN and Ana still taken", got)
	}
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), ""); status != http.StatusUnauthorized {
		t.Errorf("Ana without her PIN after leave: %d, want 401", status)
	}
	if !g.overview(t).Persons[0].Claimed || !getSession(t, g.env.handler, g.admin, g.session.Code).Persons[0].Claimed {
		t.Error("the admin sees Ana as not chosen, so cannot release her name and PIN")
	}
	if _, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(1), ben, g.phones[0]); status != http.StatusOK {
		t.Errorf("Ben on the shared phone: %d, want 200", status)
	}
	phone, status := joinWithPIN(t, g.env.handler, g.session.Code, g.id(0), ana)
	if status != http.StatusOK {
		t.Fatalf("Ana back with her PIN: %d, want 200", status)
	}
	if got := viewSession(t, g.env.handler, g.session.Code, phone); !got.AnswersLocked {
		t.Error("Ana's answers are no longer locked")
	}

	changeState(t, g.env.handler, g.admin, g.session.Code, "ended")
	if status := leave(phone); status != http.StatusConflict {
		t.Errorf("leave after the end: %d, want 409", status)
	}
}
