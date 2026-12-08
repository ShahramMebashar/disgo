package parity

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"app/oracle/harness"
)

func set(ids ...string) map[string]bool {
	m := map[string]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanMarkersStackedAndSpaces(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n\n// parity:route:GET /srv/status\n// parity:action:forums#status\nfunc TestA(t *testing.T) {}\n\n// parity:model:Foo\n\nfunc TestNotAdjacent(t *testing.T) {}\n")
	write(t, filepath.Join(d, "_reference/b_test.go"), "// parity:model:Skipped\nfunc TestB(t *testing.T) {}\n")
	got, err := ScanMarkers(d)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"route:GET /srv/status": {"app/x.TestA"},
		"action:forums#status":  {"app/x.TestA"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func writeCase(t *testing.T, d, id, units, expect string) {
	t.Helper()
	write(t, filepath.Join(d, "corpus", id+".yaml"), "id: "+id+"\nunits: ["+units+"]\nexpect: "+expect+"\nrequest: {method: GET, path: /x}\ncompare: {status: true}\n")
}

func TestLoadEvidenceRejectsResultsNotMatchingCorpus(t *testing.T) {
	cases := map[string]struct{ results, want string }{
		"extra case":   {`[{"case":"c1","units":["u1"],"expect":"match","pass":true},{"case":"stale","units":["u1"],"expect":"match","pass":true}]`, "unknown case stale"},
		"missing case": {`[{"case":"c1","units":["u1"],"expect":"match","pass":true}]`, "missing case c2"},
		"units differ": {`[{"case":"c1","units":["u1","u9"],"expect":"match","pass":true},{"case":"c2","units":["u1"],"expect":"match","pass":true}]`, "case c1 units"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			write(t, filepath.Join(d, "x/a_test.go"), "package x\n// parity:u1\nfunc TestA(t *testing.T) {}\n")
			write(t, filepath.Join(d, "t.json"), `{"Action":"pass","Package":"app/x","Test":"TestA"}
{"Action":"pass","Package":"app/x"}
`)
			write(t, filepath.Join(d, "o.json"), stamped(tc.results))
			writeCase(t, d, "c1", "u1", "match")
			writeCase(t, d, "c2", "u1", "match")
			ev, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"), filepath.Join(d, "corpus"))
			if err != nil {
				t.Fatal(err)
			}
			if ev.Proven["u1"] || len(ev.Failures) != 1 || !strings.Contains(ev.Failures[0], "oracle results do not match corpus") || !strings.Contains(ev.Failures[0], tc.want) {
				t.Fatalf("proven %v failures %v", ev.Proven, ev.Failures)
			}
		})
	}
}

func TestLoadEvidenceNegativeControlsNeverProve(t *testing.T) {
	d := t.TempDir()
	for _, c := range [][3]string{{"c1", "u1", "match"}, {"c2", "u2", "match"}, {"c3", "u2", "match"}, {"c4", "u3", "match"}, {"neg", "u4", "mismatch"}} {
		writeCase(t, d, c[0], c[1], c[2])
	}
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n// parity:u1\nfunc TestA(t *testing.T) {}\n// parity:u2\nfunc TestB(t *testing.T) {}\n// parity:u3\nfunc TestC(t *testing.T) {}\n")
	write(t, filepath.Join(d, "t.json"), `{"Action":"pass","Package":"app/x","Test":"TestA"}
{"Action":"pass","Package":"app/x","Test":"TestB"}
{"Action":"fail","Package":"app/x","Test":"TestC"}
{"Action":"pass","Package":"app/x"}
not json
`)
	write(t, filepath.Join(d, "o.json"), stamped(`[
{"case":"c1","units":["u1"],"expect":"match","pass":true},
{"case":"c2","units":["u2"],"expect":"match","pass":true},
{"case":"c3","units":["u2"],"expect":"match","pass":false},
{"case":"c4","units":["u3"],"expect":"match","pass":true},
{"case":"neg","units":["u4"],"expect":"mismatch","pass":true}]`))
	ev, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"), filepath.Join(d, "corpus"))
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Tested["u1"] || !ev.Tested["u2"] || ev.Tested["u3"] {
		t.Fatalf("tested %v", ev.Tested)
	}
	if !ev.Proven["u1"] || ev.Proven["u2"] || ev.Proven["u3"] || ev.Proven["u4"] {
		t.Fatalf("proven %v", ev.Proven)
	}
	if len(ev.Failures) != 2 || len(ev.CaseUnits["u4"]) != 1 {
		t.Fatalf("%+v", ev)
	}
}

func TestEffectiveCapsClaimByEvidence(t *testing.T) {
	u := Unit{ID: "a", Status: Ported}
	if got := Effective(u, Evidence{}); got != "ported (untested)" {
		t.Fatal(got)
	}
	if got := Effective(u, Evidence{Tested: set("a")}); got != "tested" {
		t.Fatal(got)
	}
	if got := Effective(u, Evidence{Tested: set("a"), Proven: set("a")}); got != "proven" {
		t.Fatal(got)
	}
	if got := Effective(Unit{ID: "a", Status: Deferred}, Evidence{Tested: set("a")}); got != "deferred" {
		t.Fatal(got)
	}
	if got := Effective(Unit{ID: "a", Status: Todo}, Evidence{Tested: set("a")}); got != "todo" {
		t.Fatal(got)
	}
}

// stamped wraps oracle results as cmd/diffcheck writes them.
func stamped(results string) string {
	return `{"commit":"x","corpus_sha256":"y","results":` + results + `}`
}

func emptyCorpus(t *testing.T, d string) string {
	t.Helper()
	c := filepath.Join(d, "corpus")
	if err := os.MkdirAll(c, 0o755); err != nil {
		t.Fatal(err)
	}
	return c
}

func loadFix(t *testing.T, testJSON, oracle string) Evidence {
	t.Helper()
	d := t.TempDir()
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n// parity:u1\nfunc TestA(t *testing.T) {}\n")
	write(t, filepath.Join(d, "t.json"), testJSON)
	write(t, filepath.Join(d, "o.json"), stamped(oracle))
	ev, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"), emptyCorpus(t, d))
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

const passA = `{"Action":"pass","Package":"app/x","Test":"TestA"}` + "\n"

func TestPackageLevelFailureIsRecordedAndDropsTested(t *testing.T) {
	ev := loadFix(t, passA+`{"Action":"fail","Package":"app/x"}`+"\n"+`{"Action":"pass","Package":"app/y"}`+"\n", `[]`)
	if len(ev.Failures) == 0 || ev.Tested["u1"] {
		t.Fatalf("%+v", ev)
	}
}

func TestTestJSONWithoutPackagePassIsRejected(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "t.json"), "")
	write(t, filepath.Join(d, "o.json"), stamped("[]"))
	if _, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"), emptyCorpus(t, d)); err == nil {
		t.Fatal("want error")
	}
}

func TestFailingNegativeControlWithholdsAllProven(t *testing.T) {
	ev := loadFix(t, passA+`{"Action":"pass","Package":"app/x"}`+"\n",
		`[{"case":"c1","units":["u1"],"expect":"match","pass":true},{"case":"neg","units":["u9"],"expect":"mismatch","pass":false}]`)
	if len(ev.Proven) != 0 || len(ev.Failures) == 0 || !strings.Contains(strings.Join(ev.Failures, ","), "neg") {
		t.Fatalf("%+v", ev)
	}
}

func TestFailingMatchCaseIsAFailure(t *testing.T) {
	ev := loadFix(t, passA+`{"Action":"pass","Package":"app/x"}`+"\n",
		`[{"case":"bad","units":["u1"],"expect":"match","pass":false}]`)
	if !strings.Contains(strings.Join(ev.Failures, ","), "bad") {
		t.Fatalf("%+v", ev)
	}
}

func TestScanMarkersTrimsSkipsDirsAndReportsOrphans(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n//parity:  u1\nfunc TestA(t *testing.T) {}\n// parity:lonely\n\nvar z = 1\n")
	write(t, filepath.Join(d, "x/testdata/b_test.go"), "// parity:td\nfunc TestB(t *testing.T) {}\n")
	write(t, filepath.Join(d, ".hidden/c_test.go"), "// parity:h\nfunc TestC(t *testing.T) {}\n")
	write(t, filepath.Join(d, "_x/c_test.go"), "// parity:h\nfunc TestC(t *testing.T) {}\n")
	m, err := ScanMarkers(d)
	if err != nil || len(m) != 1 || m["u1"] == nil {
		t.Fatalf("%v %v", m, err)
	}
	o, err := ScanOrphans(d)
	if err != nil || len(o) != 1 || !strings.Contains(o[0], "x/a_test.go:4") {
		t.Fatalf("%v %v", o, err)
	}
}

func TestAllSkippedSubtestsDoNotCountAsTested(t *testing.T) {
	ev := loadFix(t, `{"Action":"skip","Package":"app/x","Test":"TestA/a"}`+"\n"+
		`{"Action":"skip","Package":"app/x","Test":"TestA/b"}`+"\n"+
		`{"Action":"pass","Package":"app/x","Test":"TestA"}`+"\n"+
		`{"Action":"pass","Package":"app/x"}`+"\n", `[]`)
	if ev.Tested["u1"] {
		t.Fatalf("%+v", ev)
	}
}

func TestParentWithPassingSubtestCountsAsTested(t *testing.T) {
	ev := loadFix(t, `{"Action":"pass","Package":"app/x","Test":"TestA/a"}`+"\n"+
		`{"Action":"skip","Package":"app/x","Test":"TestA/b"}`+"\n"+
		`{"Action":"pass","Package":"app/x","Test":"TestA"}`+"\n"+
		`{"Action":"pass","Package":"app/x"}`+"\n", `[]`)
	if !ev.Tested["u1"] {
		t.Fatalf("%+v", ev)
	}
}

func TestBenchFailureBlocksGate(t *testing.T) {
	ev := Evidence{}
	ev.AddBench([]BenchResult{
		{Unit: "route:GET /srv/status", RefP95: 10e6, DisgoP95: 20e6, Pass: false},
		{Unit: "route:GET /ok", RefP95: 10e6, DisgoP95: 5e6, Profile: "db 70%: query", Pass: true},
		{Unit: "route:GET /noprofile", RefP95: 10e6, DisgoP95: 5e6},
	})
	ev2 := Evidence{}
	ev2.AddBench([]BenchResult{{Unit: "route:GET /x", RefP95: 10e6, DisgoP95: 1e6, Pass: false}, {Unit: "route:GET /y", Note: "boom", Pass: true}})
	if len(ev2.Failures) != 1 || !strings.Contains(ev2.Failures[0], "route:GET /y") {
		t.Fatalf("pass must be recomputed from p95 (unmeasured fails, stored flag ignored): %v", ev2.Failures)
	}
	if len(ev.Failures) != 2 || !strings.Contains(ev.Failures[0], "bench route:GET /srv/status: disgo p95 20ms > ref p95 10ms") ||
		!strings.Contains(ev.Failures[1], "no profile") {
		t.Fatalf("failures: %v", ev.Failures)
	}
}

func TestBenchUnknownUnitIsCheckProblem(t *testing.T) {
	ev := Evidence{}
	ev.AddBench([]BenchResult{{Unit: "route:GET /nope", Pass: true}})
	ps := Check(nil, oneOpen("M0a"), ev, t.TempDir())
	assertProblem(t, ps, "route:GET /nope", "unknown unit id")
}

func TestAddBenchFileReadsResultsAndRejectsMissing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bench.json")
	write(t, p, `{"endpoints":[{"unit":"u","ref_p95_ns":1000,"disgo_p95_ns":5000}]}`)
	var ev Evidence
	if err := ev.AddBenchFile(p); err != nil {
		t.Fatal(err)
	}
	if len(ev.BenchUnits) != 1 || len(ev.Failures) != 1 {
		t.Fatalf("%+v", ev)
	}
	if err := ev.AddBenchFile(filepath.Join(t.TempDir(), "none.json")); err == nil {
		t.Fatal("missing file must error")
	}
}

func TestOracleResultsMustBeStamped(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "t.json"), passA+`{"Action":"pass","Package":"app/x"}`+"\n")
	write(t, filepath.Join(d, "o.json"), "[]")
	if _, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"), emptyCorpus(t, d)); err == nil {
		t.Fatal("an unstamped results array must be refused")
	}
}

func TestOracleResultsNeedANegativeControl(t *testing.T) {
	d := t.TempDir()
	writeCase(t, d, "c1", "u1", "match")
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n// parity:u1\nfunc TestA(t *testing.T) {}\n")
	write(t, filepath.Join(d, "t.json"), passA+`{"Action":"pass","Package":"app/x"}`+"\n")
	write(t, filepath.Join(d, "o.json"), stamped(`[{"case":"c1","units":["u1"],"expect":"match","pass":true}]`))
	ev, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"), filepath.Join(d, "corpus"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ev.Proven) != 0 || !strings.Contains(strings.Join(ev.Failures, ","), "no negative control") {
		t.Fatalf("%+v", ev)
	}
}

// The test and oracle stamps must stand for HEAD and the oracle the corpus
// as it is now.
func TestEvidenceStale(t *testing.T) {
	d, run, _, _ := newRepo(t)
	corpus := filepath.Join(d, "oracle/corpus")
	write(t, filepath.Join(corpus, "a.yaml"), "id: a\n")
	run("add", ".")
	run("commit", "-qm", "corpus")
	head := run("rev-parse", "HEAD")
	sum, _ := harness.CorpusSHA256(corpus)
	ev := Evidence{TestCommit: head, OracleCommit: head, OracleCorpus: sum}
	if ps, err := ev.Stale(d, corpus); err != nil || len(ps) != 0 {
		t.Fatalf("fresh evidence: %v %v", ps, err)
	}
	ev.TestCommit = ""
	ev.OracleCorpus = "other"
	ps, _ := ev.Stale(d, corpus)
	if len(ps) != 2 || !strings.Contains(ps[0], "test") || !strings.Contains(ps[1], "corpus") {
		t.Fatalf("stale evidence: %v", ps)
	}
}

func TestTestJSONStampIsRead(t *testing.T) {
	ev := loadFix(t, `{"Action":"stamp","Output":"abc"}`+"\n"+passA+`{"Action":"pass","Package":"app/x"}`+"\n", `[]`)
	if ev.TestCommit != "abc" || ev.OracleCommit != "x" || ev.OracleCorpus != "y" {
		t.Fatalf("%+v", ev)
	}
}
