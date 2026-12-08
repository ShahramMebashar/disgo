package parity

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"app/oracle/bench"
	"app/oracle/harness"
)

// Evidence is what CI observed: it caps what a unit's status may claim.
type Evidence struct {
	Tested, Proven map[string]bool
	Markers        map[string][]string // unit id -> test identities (<import path>.<TestName>)
	CaseUnits      map[string][]string // unit id -> oracle case ids
	Failures       []string            // tests that failed in the go test run
	Orphans        []string            // file:line of parity markers not attached to a Test func
	BenchUnits     []string            // unit ids of benchmarked endpoints (empty without -bench-json)
	// Stamps are the commits the test and oracle results stand for, and
	// the corpus fingerprint the oracle ran (see Stale).
	TestCommit, OracleCommit, OracleCorpus string
}

// Stale lists why the test and oracle evidence cannot stand for HEAD at
// root (StampStale) or the corpus in corpusDir.
func (ev Evidence) Stale(root, corpusDir string) ([]string, error) {
	var out []string
	for _, s := range [][2]string{{"test", ev.TestCommit}, {"oracle", ev.OracleCommit}} {
		ps, err := StampStale(root, s[0], s[1])
		if err != nil {
			return nil, err
		}
		out = append(out, ps...)
	}
	sum, err := harness.CorpusSHA256(corpusDir)
	if err != nil {
		return nil, err
	}
	if ev.OracleCorpus != sum {
		out = append(out, fmt.Sprintf("oracle results ran corpus %q, %s is %q now: rerun `make ci-oracle`", ev.OracleCorpus, corpusDir, sum))
	}
	return out, nil
}

// BenchResult is one endpoint's benchmark outcome.
type BenchResult = bench.EndpointResult

// AddBench records benchmarked units and turns each failed endpoint into a failure.
func (ev *Evidence) AddBench(rs []BenchResult) {
	for _, r := range rs {
		ev.BenchUnits = append(ev.BenchUnits, r.Unit)
		if !r.Gate() {
			msg := fmt.Sprintf("bench %s: disgo p95 %v > ref p95 %v", r.Unit, r.DisgoP95, r.RefP95)
			if r.RefP95 > 0 && r.DisgoP95 > 0 && bench.Passes(r.RefP95, r.DisgoP95) {
				msg = fmt.Sprintf("bench %s: disgo p95 %v vs ref p95 %v is %.1fx, below the 10x target and the endpoint has no profile in bench/endpoints.yaml", r.Unit, r.DisgoP95, r.RefP95, bench.Speedup(r.RefP95, r.DisgoP95))
			} else if r.RefP95 > 0 && r.DisgoP95 > 0 {
				msg += " (2x floor missed)"
			}
			if r.Note != "" {
				msg += " (" + r.Note + ")"
			}
			ev.Failures = append(ev.Failures, msg)
		}
	}
}

// AddBenchFile reads a bench results file and applies AddBench.
func (ev *Evidence) AddBenchFile(path string) error {
	r, err := bench.LoadResults(path)
	if err != nil {
		return err
	}
	ev.AddBench(r.Endpoints)
	return nil
}

var (
	markerRe = regexp.MustCompile(`^\s*//\s*parity:\s*(.+?)\s*$`)
	testRe   = regexp.MustCompile(`^func (Test\w*)\(`)
	skipDirs = map[string]bool{"_reference": true, "node_modules": true, ".superpowers": true, ".git": true}
)

// ScanMarkers finds `// parity:<unit id>` comment lines (any number,
// consecutive) directly above `func TestXxx(` in *_test.go files.
func ScanMarkers(repoRoot string) (map[string][]string, error) {
	m, _, err := scan(repoRoot)
	return m, err
}

// ScanOrphans lists file:line of parity markers not attached to a Test func.
func ScanOrphans(repoRoot string) ([]string, error) {
	_, o, err := scan(repoRoot)
	return o, err
}

func skipDir(name string) bool {
	return skipDirs[name] || name == "testdata" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")
}

func scan(repoRoot string) (map[string][]string, []string, error) {
	out := map[string][]string{}
	var orphans []string
	err := filepath.WalkDir(repoRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != repoRoot && skipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(repoRoot, filepath.Dir(p))
		if err != nil {
			return err
		}
		pkg := "app"
		if rel != "." {
			pkg = "app/" + filepath.ToSlash(rel)
		}
		file, _ := filepath.Rel(repoRoot, p)
		var pending []string
		var pendingAt []int
		flush := func() {
			for _, n := range pendingAt {
				orphans = append(orphans, fmt.Sprintf("%s:%d", filepath.ToSlash(file), n))
			}
			pending, pendingAt = nil, nil
		}
		for i, line := range strings.Split(string(b), "\n") {
			line = strings.TrimRight(line, "\r")
			if m := markerRe.FindStringSubmatch(line); m != nil {
				pending = append(pending, m[1])
				pendingAt = append(pendingAt, i+1)
				continue
			}
			if m := testRe.FindStringSubmatch(line); m != nil {
				for _, id := range pending {
					out[id] = append(out[id], pkg+"."+m[1])
				}
				pending, pendingAt = nil, nil
				continue
			}
			flush()
		}
		flush()
		return nil
	})
	for _, v := range out {
		sort.Strings(v)
	}
	sort.Strings(orphans)
	return out, orphans, err
}

type testEvent struct {
	Action, Package, Test, Output string
}

// StampAction is the Action of the event `parity test` writes first in
// test.json: its Output is the commit the run stands for (TreeCommit).
const StampAction = "stamp"

type testResults struct {
	stamp   string
	passed  map[string]bool
	failed  []string
	badPkgs map[string]bool
	pkgPass int
}

func readTestResults(path string) (testResults, error) {
	r := testResults{passed: map[string]bool{}, badPkgs: map[string]bool{}}
	f, err := os.Open(path)
	if err != nil {
		return r, err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	hasSub, subPassed := map[string]bool{}, map[string]bool{}
	for sc.Scan() {
		var e testEvent
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		noteSubtest(e, hasSub, subPassed)
		r.add(e)
	}
	for id := range r.passed {
		if hasSub[id] && !subPassed[id] {
			delete(r.passed, id)
		}
	}
	sort.Strings(r.failed)
	return r, sc.Err()
}

// add records one go test -json event (or the stamp).
func (r *testResults) add(e testEvent) {
	switch {
	case e.Action == StampAction:
		r.stamp = e.Output
	case e.Test == "" && e.Action == "pass" && e.Package != "":
		r.pkgPass++
	case e.Test == "" && e.Action == "fail" && e.Package != "":
		r.badPkgs[e.Package] = true
		r.failed = append(r.failed, e.Package+" (package failed)")
	case e.Action == "pass":
		r.passed[e.Package+"."+e.Test] = true
	case e.Action == "fail":
		r.failed = append(r.failed, e.Package+"."+e.Test)
	}
}

type oracleCase struct {
	Case   string   `json:"case"`
	Units  []string `json:"units"`
	Expect string   `json:"expect"`
	Pass   bool     `json:"pass"`
}

// LoadEvidence combines markers, `go test -json` output and oracle results.
// The oracle results must cover exactly the cases of the corpus in corpusDir,
// with the same units; otherwise no oracle evidence is accepted and a
// failure is recorded.
func LoadEvidence(repoRoot, testJSON, oracleJSON, corpusDir string) (Evidence, error) {
	ev := Evidence{Tested: map[string]bool{}, Proven: map[string]bool{}, CaseUnits: map[string][]string{}}
	var err error
	if ev.Markers, err = ScanMarkers(repoRoot); err != nil {
		return ev, err
	}
	if ev.Orphans, err = ScanOrphans(repoRoot); err != nil {
		return ev, err
	}
	tr, err := readTestResults(testJSON)
	if err != nil {
		return ev, err
	}
	if tr.pkgPass == 0 {
		return ev, fmt.Errorf("%s: no passing package events; empty or wrong go test -json file", testJSON)
	}
	ev.Failures, ev.TestCommit = tr.failed, tr.stamp
	for id, tests := range ev.Markers {
		for _, t := range tests {
			if tr.passed[t] && !tr.badPkgs[strings.TrimSuffix(t, t[strings.LastIndex(t, "."):])] {
				ev.Tested[id] = true
			}
		}
	}
	b, err := os.ReadFile(oracleJSON)
	if err != nil {
		return ev, err
	}
	var file struct {
		Commit       string       `json:"commit"`
		CorpusSHA256 string       `json:"corpus_sha256"`
		Results      []oracleCase `json:"results"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		return ev, fmt.Errorf("%s: %w (want cmd/diffcheck's stamped results)", oracleJSON, err)
	}
	cases := file.Results
	ev.OracleCommit, ev.OracleCorpus = file.Commit, file.CorpusSHA256
	corpus, err := harness.LoadCorpus(corpusDir)
	if err != nil {
		return ev, err
	}
	if diffs := corpusMismatch(cases, corpus); len(diffs) > 0 {
		ev.Failures = append(ev.Failures, "oracle results do not match corpus: "+strings.Join(diffs, "; "))
		return ev, nil
	}
	applyOracle(&ev, cases)
	return ev, nil
}

// corpusMismatch lists every way results differ from the corpus cases.
func corpusMismatch(results []oracleCase, corpus []harness.Case) []string {
	want := map[string][]string{}
	for _, c := range corpus {
		want[c.ID] = c.Units
	}
	var out []string
	got := map[string]bool{}
	for _, r := range results {
		got[r.Case] = true
		w, ok := want[r.Case]
		switch {
		case !ok:
			out = append(out, "unknown case "+r.Case)
		case !sameSet(w, r.Units):
			out = append(out, fmt.Sprintf("case %s units %v, corpus has %v", r.Case, r.Units, w))
		}
	}
	for id := range want {
		if !got[id] {
			out = append(out, "missing case "+id)
		}
	}
	sort.Strings(out)
	return out
}

func sameSet(a, b []string) bool {
	x, y := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	return strings.Join(x, "\x00") == strings.Join(y, "\x00")
}

// applyOracle records oracle failures and which units are proven by passing match cases.
func applyOracle(ev *Evidence, cases []oracleCase) {
	matchTotal, matchPassed := map[string]int{}, map[string]int{}
	negFailed := false
	for _, c := range cases {
		if c.Expect != "match" && !c.Pass {
			negFailed = true
			ev.Failures = append(ev.Failures, "oracle negative control "+c.Case+" failed")
		}
		if c.Expect == "match" && !c.Pass {
			ev.Failures = append(ev.Failures, "oracle case "+c.Case+" failed")
		}
		for _, id := range c.Units {
			ev.CaseUnits[id] = append(ev.CaseUnits[id], c.Case)
			if c.Expect != "match" {
				continue
			}
			matchTotal[id]++
			if c.Pass {
				matchPassed[id]++
			}
		}
	}
	if !hasNegative(cases) {
		ev.Failures = append(ev.Failures, "oracle results have no negative control (an expect: mismatch case)")
		return
	}
	if negFailed {
		return
	}
	for id, n := range matchTotal {
		if n > 0 && n == matchPassed[id] && ev.Tested[id] {
			ev.Proven[id] = true
		}
	}
}

func hasNegative(cases []oracleCase) bool {
	for _, c := range cases {
		if c.Expect == "mismatch" {
			return true
		}
	}
	return false
}

// Effective caps a unit's claimed status by the evidence.
func Effective(u Unit, ev Evidence) string {
	switch u.Status {
	case Deferred, WontPort, ChangedUpstream, RemovedUpstream:
		return string(u.Status)
	case Ported:
		switch {
		case ev.Proven[u.ID] && ev.Tested[u.ID]:
			return "proven"
		case ev.Tested[u.ID]:
			return "tested"
		}
		return "ported (untested)"
	}
	return string(u.Status)
}

// noteSubtest records, for each ancestor of a subtest event, that it has
// subtests and whether one of them passed.
func noteSubtest(e testEvent, hasSub, subPassed map[string]bool) {
	for i, c := range e.Test {
		if c != '/' {
			continue
		}
		anc := e.Package + "." + e.Test[:i]
		hasSub[anc] = true
		if e.Action == "pass" {
			subPassed[anc] = true
		}
	}
}
