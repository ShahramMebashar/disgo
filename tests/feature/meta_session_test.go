package feature_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/cookie"

	"app/tests"
)

var csrfCookie = regexp.MustCompile(`^_forum_session=[^;]+; path=/; HttpOnly; SameSite=Lax$`)

func csrfResponse(t *testing.T, body string) string {
	t.Helper()
	var v struct{ CSRF string }
	if err := json.Unmarshal([]byte(body), &v); err != nil || len(v.CSRF) != 86 {
		t.Fatalf("csrf body = %s (%v)", body, err)
	}
	return v.CSRF
}

// Reference curl -H 'X-Requested-With: XMLHttpRequest' /session/csrf:
// {"csrf":"<86 chars>"}, no-cache, no-store, and an encrypted _forum_session
// cookie (path=/; HttpOnly; SameSite=Lax). The token stays the same for the
// session.
//
// parity:route:GET /session/csrf
// parity:action:session#csrf
func TestSessionCSRF(t *testing.T) {
	c := tests.New(t).WithHeader("X-Requested-With", "XMLHttpRequest")
	r := c.Get("/session/csrf").AssertOK().
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("Cache-Control", "no-cache, no-store")
	token := csrfResponse(t, r.Body)
	cookies := r.Header.Values("Set-Cookie")
	if len(cookies) != 1 || !csrfCookie.MatchString(cookies[0]) {
		t.Fatalf("Set-Cookie = %q", cookies)
	}
	value := cookie.Unescape(strings.TrimPrefix(strings.SplitN(cookies[0], ";", 2)[0], "_forum_session="))

	again := c.WithCookie("_forum_session", value).Get("/session/csrf").AssertOK()
	if got := csrfResponse(t, again.Body); got != token {
		t.Errorf("csrf with the session cookie = %s, want %s", got, token)
	}
	other := csrfResponse(t, c.WithCookie("_forum_session", "garbage").Get("/session/csrf").AssertOK().Body)
	if other == token {
		t.Error("a cookie that does not decrypt must start a new session")
	}
	if c.Get("/session/csrf.json").AssertOK().Header.Get("Content-Type") == "" {
		t.Error("/session/csrf.json must be served")
	}
}

// force_https makes the session cookie secure; Rack then sends it only over
// HTTPS, so on plain HTTP the reference sends no Set-Cookie at all.
//
// parity:action:session#csrf
func TestSessionCSRFSecureWithForceHTTPS(t *testing.T) {
	c := tests.New(t).WithHeader("X-Requested-With", "XMLHttpRequest")
	setSetting(t, c, "force_https", "t")
	if got := c.Get("/session/csrf").AssertOK().Header.Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("Set-Cookie over HTTP = %q, want none", got)
	}
	got := c.WithIP("10.0.0.2").WithHeader("X-Forwarded-Proto", "https").Get("/session/csrf").AssertOK().Header.Get("Set-Cookie")
	if !strings.HasSuffix(got, "; path=/; secure; HttpOnly; SameSite=Lax") {
		t.Errorf("Set-Cookie = %q, want secure", got)
	}
}

// Rails also varies on Content-Type for a request without an Accept header
// (the Go test client sends none; the Ember app sends */*).
//
// parity:action:session#csrf
func TestSessionCSRFVary(t *testing.T) {
	c := tests.New(t).WithHeader("X-Requested-With", "XMLHttpRequest")
	c.Get("/session/csrf").AssertHeader("Vary", "Accept, Content-Type, X-Requested-With")
	c.WithHeader("Accept", "*/*").Get("/session/csrf").AssertHeader("Vary", "Accept, X-Requested-With")
	if v := c.Get("/session/csrf.json").Header.Get("Vary"); v != "" {
		t.Errorf("/session/csrf.json Vary = %q, want none", v)
	}
}
