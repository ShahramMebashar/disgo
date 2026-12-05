package parity

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Evidence is what CI observed: it caps what a unit's status may claim.
type Evidence struct {
	Tested, Proven map[string]bool
	Markers        map[string][]string // unit id -> test identities (<import path>.<TestName>)
	CaseUnits      map[string][]string // unit id -> oracle case ids
	Failures       []string            // tests that failed in the go test run
}

var (
	markerRe = regexp.MustCompile(`^\s*//\s*parity:(.+?)\s*$`)
	testRe   = regexp.MustCompile(`^func (Test\w*)\(`)
	skipDirs = map[string]bool{"_reference": true, "node_modules": true, ".superpowers": true, ".git": true}
)

// ScanMarkers finds `// parity:<unit id>` comment lines (any number,
// consecutive) directly above `func TestXxx(` in *_test.go files.
func ScanMarkers(repoRoot string) (map[string][]string, error) {
	out := map[string][]string{}
	err := filepath.WalkDir(repoRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] && p != repoRoot {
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
		var pending []string
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimRight(line, "\r")
			if m := markerRe.FindStringSubmatch(line); m != nil {
				pending = append(pending, m[1])
				continue
			}
			if m := testRe.FindStringSubmatch(line); m != nil {
				for _, id := range pending {
					out[id] = append(out[id], pkg+"."+m[1])
				}
			}
			pending = nil
		}
		return nil
	})
	for _, v := range out {
		sort.Strings(v)
	}
	return out, err
}

type testEvent struct {
	Action, Package, Test string
}

func readTestResults(path string) (passed map[string]bool, failed []string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	passed = map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var e testEvent
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Test == "" {
			continue
		}
		switch e.Action {
		case "pass":
			passed[e.Package+"."+e.Test] = true
		case "fail":
			failed = append(failed, e.Package+"."+e.Test)
		}
	}
	sort.Strings(failed)
	return passed, failed, sc.Err()
}

type oracleCase struct {
	Case   string   `json:"case"`
	Units  []string `json:"units"`
	Expect string   `json:"expect"`
	Pass   bool     `json:"pass"`
}

// LoadEvidence combines markers, `go test -json` output and oracle results.
func LoadEvidence(repoRoot, testJSON, oracleJSON string) (Evidence, error) {
	ev := Evidence{Tested: map[string]bool{}, Proven: map[string]bool{}, CaseUnits: map[string][]string{}}
	var err error
	if ev.Markers, err = ScanMarkers(repoRoot); err != nil {
		return ev, err
	}
	passed, failed, err := readTestResults(testJSON)
	if err != nil {
		return ev, err
	}
	ev.Failures = failed
	for id, tests := range ev.Markers {
		for _, t := range tests {
			if passed[t] {
				ev.Tested[id] = true
			}
		}
	}
	b, err := os.ReadFile(oracleJSON)
	if err != nil {
		return ev, err
	}
	var cases []oracleCase
	if err := json.Unmarshal(b, &cases); err != nil {
		return ev, err
	}
	matchTotal, matchPassed := map[string]int{}, map[string]int{}
	for _, c := range cases {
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
	for id, n := range matchTotal {
		if n > 0 && n == matchPassed[id] && ev.Tested[id] {
			ev.Proven[id] = true
		}
	}
	return ev, nil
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
