package parity

import (
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// Rule is a per-kind coverage requirement of a milestone.
type Rule struct {
	Kind  Kind   `yaml:"kind"`
	Match string `yaml:"match"` // path.Match glob on the ID part after "<kind>:"
}

// Milestone is one entry of parity/milestones.yaml.
type Milestone struct {
	ID      string `yaml:"id"`
	Title   string `yaml:"title"`
	State   string `yaml:"state"` // open|gated|future
	Plan    string `yaml:"plan,omitempty"`
	Tag     string `yaml:"tag,omitempty"`
	Rules   []Rule `yaml:"rules,omitempty"`
	Tooling bool   `yaml:"tooling,omitempty"` // tooling milestone: zero units allowed
}

// Unassigned is the milestone of units not yet scheduled.
const Unassigned = "unassigned"

// LoadMilestones reads and validates the milestones file.
func LoadMilestones(p string) ([]Milestone, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var ms []Milestone
	if err := yaml.Unmarshal(b, &ms); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	open := 0
	for _, m := range ms {
		switch m.State {
		case "open":
			open++
		case "gated", "future":
		default:
			return nil, fmt.Errorf("milestone %s: bad state %q", m.ID, m.State)
		}
	}
	if open != 1 {
		return nil, fmt.Errorf("%s: want exactly one open milestone, got %d", p, open)
	}
	return ms, nil
}

// Assign sets each unit's milestone from the first matching rule. A unit with
// no matching rule keeps an existing milestone, else becomes "unassigned".
func Assign(us []Unit, ms []Milestone) []Unit {
	out := make([]Unit, len(us))
	for i, u := range us {
		out[i] = u
		if m := matchMilestone(u, ms); m != "" {
			out[i].Milestone = m
		} else if out[i].Milestone == "" {
			out[i].Milestone = Unassigned
		}
	}
	return out
}

func matchMilestone(u Unit, ms []Milestone) string {
	for _, m := range ms {
		for _, r := range m.Rules {
			if r.Kind == u.Kind && ruleMatches(r, u) {
				return m.ID
			}
		}
	}
	return ""
}

// ruleMatches applies the rule glob to the unit id after "<kind>:".
func ruleMatches(r Rule, u Unit) bool {
	ok, err := path.Match(r.Match, strings.TrimPrefix(u.ID, string(u.Kind)+":"))
	return err == nil && ok
}
