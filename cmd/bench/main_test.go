package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"app/oracle/bench"
)

func TestSameStamp(t *testing.T) {
	a := stamp{Template: "disgo_snapshot", OID: 100, RefOID: 200, DisgoOID: 300}
	if !sameStamp(a, a) {
		t.Fatal("identical stamp must skip the reset")
	}
	for name, b := range map[string]stamp{
		"a rebuilt template (new OID)":                   {Template: "disgo_snapshot", OID: 101, RefOID: 200, DisgoOID: 300},
		"another template":                               {Template: "disgo_vol_small", OID: 100, RefOID: 200, DisgoOID: 300},
		"a mode change":                                  {Template: "disgo_snapshot", OID: 100, RefOID: 200, DisgoOID: 300, Native: true},
		"a reference database recreated since":           {Template: "disgo_snapshot", OID: 100, RefOID: 201, DisgoOID: 300},
		"a Disgo database recreated since (oracle, e2e)": {Template: "disgo_snapshot", OID: 100, RefOID: 200, DisgoOID: 301},
	} {
		if sameStamp(a, b) {
			t.Errorf("%s must reset", name)
		}
	}
	if sameStamp(stamp{}, stamp{}) {
		t.Fatal("an unresolved template never skips")
	}
	if sameStamp(stamp{Template: "x", OID: 1}, stamp{Template: "x", OID: 1}) {
		t.Fatal("missing target databases never skip")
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
// Each case gets its own servers: the load cancels its last requests at the
// deadline, but a server may still run their handlers afterwards, so a case
// reads what it saw only after Close has waited for every handler.
func TestEndpointUserAgentReachesBothSides(t *testing.T) {
	for _, tc := range []struct {
		e    endpoint
		want string
	}{
		{endpoint{Path: "/latest"}, browserUA},
		{endpoint{Path: "/latest.json?page=1"}, "Go-http-client/1.1"},
		{endpoint{Path: "/latest", UserAgent: "Googlebot/2.1"}, "Googlebot/2.1"},
	} {
		var mu sync.Mutex
		seen := map[string]map[string]bool{}
		side := func(name string) *httptest.Server {
			seen[name] = map[string]bool{}
			return httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				seen[name][r.UserAgent()] = true
			}))
		}
		ref, dis := side(sideRef), side(sideDisgo)
		c := &config{ref: ref.URL, disgo: dis.URL, portForward: true, concurrency: 2, reqTimeout: time.Second}
		for _, s := range []string{sideRef, sideDisgo} {
			_, _ = c.load(t.Context(), tc.e, s, 50*time.Millisecond) // only the headers are under test
		}
		ref.Close()
		dis.Close()
		for _, name := range []string{sideRef, sideDisgo} {
			if len(seen[name]) != 1 || !seen[name][tc.want] {
				t.Errorf("%s %s: user agents %v, want only %q", tc.e.Path, name, seen[name], tc.want)
			}
		}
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
	if r, err := parseRun([]byte("noise\n{\"p95_ns\":1500000,\"samples\":10}\n")); err != nil || r.P95 != 1500*time.Microsecond {
		t.Fatalf("parseRun = %v, %v", r, err)
	}
	r, err := parseRun([]byte(`{"p95_ns":1,"samples":4,"profile":{"db_time_ns":300,"server_time_ns":1000,"queries":2,"samples":4}}`))
	if err != nil || r.Profile == nil || r.Profile.DBShare() != 0.3 {
		t.Fatalf("parseRun profile = %+v, %v", r.Profile, err)
	}
	if _, err := parseRun([]byte(`{"p95_ns":0,"samples":3,"error":"sample 1: status 500"}`)); err == nil {
		t.Fatal("a run with an error must fail")
	}
}

func TestCheckTags(t *testing.T) {
	if err := checkTags("<no value>", ""); err != nil {
		t.Fatalf("an unlabelled image is the default build: %v", err)
	}
	if err := checkTags("disgotest", ""); err == nil {
		t.Fatal("a gate run must refuse the test build")
	}
	if err := checkTags("", "disgotest"); err == nil {
		t.Fatal("a -db-time run must refuse the default build")
	}
}

// A long gate run is split with -only and -merge: results keep the order of
// bench/endpoints.yaml, a remeasured endpoint replaces its old result, and
// results of another commit or mode never merge.
func TestOnlyAndMerge(t *testing.T) {
	eps := []endpoint{{Unit: "a"}, {Unit: "b"}, {Unit: "c"}}
	got, err := selectEndpoints(eps, map[string]bool{"c": true, "a": true})
	if err != nil || len(got) != 2 || got[0].Unit != "a" || got[1].Unit != "c" {
		t.Fatalf("selectEndpoints = %v, %v", got, err)
	}
	if _, err := selectEndpoints(eps, map[string]bool{"zz": true}); err == nil {
		t.Fatal("an unknown -only unit must fail")
	}
	prev := []bench.EndpointResult{{Unit: "c", Note: "old"}, {Unit: "gone"}, {Unit: "b", Note: "old"}}
	merged := mergeResults(eps, prev, []bench.EndpointResult{{Unit: "a"}, {Unit: "c", Note: "new"}})
	var units []string
	for _, r := range merged {
		units = append(units, r.Unit+":"+r.Note)
	}
	if strings.Join(units, ",") != "a:,b:old,c:new" {
		t.Fatalf("mergeResults = %v", units)
	}
	path := filepath.Join(t.TempDir(), "r.json")
	if got, err := mergeable(path, bench.Results{Commit: "x"}); err != nil || got != nil {
		t.Fatalf("a missing file merges nothing: %v, %v", got, err)
	}
	if err := writeJSON(path, bench.Results{Commit: "x", Endpoints: prev}); err != nil {
		t.Fatal(err)
	}
	if got, err := mergeable(path, bench.Results{Commit: "x"}); err != nil || len(got) != 3 {
		t.Fatalf("same commit and mode: %v, %v", got, err)
	}
	for _, now := range []bench.Results{{Commit: "y"}, {Commit: "x", Quick: true}, {Commit: "x", DBTime: true}} {
		if _, err := mergeable(path, now); err == nil {
			t.Fatalf("%+v must not merge into commit x results", now)
		}
	}
}
