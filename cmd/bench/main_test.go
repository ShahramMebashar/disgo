package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestSameStamp(t *testing.T) {
	a := stamp{Template: "disgo_snapshot", OID: 100}
	if !sameStamp(a, a) {
		t.Fatal("identical stamp must skip the reset")
	}
	if sameStamp(a, stamp{Template: "disgo_snapshot", OID: 101}) {
		t.Fatal("a rebuilt template (new OID) must reset")
	}
	if sameStamp(a, stamp{Template: "disgo_vol_small", OID: 100}) {
		t.Fatal("another template must reset")
	}
	if sameStamp(a, stamp{Template: "disgo_snapshot", OID: 100, Native: true}) {
		t.Fatal("a mode change must reset")
	}
	if sameStamp(stamp{}, stamp{}) {
		t.Fatal("an unresolved template never skips")
	}
}

func TestCheckRevision(t *testing.T) {
	if err := checkRevision("abc-dirty", "abc-dirty"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"", "<no value>", "other"} {
		if err := checkRevision(label, "abc"); err == nil {
			t.Fatalf("label %q must be refused", label)
		}
	}
	if err := checkRevision("", ""); err == nil {
		t.Fatal("an unknown commit never verifies")
	}
}

// Both sides of an endpoint are loaded with the same user agent: an HTML
// endpoint defaults to a desktop browser, a JSON one keeps Go's, and an
// explicit user_agent wins.
func TestEndpointUserAgentReachesBothSides(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]map[string]bool{}
	side := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			if seen[name] == nil {
				seen[name] = map[string]bool{}
			}
			seen[name][r.UserAgent()] = true
		}))
	}
	ref, dis := side("ref"), side("disgo")
	defer ref.Close()
	defer dis.Close()
	c := &config{concurrency: 2, reqTimeout: time.Second}
	for _, tc := range []struct {
		e    endpoint
		want string
	}{
		{endpoint{Path: "/latest"}, browserUA},
		{endpoint{Path: "/latest.json?page=1"}, "Go-http-client/1.1"},
		{endpoint{Path: "/latest", UserAgent: "Googlebot/2.1"}, "Googlebot/2.1"},
	} {
		seen = map[string]map[string]bool{}
		c.load(t.Context(), tc.e, ref.URL+tc.e.Path, 50*time.Millisecond)
		c.load(t.Context(), tc.e, dis.URL+tc.e.Path, 50*time.Millisecond)
		for _, name := range []string{"ref", "disgo"} {
			if len(seen[name]) != 1 || !seen[name][tc.want] {
				t.Errorf("%s %s: user agents %v, want only %q", tc.e.Path, name, seen[name], tc.want)
			}
		}
	}
}
