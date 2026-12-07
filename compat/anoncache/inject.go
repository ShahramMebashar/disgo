// Derived from Discourse lib/middleware/csp_script_nonce_injector.rb, lib/middleware/track_view_session_id_injector.rb, lib/content_security_policy.rb (nonce_placeholder) and app/helpers/application_helper.rb (track_view_session_id_placeholder) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package anoncache

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"go.laravel.com/web"
)

// Placeholder headers a page sets so the Injector, outside the cache,
// fills in a fresh value on every response, cached or not.
const (
	NoncePlaceholderHeader     = "Discourse-CSP-Nonce-Placeholder"
	TrackViewPlaceholderHeader = "Discourse-Track-View-Session-Id-Placeholder"
)

// NoncePlaceholder is the nonce_placeholder of a cacheable request.
func NoncePlaceholder() (string, error) { return placeholder("csp_nonce_placeholder_") }

// TrackViewPlaceholder is track_view_session_id_placeholder.
func TrackViewPlaceholder() (string, error) { return placeholder("track_view_session_id_placeholder_") }

func placeholder(prefix string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "[[" + prefix + hex.EncodeToString(b) + "]]", nil
}

// Injector is CspScriptNonceInjector and TrackViewSessionIdInjector: it
// replaces each placeholder a response names with a value of its own,
// every CSP nonce placeholder in the body and the policy, and the first
// track-view placeholder in the body.
var Injector = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Header == nil {
		return res
	}
	if ph := res.Header.Get(NoncePlaceholderHeader); ph != "" {
		res.Header.Del(NoncePlaceholderHeader)
		nonce, err := Alphanumeric(25)
		if err != nil {
			return web.Fail(err)
		}
		res.Body = bytes.ReplaceAll(res.Body, []byte(ph), []byte(nonce))
		for _, name := range []string{"Content-Security-Policy", "Content-Security-Policy-Report-Only"} {
			if v := res.Header.Get(name); v != "" {
				res.Header.Set(name, strings.ReplaceAll(v, ph, nonce))
			}
		}
	}
	if ph := res.Header.Get(TrackViewPlaceholderHeader); ph != "" {
		res.Header.Del(TrackViewPlaceholderHeader)
		id, err := Alphanumeric(32) // RequestTracker::MAX_SESSION_ID_LENGTH
		if err != nil {
			return web.Fail(err)
		}
		res.Body = bytes.Replace(res.Body, []byte(ph), []byte(id), 1)
	}
	return res
})

// nonceAlphabet is SecureRandom.alphanumeric's.
const nonceAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// Alphanumeric is SecureRandom.alphanumeric(n): uniform over the 62
// characters (bytes of 248 and up are redrawn).
func Alphanumeric(n int) (string, error) {
	out := make([]byte, 0, n)
	buf := make([]byte, n)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, c := range buf {
			if c < 248 && len(out) < n { // 248 = 4 * 62
				out = append(out, nonceAlphabet[int(c)%len(nonceAlphabet)])
			}
		}
	}
	return string(out), nil
}
