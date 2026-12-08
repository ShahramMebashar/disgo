// Derived from Discourse app/controllers/session_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package session ports the part of Discourse's SessionController an
// anonymous visitor uses: the CSRF token.
package session

import (
	"crypto/rand"
	"encoding/base64"
	"strings"

	"go.laravel.com/cookie"
	"go.laravel.com/crypt"
	"go.laravel.com/web"

	"app/compat/layout"
	"app/compat/request"
	"app/domain/rbjson"
)

// cookieName is Rails' session cookie (GlobalSetting.session_store _forum_session).
const cookieName = "_forum_session"

// CSRF ports SessionController#csrf (session_controller.rb:52-54):
// {"csrf": token} and the session cookie holding the token. The cookie value
// is the token encrypted with the application key; one that does not decrypt
// starts a new session. Rails masks the token on every call; Disgo returns
// the session's token itself.
func CSRF(r *web.Request) *web.Response {
	if !request.FormatJSON(r) && !request.XHR(r) {
		// check_xhr: a browser gets the Ember shell (default/empty).
		return layout.Respond(r, layout.Page{Route: "session/csrf", Content: "empty\n", RenderEmpty: true})
	}
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		return web.Fail(err)
	}
	token := sessionToken(r)
	if token == "" {
		if token, err = newToken(); err != nil {
			return web.Fail(err)
		}
	}
	sealed, err := crypt.EncryptString(ctx, token)
	if err != nil {
		return web.Fail(err)
	}
	body, err := rbjson.Encode(rbjson.Object{{Key: "csrf", Val: token}}, true)
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(string(body)).
		WithHeader("Content-Type", "application/json; charset=utf-8").
		WithHeader("Cache-Control", "no-cache, no-store")
	if c, ok := sessionCookie(r, s.Bool("force_https"), sealed); ok {
		res = res.WithHeader("Set-Cookie", c)
	}
	if !strings.HasSuffix(r.URL.Path, ".json") { // the format-less route varies on Accept
		vary := request.Vary
		if r.Header.Get("Accept") == "" { // Rails also varies on Content-Type without an Accept header
			vary = "Accept, Content-Type, X-Requested-With"
		}
		res = res.WithHeader("Vary", vary)
	}
	return request.Finish(res, s)
}

// sessionCookie is the Set-Cookie value. With force_https the cookie is
// secure, and Rack does not send a secure cookie over plain HTTP.
func sessionCookie(r *web.Request, forceHTTPS bool, sealed string) (string, bool) {
	value := cookieName + "=" + cookie.Escape(sealed)
	switch {
	case !forceHTTPS:
		return value + "; path=/; HttpOnly; SameSite=Lax", true
	case r.IsSecure():
		return value + "; path=/; secure; HttpOnly; SameSite=Lax", true
	}
	return "", false
}

// sessionToken is the token in the request's session cookie, "" without one.
func sessionToken(r *web.Request) string {
	sealed := r.CookieValue(cookieName)
	if sealed == "" {
		return ""
	}
	token, err := crypt.DecryptString(r.Context(), sealed)
	if err != nil {
		return ""
	}
	return token
}

// newToken is a 64 byte random token, URL-safe base64 without padding (86
// characters, like Rails' masked authenticity tokens).
func newToken() (string, error) {
	b := make([]byte, 64)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
