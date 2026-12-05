package parity

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	shaA = "1111111111111111111111111111111111111111"
	shaB = "2222222222222222222222222222222222222222"
)

func TestBenchCommitSHAParsesDescribe(t *testing.T) {
	for in, want := range map[string][2]string{
		shaA:                          {shaA, ""},
		"v0.1-24-g" + shaA:            {shaA, ""},
		"v0.1-24-g" + shaA + "-dirty": {shaA, "dirty"},
		shaA + "-dirty":               {shaA, "dirty"},
	} {
		sha, dirty, err := BenchCommitSHA(in)
		if err != nil || sha != want[0] || dirty != (want[1] == "dirty") {
			t.Fatalf("%q: %q %v %v", in, sha, dirty, err)
		}
	}
	for _, bad := range []string{"", "abc123", "v0.1", "v0.1-2-gabc"} {
		if _, _, err := BenchCommitSHA(bad); err == nil {
			t.Fatalf("%q should fail", bad)
		}
	}
}

func TestBenchStale(t *testing.T) {
	units := []string{"u1", "u2"}
	if ps := BenchStale(shaA, shaA, nil, units, units); len(ps) != 0 {
		t.Fatalf("fresh results flagged: %v", ps)
	}
	if ps := BenchStale(shaA, shaB, []string{"docs/parity/bench-M0b.md"}, units, units); len(ps) != 0 {
		t.Fatalf("an evidence-only commit (bench report) must not stale the results: %v", ps)
	}
	cases := map[string]struct {
		commit, head string
		changed      []string
		got          []string
		want         string
	}{
		"dirty":        {"v0.1-1-g" + shaA + "-dirty", shaA, nil, units, "dirty"},
		"other commit": {shaA, shaB, []string{"main.go"}, units, "HEAD is " + shaB},
		"missing unit": {shaA, shaA, nil, []string{"u1"}, "u2"},
		"unparseable":  {"garbage", shaA, nil, units, "commit"},
		"no commit":    {"", shaA, nil, units, "commit"},
	}
	for name, c := range cases {
		ps := BenchStale(c.commit, c.head, c.changed, c.got, units)
		if len(ps) == 0 || !strings.Contains(strings.Join(ps, "\n"), c.want) {
			t.Fatalf("%s: want problem containing %q, got %v", name, c.want, ps)
		}
	}
}

func TestLoadBenchUnits(t *testing.T) {
	p := filepath.Join(t.TempDir(), "endpoints.yaml")
	write(t, p, "- {unit: \"route:GET /a\", method: GET, path: /a, fixture: snapshot}\n- {unit: \"route:GET /b\", path: /b, fixture: vol_small}\n")
	us, err := LoadBenchUnits(p)
	if err != nil || strings.Join(us, ",") != "route:GET /a,route:GET /b" {
		t.Fatalf("%v %v", us, err)
	}
}

func TestBenchFreshAgainstGitRepo(t *testing.T) {
	d := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		out, err := git(d, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	run("init", "-q")
	run("config", "user.email", "t@example.com")
	run("config", "user.name", "t")
	write(t, filepath.Join(d, "bench/endpoints.yaml"), "- {unit: u1, path: /a}\n")
	run("add", ".")
	run("commit", "-qm", "a")
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	res := filepath.Join(t.TempDir(), "r.json")
	eps := filepath.Join(d, "bench/endpoints.yaml")
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1"}]}`)
	if err := BenchFresh(d, res, eps); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(d, "docs/parity/bench-M0b.md"), "report\n")
	run("add", ".")
	run("commit", "-qm", "report")
	if err := BenchFresh(d, res, eps); err != nil {
		t.Fatalf("report-only commit: %v", err)
	}
	write(t, filepath.Join(d, "main.go"), "package main\n")
	run("add", ".")
	run("commit", "-qm", "code")
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "main.go") {
		t.Fatalf("code change after bench must stale it: %v", err)
	}
}
