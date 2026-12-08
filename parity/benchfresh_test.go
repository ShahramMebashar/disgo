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
		"v0.2-0-g" + shaA:             {shaA, ""},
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
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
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

func newRepo(t *testing.T) (d string, run func(args ...string) string, res, eps string) {
	t.Helper()
	d = t.TempDir()
	run = func(args ...string) string {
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
	eps = filepath.Join(d, "bench/endpoints.yaml")
	write(t, eps, "- {unit: u1, path: /a}\n")
	write(t, filepath.Join(d, "code.go"), "package main\n")
	run("add", ".")
	run("commit", "-qm", "a")
	res = filepath.Join(t.TempDir(), "r.json")
	return d, run, res, eps
}

func TestBenchFreshRefusesQuick(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","quick":true,"endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "quick") {
		t.Fatalf("quick results must be refused: %v", err)
	}
}

func TestBenchFreshRefusesDBTimeProfile(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","db_time":true,"endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "DB-time") {
		t.Fatalf("a profiling run (test build) must be refused: %v", err)
	}
}

func TestBenchFreshSeesUntrackedGoFiles(t *testing.T) { // N2
	d, run, res, eps := newRepo(t)
	write(t, filepath.Join(d, "x.go"), "package main\n")
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	if strings.HasSuffix(head, "-dirty") {
		t.Fatal("precondition: describe misses untracked files")
	}
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "x.go") {
		t.Fatalf("untracked .go file must make the tree dirty: %v", err)
	}
}

func TestBenchFreshRenameIntoBenchDocIsStale(t *testing.T) { // N3
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	write(t, filepath.Join(d, "docs/parity/keep"), "x\n")
	run("add", ".")
	run("commit", "-qm", "dir")
	head = run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	run("mv", "code.go", "docs/parity/bench-x.md")
	run("commit", "-qm", "rename")
	if err := BenchFresh(d, res, eps); err == nil {
		t.Fatal("renaming code into a bench doc path must stale the results")
	}
}

func TestBenchFreshRefusesNative(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","native":true,"endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "native") {
		t.Fatalf("native results must be refused: %v", err)
	}
}

func TestBenchFreshRefusesPortForward(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","port_forward":true,"endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "port-forward") {
		t.Fatalf("port-forward results must be refused: %v", err)
	}
}

func TestBenchFreshProfileMustMatchYAML(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	// profile in results but not in the yaml
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000,"profile":"db 70%: q"}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "profile") {
		t.Fatalf("profile absent from yaml must be refused: %v", err)
	}
	// yaml profile changed after the run
	write(t, eps, "- {unit: u1, path: /a, profile: \"db 70%: q\"}\n")
	run("add", ".")
	run("commit", "-qm", "profile")
	head = run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000,"profile":"db 70%: q"}]}`)
	if err := BenchFresh(d, res, eps); err != nil {
		t.Fatalf("matching profile: %v", err)
	}
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "profile") {
		t.Fatalf("mismatch must be refused: %v", err)
	}
}

func TestBenchFreshRequiresGateParameters(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1","runs":3,"duration_ns":8000000000,"concurrency":16,"warmup_ns":5000000000}]}`)
	if err := BenchFresh(d, res, eps); err == nil || !strings.Contains(err.Error(), "the gate needs") {
		t.Fatalf("non-gate parameters must be refused: %v", err)
	}
}

// Ticking the plan and the gate checklist after the run keeps the results
// fresh; any other change does not.
func TestBenchFreshTickingDocsKeepsResultsFresh(t *testing.T) {
	d, run, res, eps := newRepo(t)
	head := run("describe", "--always", "--dirty", "--abbrev=40")
	write(t, res, `{"commit":"`+head+`","endpoints":[{"unit":"u1",`+gateParams+`}]}`)
	write(t, filepath.Join(d, "docs/superpowers/plans/2026-12-06-m1-anonymous-read-only.md"), "- [x] done\n")
	write(t, filepath.Join(d, "parity/gates/M1.md"), "- [x] done\n")
	run("add", ".")
	run("commit", "-qm", "tick")
	if err := BenchFresh(d, res, eps); err != nil {
		t.Fatalf("ticked docs must keep the results fresh: %v", err)
	}
	write(t, filepath.Join(d, "parity/gates/M2.md"), "x\n")
	run("add", ".")
	run("commit", "-qm", "other")
	if err := BenchFresh(d, res, eps); err == nil {
		t.Fatal("another file must stale the results")
	}
}

const gateParams = `"runs":3,"duration_ns":10000000000,"concurrency":16,"warmup_ns":5000000000`

func TestBenchReplacedListsReRuns(t *testing.T) {
	f := filepath.Join(t.TempDir(), "r.json")
	write(t, f, `{"endpoints":[{"unit":"a","attempts":1},{"unit":"b","attempts":2,"replaced":[{"unit":"b","ref_p95_ns":2000000,"disgo_p95_ns":1000000,"note":"docker hiccup"}]}]}`)
	got, err := BenchReplaced(f)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "bench b measured 2 times") || !strings.Contains(got[0], "docker hiccup") {
		t.Fatalf("%q %v", got, err)
	}
}
