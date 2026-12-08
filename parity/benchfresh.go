package parity

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"

	"app/oracle/bench"

	"gopkg.in/yaml.v3"
)

var (
	shaRe      = regexp.MustCompile(`^[0-9a-f]{40}$`)
	describeRe = regexp.MustCompile(`^.+-g([0-9a-f]{40})$`)
)

// evidenceOnly are paths a commit may touch after the bench run without
// making the results stale: the bench report the run itself generated.
// The milestone plan and gate checklist are docs the maintainer ticks after
// the run; ticking them does not change the code under test (ruling of
// 2026-12-08). The gate still requires every box ticked and the signature.
var evidenceOnly = []string{"docs/parity/bench-*.md", "docs/superpowers/plans/2026-12-06-m1-anonymous-read-only.md", "parity/gates/M1.md"}

// BenchCommitSHA parses a stamp commit: TreeCommit output (`git describe --long --always --abbrev=40`, optionally "-dirty").
func BenchCommitSHA(desc string) (sha string, dirty bool, err error) {
	s, dirty := strings.CutSuffix(desc, "-dirty")
	if shaRe.MatchString(s) {
		return s, dirty, nil
	}
	if m := describeRe.FindStringSubmatch(s); m != nil {
		return m[1], dirty, nil
	}
	return "", false, fmt.Errorf("bench commit %q is not `git describe --long --always --abbrev=40` output", desc)
}

// BenchStale lists why bench results cannot back a gate at head: dirty or
// unparseable commit, a commit other than head (unless every file changed
// since, listed in changed, is an evidence-only path), or a unit in want
// (bench/endpoints.yaml) missing from got.
func BenchStale(commit, head string, changed, got, want []string) []string {
	ps := commitProblems("bench", commit, head, changed)
	have := map[string]bool{}
	for _, u := range got {
		have[u] = true
	}
	for _, u := range want {
		if !have[u] {
			ps = append(ps, fmt.Sprintf("bench results miss endpoint %s from bench/endpoints.yaml", u))
		}
	}
	return ps
}

func isEvidenceOnly(f string) bool {
	for _, p := range evidenceOnly {
		if ok, _ := path.Match(p, f); ok {
			return true
		}
	}
	return false
}

// EvidenceOnly are the path patterns a change to which never stales bench
// results; cmd/bench does not count them as making the tree dirty either.
func EvidenceOnly() []string { return append([]string(nil), evidenceOnly...) }

// LoadBenchUnits returns the unit ids of the benchmarked endpoints file.
func LoadBenchUnits(file string) ([]string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var eps []struct {
		Unit string `yaml:"unit"`
	}
	if err := yaml.Unmarshal(b, &eps); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	us := make([]string, 0, len(eps))
	for _, e := range eps {
		us = append(us, e.Unit)
	}
	return us, nil
}

// LoadBenchProfiles returns the trimmed profile of each endpoint in the file, by unit.
func LoadBenchProfiles(file string) (map[string]string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var eps []struct {
		Unit    string `yaml:"unit"`
		Profile string `yaml:"profile"`
	}
	if err := yaml.Unmarshal(b, &eps); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	m := make(map[string]string, len(eps))
	for _, e := range eps {
		m[e.Unit] = strings.TrimSpace(e.Profile)
	}
	return m, nil
}

// BenchFresh errors unless the bench results file backs a gate at the HEAD of
// the git repository at root (see BenchStale); endpoints is bench/endpoints.yaml.
func BenchFresh(root, resultsFile, endpoints string) error {
	res, err := bench.LoadResults(resultsFile)
	if err != nil {
		return err
	}
	if err := refuseMode(res, resultsFile); err != nil {
		return err
	}
	want, err := LoadBenchUnits(endpoints)
	if err != nil {
		return err
	}
	if err := checkProfiles(res.Endpoints, resultsFile, endpoints); err != nil {
		return err
	}
	if us, err := UntrackedGoFiles(root); err != nil {
		return err
	} else if len(us) > 0 {
		return fmt.Errorf("stale bench evidence %s: untracked Go files change the code under test (`git describe --dirty` misses them): %s", resultsFile, strings.Join(us, ", "))
	}
	head, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	var changed []string
	if sha, _, err := BenchCommitSHA(res.Commit); err == nil && sha != head {
		out, err := git(root, "diff", "--name-only", "--no-renames", sha, head)
		if err != nil {
			return fmt.Errorf("bench commit %s: %w", sha, err)
		}
		changed = strings.Fields(out)
	}
	got := make([]string, 0, len(res.Endpoints))
	for _, e := range res.Endpoints {
		got = append(got, e.Unit)
	}
	if ps := BenchStale(res.Commit, head, changed, got, want); len(ps) > 0 {
		return fmt.Errorf("stale bench evidence %s:\n  %s", resultsFile, strings.Join(ps, "\n  "))
	}
	return nil
}

// refuseMode refuses results of a mode that never backs a gate.
func refuseMode(res bench.Results, resultsFile string) error {
	if res.Quick {
		return fmt.Errorf("bench evidence %s is from quick mode (-quick), which never backs a gate: rerun `make bench`", resultsFile)
	}
	if res.Native {
		return fmt.Errorf("bench evidence %s is from native mode (biased), which never backs a gate: rerun `make bench`", resultsFile)
	}
	if res.DBTime {
		return fmt.Errorf("bench evidence %s is a DB-time profiling run (-db-time, the test build), which never backs a gate: rerun `make bench`", resultsFile)
	}
	if res.PortForward {
		return fmt.Errorf("bench evidence %s is from the port-forward diagnostic (-via-port-forward), which never backs a gate: rerun `make bench`", resultsFile)
	}
	for _, e := range res.Endpoints {
		if e.Params != bench.GateParams {
			return fmt.Errorf("bench evidence %s measured %s with %s; the gate needs %s: rerun `make bench`", resultsFile, e.Unit, e.Params, bench.GateParams)
		}
	}
	return nil
}

// checkProfiles refuses results whose profiles differ from the yaml's.
func checkProfiles(eps []bench.EndpointResult, resultsFile, endpoints string) error {
	profiles, err := LoadBenchProfiles(endpoints)
	if err != nil {
		return err
	}
	for _, e := range eps {
		if want, ok := profiles[e.Unit]; ok && strings.TrimSpace(e.Profile) != want {
			return fmt.Errorf("stale bench evidence %s: profile of %s (%q) differs from bench/endpoints.yaml (%q): rerun `make bench`", resultsFile, e.Unit, e.Profile, want)
		}
	}
	return nil
}

// UntrackedGoFiles lists untracked, non-ignored .go files under root: they
// are code under test that `git describe --dirty` does not see.
func UntrackedGoFiles(root string) ([]string, error) {
	out, err := git(root, "ls-files", "--others", "--exclude-standard", "--", "*.go")
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// BenchReplaced lists, for the gate's output, every endpoint measured more
// than once into the results file and what each replaced run measured:
// a re-run is never hidden behind the result that was kept.
func BenchReplaced(resultsFile string) ([]string, error) {
	res, err := bench.LoadResults(resultsFile)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range res.Endpoints {
		if e.Attempts <= 1 && len(e.Replaced) == 0 {
			continue
		}
		var old []string
		for _, r := range e.Replaced {
			old = append(old, fmt.Sprintf("%v vs %v (%s)", r.RefP95, r.DisgoP95, r.Note))
		}
		out = append(out, fmt.Sprintf("bench %s measured %d times; replaced: %s", e.Unit, e.Attempts, strings.Join(old, "; ")))
	}
	return out, nil
}
