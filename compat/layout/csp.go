// Derived from Discourse lib/content_security_policy.rb, lib/content_security_policy/builder.rb and lib/content_security_policy/default.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"context"
	"strconv"

	"app/compat/anoncache"
)

// newNonce is ContentSecurityPolicy.nonce: SecureRandom.alphanumeric(25).
// A cacheable request gets a placeholder the anoncache.Injector replaces on
// every response, cached or not (nonce_placeholder).
func newNonce(ctx context.Context) (nonce string, placeholder bool, err error) {
	if anoncache.Cacheable(ctx) {
		nonce, err = anoncache.NoncePlaceholder()
		return nonce, true, err
	}
	nonce, err = anoncache.Alphanumeric(25)
	return nonce, false, err
}

// csp is the Content-Security-Policy header with the default site settings
// (content_security_policy on, no extra sources, no frame ancestors):
// ContentSecurityPolicy::Default with the nonce for script-src.
func csp(nonce string) string {
	return "base-uri 'self'; object-src 'none'; script-src 'nonce-" + nonce +
		"' 'strict-dynamic' 'wasm-unsafe-eval'; worker-src 'self' blob:; frame-ancestors 'self'; manifest-src 'self'"
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
