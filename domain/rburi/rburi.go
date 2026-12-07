// Package rburi answers what Ruby's URI parser (URI::RFC3986_Parser, the
// default of URI.parse and Kernel#URI) accepts.
//
// Derived from the Ruby uri library's RFC 3986 grammar (BSD-2-Clause) as
// Discourse relies on it; no source is copied.
package rburi

import "strings"

// Valid is whether URI.parse accepts the characters of s: unreserved and
// reserved characters and well-formed percent escapes only. Anything else
// (non-ASCII, spaces, <, >, ") raises URI::InvalidURIError.
func Valid(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("-._~:/?#[]@!$&'()*+,;=", c) >= 0:
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			i += 2
		default:
			return false
		}
	}
	return true
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }
