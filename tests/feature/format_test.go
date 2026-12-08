package feature_test

import (
	"strings"
	"testing"
)

// request.format as the reference resolves it on the HTML routes (checked
// against the pinned reference): an XHR's Accept is trusted even when it
// looks like a browser's, so text/html renders the page and JSON first
// renders JSON; without XHR a browser-like Accept (with */*) is ignored.
//
// parity:action:list#latest
// parity:action:categories#index
// parity:action:topics#show
// parity:action:users#show
func TestFormatFromAcceptAndXHR(t *testing.T) {
	c := listClient(t)
	xhr := c.WithHeader("X-Requested-With", "XMLHttpRequest")
	for _, p := range []string{"/latest", "/categories", "/t/pinned-in-general/11", "/u/alice"} {
		for _, tc := range []struct {
			accept string
			xhr    bool
			json   bool
		}{
			{"text/html", true, false},
			{"application/json, text/javascript, */*; q=0.01", true, true},
			{"application/json, text/javascript, */*; q=0.01", false, false},
			{"application/json", true, true},
			{"application/json", false, true},
		} {
			cl := c
			if tc.xhr {
				cl = xhr
			}
			ct := cl.WithHeader("Accept", tc.accept).Get(p).Header.Get("Content-Type")
			if got := strings.HasPrefix(ct, "application/json"); got != tc.json {
				t.Errorf("%s Accept %q xhr %v: Content-Type %q, want json %v", p, tc.accept, tc.xhr, ct, tc.json)
			}
		}
	}
}
