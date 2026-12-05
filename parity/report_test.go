package parity

import (
	"strings"
	"testing"
)

func TestReportIsDeterministic(t *testing.T) {
	ms := []Milestone{{ID: "M0a", State: "open", Plan: "p.md"}, {ID: "M0b", State: "future"}}
	us := []Unit{
		{ID: "a", Kind: Route, Milestone: "M0a", Status: Ported},
		{ID: "b", Kind: Model, Milestone: "M0b", Status: Todo},
		{ID: "c", Kind: Model, Milestone: Unassigned, Status: Todo},
	}
	ev := Evidence{Tested: set("a"), Proven: set("a")}
	r1, r2 := Report(us, ms, ev), Report(us, ms, ev)
	if r1 != r2 {
		t.Fatal("not deterministic")
	}
	for _, want := range []string{"| M0a | open | 1 | 0 | 0 | 0 | 0 | 1 |", "| unassigned |", "(p.md)", "| route |"} {
		if !strings.Contains(r1, want) {
			t.Fatalf("missing %q in\n%s", want, r1)
		}
	}
}
