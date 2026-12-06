package parity

import (
	"path/filepath"
	"strings"
	"testing"
)

func oneOpen(id string) []Milestone {
	return []Milestone{{ID: id, State: "open"}}
}

func assertProblem(t *testing.T, ps []Problem, id, msg string) {
	t.Helper()
	for _, p := range ps {
		if p.UnitID == id && strings.Contains(p.Msg, msg) {
			return
		}
	}
	t.Fatalf("want problem %q/%q in %v", id, msg, ps)
}

func TestCheckFailsOnUnknownMarkerAndCaseUnitIDs(t *testing.T) {
	ev := Evidence{Markers: map[string][]string{"route:GET /nope": {"app/x.TestA"}},
		CaseUnits: map[string][]string{"route:GET /typo": {"c1"}}}
	ps := Check(nil, oneOpen("M0a"), ev, t.TempDir())
	assertProblem(t, ps, "route:GET /nope", "unknown unit id")
	assertProblem(t, ps, "route:GET /typo", "unknown unit id")
}

func TestCheckFailsWhenFutureMilestoneHasWork(t *testing.T) {
	ms := []Milestone{{ID: "M0a", State: "open"}, {ID: "M1", State: "future"}}
	ps := Check([]Unit{{ID: "a", Milestone: "M1", Status: InProgress, Ticket: "#1"}}, ms, Evidence{}, t.TempDir())
	assertProblem(t, ps, "a", "milestone M1 is not open")
}

func TestCheckFailsInProgressWithoutTicket(t *testing.T) {
	ps := Check([]Unit{{ID: "a", Milestone: "M0a", Status: InProgress}}, oneOpen("M0a"), Evidence{}, t.TempDir())
	assertProblem(t, ps, "a", "in_progress requires ticket")
}

func TestCheckFailsDeferredWithoutReasonOrADR(t *testing.T) {
	ps := Check([]Unit{{ID: "a", Milestone: "M0a", Status: Deferred}}, oneOpen("M0a"), Evidence{}, t.TempDir())
	assertProblem(t, ps, "a", "deferred requires reason and adr")
}

func TestCheckFailsWhenOpenMilestonePlanMissing(t *testing.T) {
	ms := []Milestone{{ID: "M0a", State: "open", Plan: "docs/none.md"}}
	ps := Check(nil, ms, Evidence{}, t.TempDir())
	assertProblem(t, ps, "", "plan file missing")
}

func TestCheckPassesWhenClean(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "p.md"), "- [ ] x\n")
	ms := []Milestone{{ID: "M0a", State: "open", Plan: "p.md"}}
	us := []Unit{{ID: "a", Milestone: "M0a", Status: Ported, Disgo: "app/x"}}
	if ps := Check(us, ms, Evidence{Markers: map[string][]string{"a": {"app/x.T"}}}, d); len(ps) != 0 {
		t.Fatal(ps)
	}
}

func TestCheckFailsWhenOpenMilestoneHasNoPlan(t *testing.T) {
	ps := Check(nil, oneOpen("M0a"), Evidence{}, t.TempDir())
	assertProblem(t, ps, "", "plan file missing")
}

func TestCheckReportsOrphanMarkers(t *testing.T) {
	ps := Check(nil, oneOpen("M0a"), Evidence{Orphans: []string{"x/a_test.go:4"}}, t.TempDir())
	assertProblem(t, ps, "", "x/a_test.go:4")
}

func TestCheckFailsPortedWithoutDisgoPath(t *testing.T) {
	us := []Unit{{ID: "a", Kind: Route, Milestone: "M0a", Status: Ported}}
	assertProblem(t, Check(us, oneOpen("M0a"), Evidence{}, t.TempDir()), "a", "ported requires disgo")
	us[0].Disgo = "app/compat/x"
	for _, p := range Check(us, oneOpen("M0a"), Evidence{}, t.TempDir()) {
		if strings.Contains(p.Msg, "disgo") {
			t.Fatal(p)
		}
	}
}

func TestCheckFailsOnRuleMatchingNothing(t *testing.T) {
	ms := []Milestone{{ID: "M1", State: "open", Rules: []Rule{
		{Kind: Route, Match: "GET /latest"},
		{Kind: Route, Match: "GET /nothing-here"},
		{Kind: Action, Match: "GET /latest"}, // right glob, wrong kind
	}}}
	us := []Unit{{ID: "route:GET /latest", Kind: Route, Milestone: "M1", Status: Todo}}
	ps := Check(us, ms, Evidence{}, t.TempDir())
	assertProblem(t, ps, "", "milestone M1: rule route GET /nothing-here matches no unit")
	assertProblem(t, ps, "", "milestone M1: rule action GET /latest matches no unit")
	for _, p := range ps {
		if strings.Contains(p.Msg, "rule route GET /latest ") {
			t.Fatalf("matching rule reported: %v", p)
		}
	}
}
