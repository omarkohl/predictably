package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/omarkohl/predictably/internal/httpapi"
)

var wildcard = regexp.MustCompile(`\{[^}]*\}`)

func TestEveryAdminRouteRefusesARequestWithoutTheAdminCookie(t *testing.T) {
	env := newTestEnv(t)
	forged := &http.Cookie{Name: adminCookieName, Value: "forged.cookie"}
	var adminRoutes int

	for _, pattern := range httpapi.RoutePatterns() {
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			t.Errorf("route %q has no method: give every route one", pattern)
			continue
		}
		if !strings.HasPrefix(path, "/api/admin/") {
			continue
		}
		adminRoutes++
		path = wildcard.ReplaceAllString(path, "x")

		for _, cookies := range [][]*http.Cookie{nil, {forged}} {
			for _, body := range []string{"{}", "not json"} {
				rec := send(t, env.handler, method, path, body, cookies...)

				if rec.Code != http.StatusUnauthorized {
					t.Errorf("%s with cookies %v and body %q: %d, want 401", pattern, cookies, body, rec.Code)
				}
			}
		}
	}
	if adminRoutes == 0 {
		t.Error("found no /api/admin/ routes: the test would pass vacuously")
	}
}

// A cross-site HTML form cannot send JSON, so this keeps other sites from
// triggering state changes such as logout.
func TestEveryStateChangingRouteRefusesARequestThatIsNotJSON(t *testing.T) {
	env := newTestEnv(t)

	for _, pattern := range httpapi.RoutePatterns() {
		method, path, _ := strings.Cut(pattern, " ")
		if method == http.MethodGet {
			continue
		}
		req := httptest.NewRequestWithContext(t.Context(), method, wildcard.ReplaceAllString(path, "x"),
			strings.NewReader("password=x"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		env.handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnsupportedMediaType {
			t.Errorf("%s with a form body: %d, want 415", pattern, rec.Code)
		}
	}
}
