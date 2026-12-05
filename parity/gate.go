package parity

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	uncheckedRe = regexp.MustCompile(`(?m)^\s*[-*] \[ \]`)
	signedRe    = regexp.MustCompile(`(?m)^\s*Signed-off-by:[ \t]*(\S.*)$`)
)

// Gate decides whether milestone id may close. On success it returns the
// next milestone list (id gated, its successor open) and the parity report
// for docs/parity/<id>.md. It touches no files.
func Gate(id string, us []Unit, ms []Milestone, ev Evidence, repoRoot string) (next []Milestone, report string, err error) {
	idx := -1
	for i, m := range ms {
		if m.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		return nil, "", fmt.Errorf("unknown milestone %q", id)
	}
	if ms[idx].State != "open" {
		return nil, "", fmt.Errorf("milestone %s is %s, not open", id, ms[idx].State)
	}
	var errs []error
	c := counts{}
	state := map[string]string{}
	for _, m := range ms {
		state[m.ID] = m.State
	}
	for _, u := range us {
		if u.Milestone != id {
			continue
		}
		c.add(u, ev)
		for _, p := range checkUnit(u, state) {
			errs = append(errs, errors.New(p.String()))
		}
		switch e := Effective(u, ev); e {
		case "proven", "deferred", "wontport":
		default:
			errs = append(errs, fmt.Errorf("unit %s is %s, want proven, deferred or wontport", u.ID, e))
		}
	}
	if c.total == 0 {
		errs = append(errs, fmt.Errorf("milestone %s has no units", id))
	}
	errs = append(errs, checkPlanBoxes(ms[idx], repoRoot)...)
	errs = append(errs, checkSignOff(id, repoRoot)...)
	for _, f := range ev.Failures {
		errs = append(errs, fmt.Errorf("CI not green: %s failed", f))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, "", err
	}
	next = append([]Milestone(nil), ms...)
	next[idx].State = "gated"
	if idx+1 < len(next) {
		next[idx+1].State = "open"
	}
	return next, gateReport(ms[idx], c), nil
}

func checkPlanBoxes(m Milestone, root string) []error {
	if m.Plan == "" {
		return []error{fmt.Errorf("milestone %s has no plan file", m.ID)}
	}
	b, err := os.ReadFile(filepath.Join(root, m.Plan))
	if err != nil {
		return []error{fmt.Errorf("plan file missing: %s", m.Plan)}
	}
	if n := len(uncheckedRe.FindAll(b, -1)); n > 0 {
		return []error{fmt.Errorf("plan %s has %d unchecked boxes", m.Plan, n)}
	}
	return nil
}

func checkSignOff(id, root string) []error {
	p := filepath.Join("parity", "gates", id+".md")
	b, err := os.ReadFile(filepath.Join(root, p))
	if err != nil {
		return []error{fmt.Errorf("refactor checklist missing: %s", p)}
	}
	if n := len(uncheckedRe.FindAll(b, -1)); n > 0 {
		return []error{fmt.Errorf("refactor checklist %s has %d unchecked items", p, n)}
	}
	if !signedRe.Match(b) {
		return []error{fmt.Errorf("refactor checklist %s is not signed off (Signed-off-by: needs a name)", p)}
	}
	return nil
}

func gateReport(m Milestone, c counts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: %s\n\nParity report at gate. Tag: `%s`.\n\n", m.ID, m.Title, m.Tag)
	b.WriteString("| " + tableHead)
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	fmt.Fprintf(&b, "| %d | %d | %d | %d | %d | %d | %d | %d |\n", c.total, c.todo, c.inProg, c.ported, c.tested, c.proven, c.deferred, c.upstream)
	b.WriteString("\n## Benchmarks\n\nNo benchmark numbers recorded; the benchmark harness arrives in M0b.\n")
	return b.String()
}

// PlansIndex renders docs/superpowers/plans/README.md from the milestones.
func PlansIndex(ms []Milestone) string {
	var b strings.Builder
	b.WriteString("# Plans\n\n| Milestone | Plan | State |\n|---|---|---|\n")
	for _, m := range ms {
		plan := ""
		if m.Plan != "" {
			plan = fmt.Sprintf("[%s](%s)", filepath.Base(m.Plan), filepath.Base(m.Plan))
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", m.ID, plan, m.State)
	}
	return b.String()
}
