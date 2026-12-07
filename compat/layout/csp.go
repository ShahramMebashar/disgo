// Derived from Discourse lib/content_security_policy.rb, lib/content_security_policy/builder.rb and lib/content_security_policy/default.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"crypto/rand"
	"strconv"
)

// nonceAlphabet is SecureRandom.alphanumeric's.
const nonceAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// newNonce is ContentSecurityPolicy.nonce: SecureRandom.alphanumeric(25).
func newNonce() (string, error) { return alphanumeric(25) }

// alphanumeric is SecureRandom.alphanumeric(n).
func alphanumeric(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = nonceAlphabet[int(b[i])%len(nonceAlphabet)]
	}
	return string(b), nil
}

// csp is the Content-Security-Policy header with the default site settings
// (content_security_policy on, no extra sources, no frame ancestors):
// ContentSecurityPolicy::Default with the nonce for script-src.
func csp(nonce string) string {
	return "base-uri 'self'; object-src 'none'; script-src 'nonce-" + nonce +
		"' 'strict-dynamic' 'wasm-unsafe-eval'; worker-src 'self' blob:; frame-ancestors 'self'; manifest-src 'self'"
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
