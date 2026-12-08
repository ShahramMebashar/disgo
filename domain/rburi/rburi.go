// Package rburi answers what Ruby's URI parser (URI::RFC3986_Parser, the
// default of URI.parse and Kernel#URI) accepts, and encodes URL components
// as Addressable::URI does.
//
// Derived from the Ruby uri library's RFC 3986 grammar (BSD-2-Clause) and
// Addressable's character classes (Apache-2.0) as Discourse relies on
// them; no source is copied.
package rburi

import (
	"net/url"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// Valid is whether URI.parse accepts the characters of s: unreserved and
// reserved characters and well-formed percent escapes only. Anything else
// (non-ASCII, spaces, <, >, ") raises URI::InvalidURIError.
func Valid(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte(reservedAndUnreserved, c) >= 0:
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			i += 2
		default:
			return false
		}
	}
	return true
}

const reservedAndUnreserved = "-._~:/?#[]@!$&'()*+,;="

// EncodeComponent is Addressable::URI.encode_component with its default
// character class (reserved and unreserved characters stay): every other
// byte becomes an uppercase percent escape, "%" included.
func EncodeComponent(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(reservedAndUnreserved, c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

// RootDomain is MiniSuffix.domain of a link's host (featured_link_root_domain):
// the registrable domain, the host itself when it has none, false without a host.
func RootDomain(link string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Hostname() == "" {
		return "", false
	}
	d, err := publicsuffix.EffectiveTLDPlusOne(u.Hostname())
	if err != nil {
		return u.Hostname(), true
	}
	return d, true
}
