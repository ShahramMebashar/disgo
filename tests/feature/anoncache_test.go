package feature_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// A list is counted on its first anonymous miss, stored on the second and
// served from Redis from the third on (anon_cache_store_threshold 2).
//
// parity:route:GET /latest.:format
// parity:action:list#latest
func TestAnonymousCacheSkipStoreThenServe(t *testing.T) {
	c := listClient(t)
	first := c.Get("/latest.json").AssertOK().AssertHeader("X-Discourse-Cached", "skip")
	second := c.Get("/latest.json").AssertOK().AssertHeader("X-Discourse-Cached", "store")
	mustExec(t, c.Context(), `update topics set title = 'Changed', fancy_title = 'Changed' where id = 16`)
	third := c.Get("/latest.json").AssertOK().AssertHeader("X-Discourse-Cached", "true").
		AssertHeader("Content-Type", "application/json; charset=utf-8").AssertHeader("X-Discourse-Route", "list/latest")
	if first.Body != second.Body || third.Body != second.Body {
		t.Fatal("the cached body differs from the one stored")
	}
	// Another URL, Accept header or XHR flag is another entry.
	c.Get("/latest.json?page=0").AssertOK().AssertHeader("X-Discourse-Cached", "skip")
	c.WithHeader("X-Requested-With", "XMLHttpRequest").Get("/latest.json").AssertHeader("X-Discourse-Cached", "skip")
}

// The cache stays out of the way of logged-in, bypassing and non-GET
// requests, and never stores an error.
func TestAnonymousCacheBypasses(t *testing.T) {
	c := listClient(t)
	for _, b := range []struct {
		name string
		get  func() string
	}{
		{"auth cookie", func() string { return c.WithCookie("_t", "token").Get("/latest.json").Header.Get("X-Discourse-Cached") }},
		{"bypass cookie", func() string {
			return c.WithCookie("_bypass_cache", "1").Get("/latest.json").Header.Get("X-Discourse-Cached")
		}},
		{"api key", func() string {
			return c.WithHeader("Api-Key", "k").Get("/latest.json").Header.Get("X-Discourse-Cached")
		}},
		{"head", func() string { return c.Head("/latest.json").Header.Get("X-Discourse-Cached") }},
		{"error", func() string { return c.Get("/latest.json?page=x").Header.Get("X-Discourse-Cached") }},
		{"authentication data", func() string {
			return c.WithCookie("authentication_data", "x").Get("/top.json").Header.Get("X-Discourse-Cached")
		}},
	} {
		for range 3 {
			if got := b.get(); got != "" {
				t.Fatalf("%s: X-Discourse-Cached %q, want none", b.name, got)
			}
		}
	}
}

var cachedNonceRe = regexp.MustCompile(`nonce="([^"]+)"`)

// A cached page embeds a placeholder nonce; every response, stored or
// served from the cache, gets a fresh one in the body and the policy.
func TestAnonymousCacheHTMLGetsFreshNonce(t *testing.T) {
	c := listClient(t)
	var nonces []string
	for i, want := range []string{"skip", "store", "true"} {
		r := c.WithHeader("Accept", "text/html").Get("/latest").AssertOK().AssertHeader("X-Discourse-Cached", want)
		if strings.Contains(r.Body, "_placeholder_") || r.Header.Get("Discourse-CSP-Nonce-Placeholder") != "" {
			t.Fatalf("response %d leaks a placeholder", i)
		}
		m := cachedNonceRe.FindStringSubmatch(r.Body)
		if m == nil || len(m[1]) != 25 || !strings.Contains(r.Header.Get("Content-Security-Policy"), "'nonce-"+m[1]+"'") {
			t.Fatalf("response %d: nonce %v, policy %q", i, m, r.Header.Get("Content-Security-Policy"))
		}
		nonces = append(nonces, m[1])
	}
	if nonces[1] == nonces[2] {
		t.Fatal("the cached page reused the stored nonce")
	}
}

// A GET with a body is refused before the app (PAYLOAD_INVALID_REQUEST_METHODS).
func TestAnonymousCacheRefusesGETWithBody(t *testing.T) {
	c := listClient(t)
	req, _ := http.NewRequest(http.MethodGet, "/latest.json", strings.NewReader("x"))
	c.Do(req).AssertStatus(http.StatusRequestEntityTooLarge).AssertHeader("Cache-Control", "private, max-age=0, must-revalidate")
}
