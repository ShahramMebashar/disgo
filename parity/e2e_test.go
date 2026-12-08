package parity

import (
	"path/filepath"
	"strings"
	"testing"
)

func e2eReport(commit, tests string) string {
	return `{"commit":"` + commit + `","report":{"suites":[{"specs":[],"suites":[{"specs":[{"title":"boots","tests":[` + tests + `]}]}]}]}}`
}

func TestE2EFresh(t *testing.T) {
	d, run, _, _ := newRepo(t)
	head := run("rev-parse", "HEAD")
	f := filepath.Join(t.TempDir(), "e2e.json")
	both := `{"projectName":"ref","status":"expected"},{"projectName":"disgo","status":"expected"}`
	write(t, f, e2eReport(head, both))
	if s, err := E2EFresh(d, f); err != nil || s != "e2e passed: ref 1, disgo 1" {
		t.Fatalf("%q %v", s, err)
	}
	for name, c := range map[string]struct{ commit, tests, want string }{
		"failed":       {head, `{"projectName":"ref","status":"expected"},{"projectName":"disgo","status":"unexpected"}`, "[disgo] is unexpected"},
		"flaky":        {head, `{"projectName":"ref","status":"flaky"},{"projectName":"disgo","status":"expected"}`, "is flaky"},
		"one side":     {head, `{"projectName":"ref","status":"expected"}`, "disgo has no passing test"},
		"stale commit": {head + "-dirty", both, "dirty"},
	} {
		write(t, f, e2eReport(c.commit, c.tests))
		if _, err := E2EFresh(d, f); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
