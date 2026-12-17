package httpapi_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/httpapi"
)

const adminCookieName = "predictably_admin"

func logIn(t *testing.T, h http.Handler, password string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(httpapi.LoginRequest{Password: password})
	if err != nil {
		t.Fatal(err)
	}
	return send(t, h, http.MethodPost, "/api/login", string(body))
}

func responseAdminCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == adminCookieName {
			return c
		}
	}
	return nil
}

func adminCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	rec := logIn(t, h, testPassword)
	c := responseAdminCookie(rec)
	if rec.Code != http.StatusNoContent || c == nil {
		t.Fatalf("login: %d %q, cookie %v; want 204 with the admin cookie", rec.Code, rec.Body.String(), c)
	}
	return c
}

func adminSessionStatus(t *testing.T, h http.Handler, cookies ...*http.Cookie) int {
	t.Helper()
	return send(t, h, http.MethodGet, "/api/admin/session", "", cookies...).Code
}

func errorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body httpapi.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return body.Error
}

func TestAdminLogsInWithTheRightPassword(t *testing.T) {
	env := newTestEnv(t)

	c := adminCookie(t, env.handler)

	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure {
		t.Errorf("cookie = %+v, want HttpOnly, SameSite=Lax, Path=/, not Secure over plain HTTP", c)
	}
	if want := int((30 * 24 * time.Hour).Seconds()); c.MaxAge != want {
		t.Errorf("MaxAge = %d, want %d (30 days)", c.MaxAge, want)
	}
	if got := adminSessionStatus(t, env.handler, c); got != http.StatusNoContent {
		t.Errorf("admin session with the cookie: %d, want 204", got)
	}
}

func TestLoginRefusesAWrongPassword(t *testing.T) {
	env := newTestEnv(t)

	for _, password := range []string{"", "wrong", testPassword + " ", strings.ToUpper(testPassword)} {
		rec := logIn(t, env.handler, password)

		if rec.Code != http.StatusUnauthorized || errorMessage(t, rec) != "wrong password" {
			t.Errorf("password %q: %d %q, want 401 wrong password", password, rec.Code, rec.Body.String())
		}
		if c := responseAdminCookie(rec); c != nil {
			t.Errorf("password %q set the admin cookie", password)
		}
	}
}

func TestLoginRefusesABodyThatIsNotJSON(t *testing.T) {
	env := newTestEnv(t)

	rec := send(t, env.handler, http.MethodPost, "/api/login", "password=x")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got %d %q, want 400", rec.Code, rec.Body.String())
	}
}

func TestAdminCookieIsSecureBehindAnHTTPSProxy(t *testing.T) {
	env := newTestEnv(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/login",
		strings.NewReader(`{"password":"`+testPassword+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()

	env.handler.ServeHTTP(rec, req)

	if c := responseAdminCookie(rec); c == nil || !c.Secure {
		t.Errorf("cookie = %+v, want Secure", c)
	}
}

func TestAdminSessionLastsThirtyDays(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	env.clock.Advance(30*24*time.Hour - time.Second)
	if got := adminSessionStatus(t, env.handler, c); got != http.StatusNoContent {
		t.Errorf("just before 30 days: %d, want 204", got)
	}
	env.clock.Advance(time.Second)
	if got := adminSessionStatus(t, env.handler, c); got != http.StatusUnauthorized {
		t.Errorf("after 30 days: %d, want 401", got)
	}
}

func TestAdminSessionRefusesAForgedCookie(t *testing.T) {
	env := newTestEnv(t)
	valid := adminCookie(t, env.handler).Value
	payload, _, _ := strings.Cut(valid, ".")

	for _, value := range []string{"", "x", "x.y", payload, payload + ".", valid + "x", "A" + valid[1:], payload + "." + payload} {
		rec := send(t, env.handler, http.MethodGet, "/api/admin/session", "", &http.Cookie{Name: adminCookieName, Value: value})

		if rec.Code != http.StatusUnauthorized || errorMessage(t, rec) != "not logged in" {
			t.Errorf("cookie %q: %d %q, want 401 not logged in", value, rec.Code, rec.Body.String())
		}
	}
}

func TestChangingThePasswordEndsAdminSessions(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	restarted := restart(t, env, "a new password")

	if got := adminSessionStatus(t, restarted.handler, c); got != http.StatusUnauthorized {
		t.Errorf("old cookie after a password change: %d, want 401", got)
	}
}

func TestAdminSessionSurvivesARestart(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	restarted := restart(t, env, testPassword)

	if got := adminSessionStatus(t, restarted.handler, c); got != http.StatusNoContent {
		t.Errorf("cookie after a restart: %d, want 204", got)
	}
}

func TestLogoutClearsTheAdminCookie(t *testing.T) {
	env := newTestEnv(t)
	c := adminCookie(t, env.handler)

	rec := send(t, env.handler, http.MethodPost, "/api/logout", "", c)

	cleared := responseAdminCookie(rec)
	if rec.Code != http.StatusNoContent || cleared == nil || cleared.MaxAge >= 0 || cleared.Value != "" {
		t.Errorf("logout: %d, cookie %+v; want 204 and an expired, empty cookie", rec.Code, cleared)
	}
}

func TestFiveWrongPasswordsBlockLoginsForAMinute(t *testing.T) {
	env := newTestEnv(t)
	kept := adminCookie(t, env.handler)
	for i := range 5 {
		if rec := logIn(t, env.handler, "wrong"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong password %d: %d, want 401", i+1, rec.Code)
		}
	}

	rec := logIn(t, env.handler, testPassword)
	if rec.Code != http.StatusTooManyRequests || responseAdminCookie(rec) != nil {
		t.Errorf("the right password after 5 wrong ones: %d, want 429 without a cookie", rec.Code)
	}
	if got := send(t, env.handler, http.MethodGet, "/api/admin/session", "", kept).Code; got != http.StatusNoContent {
		t.Errorf("an existing admin cookie meanwhile: %d, want 204", got)
	}
	env.clock.Advance(time.Minute)
	if rec := logIn(t, env.handler, testPassword); rec.Code != http.StatusNoContent {
		t.Errorf("the right password a minute later: %d, want 204", rec.Code)
	}
}

func TestRightPasswordsDoNotCountTowardsTheLoginLimit(t *testing.T) {
	env := newTestEnv(t)
	for i := range 10 {
		if rec := logIn(t, env.handler, testPassword); rec.Code != http.StatusNoContent {
			t.Fatalf("login %d: %d, want 204", i+1, rec.Code)
		}
	}
}

func TestParallelWrongPasswordsStillStopAfterFive(t *testing.T) {
	env := newTestEnv(t)
	body, err := json.Marshal(httpapi.LoginRequest{Password: "wrong"})
	if err != nil {
		t.Fatal(err)
	}
	statuses := make(chan int, 20)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			statuses <- send(t, env.handler, http.MethodPost, "/api/login", string(body)).Code
		})
	}
	wg.Wait()
	close(statuses)

	counts := map[int]int{}
	for status := range statuses {
		counts[status]++
	}
	if want := map[int]int{http.StatusUnauthorized: 5, http.StatusTooManyRequests: 15}; !maps.Equal(counts, want) {
		t.Errorf("statuses = %v, want %v", counts, want)
	}
}
