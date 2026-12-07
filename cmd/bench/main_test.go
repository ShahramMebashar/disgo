package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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
// explicit user_agent wins (host-side load, the port-forward diagnostic).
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
	ref, dis := side(sideRef), side(sideDisgo)
	defer ref.Close()
	defer dis.Close()
	c := &config{ref: ref.URL, disgo: dis.URL, portForward: true, concurrency: 2, reqTimeout: time.Second}
	for _, tc := range []struct {
		e    endpoint
		want string
	}{
		{endpoint{Path: "/latest"}, browserUA},
		{endpoint{Path: "/latest.json?page=1"}, "Go-http-client/1.1"},
		{endpoint{Path: "/latest", UserAgent: "Googlebot/2.1"}, "Googlebot/2.1"},
	} {
		mu.Lock()
		seen = map[string]map[string]bool{}
		mu.Unlock()
		for _, s := range []string{sideRef, sideDisgo} {
			_, _ = c.p95(t.Context(), tc.e, s, 50*time.Millisecond) // only the headers are under test
		}
		mu.Lock() // a request still in flight from the load may be writing
		for _, name := range []string{sideRef, sideDisgo} {
			if len(seen[name]) != 1 || !seen[name][tc.want] {
				t.Errorf("%s %s: user agents %v, want only %q", tc.e.Path, name, seen[name], tc.want)
			}
		}
		mu.Unlock()
	}
}

// In-network, each side is loaded by service name through the bench-runner,
// with the same user agent and the Host its port-forwarded URL would send.
func TestInNetworkRunnerTargetsServicesWithSameHeaders(t *testing.T) {
	c := &config{ref: "http://localhost:9393", disgo: "http://localhost:8100", concurrency: 16, reqTimeout: 3 * time.Second}
	e := endpoint{Path: "/latest"}
	got := map[string]string{}
	for _, s := range []string{sideRef, sideDisgo} {
		u, h := c.target(e, s)
		got[s] = strings.Join(c.runnerArgs(u, h, 8*time.Second), " ")
	}
	tail := " -concurrency 16 -duration 8s -request-timeout 3s -header Host: localhost:%s -header User-Agent: " + browserUA
	for s, want := range map[string]string{
		sideRef:   "run --rm --no-deps -T bench-runner -url http://discourse-bench:3000/latest" + fmt.Sprintf(tail, "9393"),
		sideDisgo: "run --rm --no-deps -T bench-runner -url http://disgo-bench:8000/latest" + fmt.Sprintf(tail, "8100"),
	} {
		if !strings.HasSuffix(got[s], want) {
			t.Errorf("%s: %s\nwant suffix %s", s, got[s], want)
		}
	}
}

func TestParseRun(t *testing.T) {
	if d, err := parseRun([]byte("noise\n{\"p95_ns\":1500000,\"samples\":10}\n")); err != nil || d != 1500*time.Microsecond {
		t.Fatalf("parseRun = %v, %v", d, err)
	}
	if _, err := parseRun([]byte(`{"p95_ns":0,"samples":3,"error":"sample 1: status 500"}`)); err == nil {
		t.Fatal("a run with an error must fail")
	}
}
