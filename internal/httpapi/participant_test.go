package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/omarkohl/predictably/internal/httpapi"
)

const deviceCookieName = "predictably_device"

func openSessionFor(t *testing.T, h http.Handler, c *http.Cookie) httpapi.Session {
	t.Helper()
	created := createSession(t, h, c, newSessionInput())
	return changeState(t, h, c, created.Code, "open")
}

func viewSession(t *testing.T, h http.Handler, code string, cookies ...*http.Cookie) httpapi.ParticipantSession {
	t.Helper()
	rec := send(t, h, http.MethodGet, "/api/sessions/"+code, "", cookies...)
	if rec.Code != http.StatusOK {
		t.Fatalf("view %s: %d %q, want 200", code, rec.Code, rec.Body.String())
	}
	return decode[httpapi.ParticipantSession](t, rec)
}

func join(t *testing.T, h http.Handler, code string, personID int64, cookies ...*http.Cookie) (*http.Cookie, int) {
	t.Helper()
	rec := sendJSON(t, h, http.MethodPost, "/api/sessions/"+code+"/join", httpapi.JoinRequest{PersonID: personID}, cookies...)
	for _, c := range rec.Result().Cookies() {
		if c.Name == deviceCookieName {
			return c, rec.Code
		}
	}
	return nil, rec.Code
}

func mustJoin(t *testing.T, h http.Handler, code string, personID int64) *http.Cookie {
	t.Helper()
	device, status := join(t, h, code, personID)
	if status != http.StatusOK || device == nil {
		t.Fatalf("join: %d, cookie %v; want 200 with the device cookie", status, device)
	}
	return device
}

func TestAParticipantSeesTheOpenSessionWithItsNamesOnly(t *testing.T) {
	env := newTestEnv(t)
	session := openSessionFor(t, env.handler, adminCookie(t, env.handler))

	rec := send(t, env.handler, http.MethodGet, "/api/sessions/"+session.Code, "")

	got := decode[httpapi.ParticipantSession](t, rec)
	if got.Code != session.Code || got.Title != "Newcomb night" || got.State != "open" || got.MeID != 0 {
		t.Errorf("session = %+v", got)
	}
	if len(got.Persons) != 2 || got.Persons[0].Name != "Ana" || got.Persons[0].Taken || got.Persons[1].Name != "Ben" {
		t.Errorf("persons = %+v", got.Persons)
	}
	if strings.Contains(rec.Body.String(), "predictor") {
		t.Errorf("the participant view shows more than names: %s", rec.Body.String())
	}
}

func TestADraftSessionShowsNoNamesAndAnUnknownCodeIsNotFound(t *testing.T) {
	env := newTestEnv(t)
	draft := createSession(t, env.handler, adminCookie(t, env.handler), newSessionInput())

	got := viewSession(t, env.handler, draft.Code)

	if got.State != "draft" || len(got.Persons) != 0 {
		t.Errorf("draft = %+v, want state draft and no names", got)
	}
	if rec := send(t, env.handler, http.MethodGet, "/api/sessions/zzzzz", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown code: %d, want 404", rec.Code)
	}
}

func TestAParticipantChoosesANameAndKeepsIt(t *testing.T) {
	env := newTestEnv(t)
	session := openSessionFor(t, env.handler, adminCookie(t, env.handler))
	ben := session.Persons[1]

	device := mustJoin(t, env.handler, session.Code, ben.ID)

	if !device.HttpOnly || device.SameSite != http.SameSiteLaxMode || device.MaxAge <= 0 {
		t.Errorf("device cookie = %+v, want HttpOnly, Lax, persistent", device)
	}
	if got := viewSession(t, env.handler, session.Code, device); got.MeID != ben.ID || !got.Persons[1].Taken {
		t.Errorf("view with the device = %+v, want me = Ben", got)
	}
	if got := viewSession(t, env.handler, session.Code); got.MeID != 0 || !got.Persons[1].Taken {
		t.Errorf("view without the device = %+v, want Ben taken and me unset", got)
	}
	if _, status := join(t, env.handler, session.Code, ben.ID, device); status != http.StatusOK {
		t.Errorf("joining as the own name again: %d, want 200", status)
	}
}

func TestANameChosenOnOneDeviceCannotBeChosenOnAnother(t *testing.T) {
	env := newTestEnv(t)
	session := openSessionFor(t, env.handler, adminCookie(t, env.handler))
	first := mustJoin(t, env.handler, session.Code, session.Persons[0].ID)
	second := mustJoin(t, env.handler, session.Code, session.Persons[1].ID)

	if _, status := join(t, env.handler, session.Code, session.Persons[0].ID, second); status != http.StatusConflict {
		t.Errorf("second device takes Ana: %d, want 409", status)
	}
	if _, status := join(t, env.handler, session.Code, session.Persons[0].ID); status != http.StatusConflict {
		t.Errorf("new device takes Ana: %d, want 409", status)
	}
	if _, status := join(t, env.handler, session.Code, session.Persons[1].ID, first); status != http.StatusConflict {
		t.Errorf("first device takes a second name: %d, want 409", status)
	}
	if got := viewSession(t, env.handler, session.Code, first); got.MeID != session.Persons[0].ID {
		t.Errorf("first device is %d, want Ana", got.MeID)
	}
}

func TestJoiningIsRefusedUnlessTheSessionIsOpen(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	draft := createSession(t, env.handler, c, newSessionInput())

	if _, status := join(t, env.handler, draft.Code, draft.Persons[0].ID); status != http.StatusConflict {
		t.Errorf("join a draft: %d, want 409", status)
	}
	if _, status := join(t, env.handler, "zzzzz", 1); status != http.StatusNotFound {
		t.Errorf("join an unknown session: %d, want 404", status)
	}
	other := openSessionFor(t, env.handler, c)
	if _, status := join(t, env.handler, other.Code, draft.Persons[0].ID); status != http.StatusNotFound {
		t.Errorf("join as a person of another session: %d, want 404", status)
	}
}

func TestTheAdminReleasesANameForANewDevice(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	session := openSessionFor(t, env.handler, c)
	ana := session.Persons[0]
	oldPhone := mustJoin(t, env.handler, session.Code, ana.ID)
	if got := getSession(t, env.handler, c, session.Code); !got.Persons[0].Claimed || got.Persons[1].Claimed {
		t.Errorf("admin persons = %+v, want only Ana claimed", got.Persons)
	}

	rec := sendJSON(t, env.handler, http.MethodPost, "/api/admin/sessions/"+session.Code+"/release",
		httpapi.ReleaseRequest{PersonID: ana.ID}, c)
	if rec.Code != http.StatusOK || decode[httpapi.Session](t, rec).Persons[0].Claimed {
		t.Fatalf("release: %d %q, want 200 with Ana free", rec.Code, rec.Body.String())
	}

	if got := viewSession(t, env.handler, session.Code, oldPhone); got.MeID != 0 || got.Persons[0].Taken {
		t.Errorf("after release = %+v, want Ana free and the old phone without a name", got)
	}
	mustJoin(t, env.handler, session.Code, ana.ID)
}

func TestAnEditByTheAdminKeepsTheChosenNames(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)
	session := openSessionFor(t, env.handler, c)
	phone := mustJoin(t, env.handler, session.Code, session.Persons[0].ID)
	edit := openInput(session)
	edit.Persons[0].Name = "Anna"

	if rec := sendJSON(t, env.handler, http.MethodPut, "/api/admin/sessions/"+session.Code, edit, c); rec.Code != http.StatusOK {
		t.Fatalf("edit: %d %q", rec.Code, rec.Body.String())
	}

	if got := viewSession(t, env.handler, session.Code, phone); got.MeID != session.Persons[0].ID || got.Persons[0].Name != "Anna" {
		t.Errorf("after edit = %+v, want the phone still Anna", got)
	}
}
