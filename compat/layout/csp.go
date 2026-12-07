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

// alphanumeric is SecureRandom.alphanumeric(n): uniform over the 62
// characters (bytes of 248 and up are redrawn).
func alphanumeric(n int) (string, error) {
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

// csp is the Content-Security-Policy header with the default site settings
// (content_security_policy on, no extra sources, no frame ancestors):
// ContentSecurityPolicy::Default with the nonce for script-src.
func csp(nonce string) string {
	return "base-uri 'self'; object-src 'none'; script-src 'nonce-" + nonce +
		"' 'strict-dynamic' 'wasm-unsafe-eval'; worker-src 'self' blob:; frame-ancestors 'self'; manifest-src 'self'"
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
