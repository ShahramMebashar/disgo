package parity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeKeepsHumanFields(t *testing.T) {
	old := []Unit{{ID: "a", Source: Source{SHA256: "1"}, Status: Ported, Ticket: "#9", Disgo: "app/compat/x"}}
	got := Merge(old, []Unit{{ID: "a", Source: Source{SHA256: "1"}, Status: Todo}})
	if got[0].Status != Ported || got[0].Ticket != "#9" || got[0].Disgo != "app/compat/x" {
		t.Fatalf("%+v", got[0])
	}
}

func TestMergeMarksChangedUpstreamOnlyIfWorkStarted(t *testing.T) {
	old := []Unit{
		{ID: "p", Source: Source{SHA256: "1"}, Status: Ported},
		{ID: "t", Source: Source{SHA256: "1"}, Status: Todo},
	}
	got := Merge(old, []Unit{
		{ID: "p", Source: Source{SHA256: "2"}},
		{ID: "t", Source: Source{SHA256: "2"}},
	})
	if got[0].Status != ChangedUpstream {
		t.Fatalf("%+v", got[0])
	}
	if got[1].Status != Todo || got[1].Source.SHA256 != "2" {
		t.Fatalf("%+v", got[1])
	}
}

func TestMergeMarksRemovedUpstream(t *testing.T) {
	got := Merge([]Unit{{ID: "gone", Status: Ported}}, nil)
	if len(got) != 1 || got[0].Status != RemovedUpstream {
		t.Fatalf("%+v", got)
	}
}

func TestMergeAddsNewUnitsAsTodo(t *testing.T) {
	got := Merge(nil, []Unit{{ID: "n", Source: Source{SHA256: "1"}}})
	if len(got) != 1 || got[0].Status != Todo {
		t.Fatalf("%+v", got)
	}
}

func TestAssignFirstRuleWinsElseUnassigned(t *testing.T) {
	ms := []Milestone{
		{ID: "M0a", State: "open", Rules: []Rule{{Kind: Route, Match: "GET /srv/status"}}},
		{ID: "M1", State: "future", Rules: []Rule{{Kind: Route, Match: "GET /*"}}},
	}
	got := Assign([]Unit{
		{ID: "route:GET /srv/status", Kind: Route},
		{ID: "route:GET /about", Kind: Route},
		{ID: "route:POST /x", Kind: Route},
	}, ms)
	if got[0].Milestone != "M0a" || got[1].Milestone != "M1" || got[2].Milestone != Unassigned {
		t.Fatalf("%+v", got)
	}
}

func TestLoadMilestonesNeedsOneOpen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "m.yaml")
	if err := os.WriteFile(p, []byte("- id: A\n  state: future\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMilestones(p); err == nil {
		t.Fatal("want error")
	}
	if _, err := LoadMilestones("milestones.yaml"); err != nil {
		t.Fatal(err)
	}
}

func runInventory(t *testing.T, dir string) {
	t.Helper()
	if err := RunInventory("testdata/ref", "testdata/routes.json", dir, "milestones.yaml"); err != nil {
		t.Fatal(err)
	}
}

func readAll(t *testing.T, dir string) string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var s string
	for _, e := range es {
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		s += "== " + e.Name() + "\n" + string(b)
	}
	return s
}

func TestInventoryIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	runInventory(t, dir)
	first := readAll(t, dir)
	runInventory(t, dir)
	second := readAll(t, dir)
	if first == "" || first != second {
		t.Fatal("second inventory run changed files")
	}
}

func TestInventoryPurgesExistingOracleUnits(t *testing.T) {
	dir := t.TempDir()
	runInventory(t, dir)
	us, err := LoadUnits(dir)
	if err != nil {
		t.Fatal(err)
	}
	us = append(us,
		Unit{ID: "route:GET /disgo-oracle/old", Kind: Route, Status: Todo},
		Unit{ID: "action:disgo_oracle/old#index", Kind: Action, Status: Todo})
	if err := SaveUnits(dir, us); err != nil {
		t.Fatal(err)
	}
	runInventory(t, dir)
	got, _ := LoadUnits(dir)
	for _, u := range got {
		if IsOracleUnit(u.ID) || u.Status == RemovedUpstream {
			t.Fatalf("leftover %+v", u)
		}
	}
}
