package parity

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Problem is one contradiction found by Check.
type Problem struct{ UnitID, Msg string }

// String formats the problem for display.
func (p Problem) String() string {
	if p.UnitID == "" {
		return p.Msg
	}
	return p.UnitID + ": " + p.Msg
}

// Check reports every contradiction between claims, evidence and sequencing.
func Check(us []Unit, ms []Milestone, ev Evidence, repoRoot string) []Problem {
	var ps []Problem
	known := map[string]bool{}
	for _, u := range us {
		known[u.ID] = true
	}
	for _, id := range sortedKeys(ev.Markers) {
		if !known[id] {
			ps = append(ps, Problem{id, "unknown unit id in parity marker of " + joinNames(ev.Markers[id])})
		}
	}
	for _, id := range sortedKeys(ev.CaseUnits) {
		if !known[id] {
			ps = append(ps, Problem{id, "unknown unit id in oracle case " + joinNames(ev.CaseUnits[id])})
		}
	}
	for _, id := range ev.BenchUnits {
		if !known[id] {
			ps = append(ps, Problem{id, "unknown unit id in bench results"})
		}
	}
	for _, o := range ev.Orphans {
		ps = append(ps, Problem{"", "orphan parity marker (not directly above a Test func) at " + o})
	}
	state := map[string]string{}
	for _, m := range ms {
		state[m.ID] = m.State
		if m.State == "open" {
			if _, err := os.Stat(filepath.Join(repoRoot, m.Plan)); m.Plan == "" || err != nil {
				ps = append(ps, Problem{"", fmt.Sprintf("milestone %s: plan file missing: %s", m.ID, m.Plan)})
			}
		}
	}
	ps = append(ps, deadRules(us, ms)...)
	ps = append(ps, profileEvidence(ms, repoRoot)...)
	for _, u := range us {
		ps = append(ps, checkUnit(u, state)...)
	}
	return ps
}

// profileEvidence checks bench/endpoints.yaml's profiles against the open
// milestone's committed DB-time report, docs/parity/bench-dbtime-<id>.md.
func profileEvidence(ms []Milestone, repoRoot string) []Problem {
	eps := filepath.Join(repoRoot, "bench", "endpoints.yaml")
	if _, err := os.Stat(eps); err != nil {
		return nil
	}
	for _, m := range ms {
		if m.State == "open" {
			return ProfileProblems(eps, filepath.Join(repoRoot, "docs", "parity", "bench-dbtime-"+m.ID+".md"))
		}
	}
	return nil
}

// deadRules reports milestone rules that match no unit: a typo or a unit
// removed upstream would otherwise silently shrink the milestone.
func deadRules(us []Unit, ms []Milestone) []Problem {
	var ps []Problem
	for _, m := range ms {
		for _, r := range m.Rules {
			if !ruleMatchesAny(r, us) {
				ps = append(ps, Problem{"", fmt.Sprintf("milestone %s: rule %s %s matches no unit", m.ID, r.Kind, r.Match)})
			}
		}
	}
	return ps
}

func ruleMatchesAny(r Rule, us []Unit) bool {
	for _, u := range us {
		if u.Kind == r.Kind && ruleMatches(r, u) {
			return true
		}
	}
	return false
}

func checkUnit(u Unit, state map[string]string) []Problem {
	var ps []Problem
	add := func(msg string) { ps = append(ps, Problem{u.ID, msg}) }
	if u.Status == InProgress || u.Status == Ported {
		if state[u.Milestone] != "open" && state[u.Milestone] != "gated" {
			add(fmt.Sprintf("milestone %s is not open (status %s)", u.Milestone, u.Status))
		}
	}
	if u.Status == Ported && u.Disgo == "" {
		add("ported requires disgo (path of the Go implementation)")
	}
	if u.Status == InProgress && u.Ticket == "" {
		add("in_progress requires ticket")
	}
	if (u.Status == Deferred || u.Status == WontPort) && (u.Reason == "" || u.ADR == "") {
		add(string(u.Status) + ": deferred requires reason and adr")
	}
	return ps
}

func sortedKeys(m map[string][]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func joinNames(v []string) string {
	s := ""
	for i, x := range v {
		if i > 0 {
			s += ", "
		}
		s += x
	}
	return s
}
