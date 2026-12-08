package parity

import (
	"path/filepath"
	"strings"
	"testing"
)

// gateFixture builds a repo dir where every gate condition holds.
func gateFixture(t *testing.T) (string, []Unit, []Milestone, Evidence) {
	d := t.TempDir()
	write(t, filepath.Join(d, "plan.md"), "- [x] done\n")
	write(t, filepath.Join(d, "parity/gates/M0a.md"), "- [x] ok\n\nSigned-off-by: Jane Doe\n")
	ms := []Milestone{{ID: "M0a", State: "open", Plan: "plan.md"}, {ID: "M0b", State: "future"}}
	us := []Unit{{ID: "a", Kind: Route, Milestone: "M0a", Status: Ported, Disgo: "app/x"}}
	return d, us, ms, Evidence{Tested: set("a"), Proven: set("a")}
}

func TestGateRefusesWithUncheckedPlanBox(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	write(t, filepath.Join(d, "plan.md"), "- [x] a\n  - [ ] b\n")
	if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "unchecked") {
		t.Fatal(err)
	}
}

func TestGateRefusesUnprovenUnit(t *testing.T) {
	d, us, ms, _ := gateFixture(t)
	if _, _, err := Gate("M0a", us, ms, Evidence{Tested: set("a")}, d); err == nil || !strings.Contains(err.Error(), "unit a") {
		t.Fatal(err)
	}
}

func TestGateRefusesUnsignedRefactorChecklist(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	for _, body := range []string{"- [x] ok\n", "Signed-off-by:\n", "Signed-off-by:   \n"} {
		write(t, filepath.Join(d, "parity/gates/M0a.md"), body)
		if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "signed off") {
			t.Fatalf("%q: %v", body, err)
		}
	}
}

func TestGateRefusesFailedCI(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	ev.Failures = []string{"app/x.TestA"}
	if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "CI not green") {
		t.Fatal(err)
	}
}

func TestGateOpensNextMilestone(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	next, rep, err := Gate("M0a", us, ms, ev, d)
	if err != nil {
		t.Fatal(err)
	}
	if next[0].State != "gated" || next[1].State != "open" || ms[0].State != "open" {
		t.Fatalf("%+v / %+v", next, ms)
	}
	if !strings.Contains(rep, "M0a") {
		t.Fatal(rep)
	}
}

func TestGateRefusesDeferredWithoutReasonOrADR(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	us = append(us, Unit{ID: "b", Kind: Route, Milestone: "M0a", Status: Deferred})
	if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "reason and adr") {
		t.Fatal(err)
	}
}

func TestGateRefusesUncheckedGateChecklistItem(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	write(t, filepath.Join(d, "parity/gates/M0a.md"), "- [ ] x\n\nSigned-off-by: Jane\n")
	if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "unchecked") {
		t.Fatal(err)
	}
}

func TestGateRefusesMilestoneWithNoUnits(t *testing.T) {
	d, _, ms, ev := gateFixture(t)
	if _, _, err := Gate("M0a", nil, ms, ev, d); err == nil || !strings.Contains(err.Error(), "no units") {
		t.Fatal(err)
	}
}

func TestGateRefusesWhenCheckHasProblems(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	ev.CaseUnits = map[string][]string{"no-such-unit": {"c1"}}
	if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "no-such-unit") {
		t.Fatal(err)
	}
}

func TestGateAllowsZeroUnitToolingMilestone(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "plan.md"), "- [x] done\n")
	write(t, filepath.Join(d, "parity/gates/M0b.md"), "- [x] ok\n\nSigned-off-by: Jane Doe\n")
	ms := []Milestone{{ID: "M0b", State: "open", Plan: "plan.md", Tooling: true}, {ID: "M1", State: "future"}}
	if _, _, err := Gate("M0b", nil, ms, Evidence{}, d); err != nil {
		t.Fatal(err)
	}
}

func TestGateStillRefusesZeroUnitNonToolingMilestone(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "plan.md"), "- [x] done\n")
	write(t, filepath.Join(d, "parity/gates/M0b.md"), "- [x] ok\n\nSigned-off-by: Jane Doe\n")
	ms := []Milestone{{ID: "M0b", State: "open", Plan: "plan.md"}, {ID: "M1", State: "future"}}
	if _, _, err := Gate("M0b", nil, ms, Evidence{}, d); err == nil || !strings.Contains(err.Error(), "no units") {
		t.Fatal(err)
	}
}

func TestPlansIndexLinksPlansAndStates(t *testing.T) {
	got := PlansIndex([]Milestone{{ID: "M0a", State: "gated", Plan: "docs/superpowers/plans/p.md"}, {ID: "M1", State: "future"}})
	for _, want := range []string{"| M0a | [p.md](p.md) | gated |", "| M1 |  | future |"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

// In a git repository the gate reads the plan and the checklist as
// committed: an uncommitted sign-off or tick does not count.
func TestGateReadsCommittedChecklist(t *testing.T) {
	d, us, ms, ev := gateFixture(t)
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@example.com"}, {"config", "user.name", "t"}} {
		if _, err := git(d, args...); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(d, "parity/gates/M0a.md"), "- [x] ok\n\nSigned-off-by:\n")
	for _, args := range [][]string{{"add", "."}, {"commit", "-qm", "a"}} {
		if _, err := git(d, args...); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(d, "parity/gates/M0a.md"), "- [x] ok\n\nSigned-off-by: Jane Doe\n")
	if _, _, err := Gate("M0a", us, ms, ev, d); err == nil || !strings.Contains(err.Error(), "signed off") {
		t.Fatalf("an uncommitted sign-off was accepted: %v", err)
	}
	if _, err := git(d, "commit", "-qam", "sign"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Gate("M0a", us, ms, ev, d); err != nil {
		t.Fatalf("committed sign-off: %v", err)
	}
}
