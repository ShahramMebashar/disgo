package parity

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func set(ids ...string) map[string]bool {
	m := map[string]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanMarkersStackedAndSpaces(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n\n// parity:route:GET /srv/status\n// parity:action:forums#status\nfunc TestA(t *testing.T) {}\n\n// parity:model:Foo\n\nfunc TestNotAdjacent(t *testing.T) {}\n")
	write(t, filepath.Join(d, "_reference/b_test.go"), "// parity:model:Skipped\nfunc TestB(t *testing.T) {}\n")
	got, err := ScanMarkers(d)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"route:GET /srv/status": {"app/x.TestA"},
		"action:forums#status":  {"app/x.TestA"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestLoadEvidenceNegativeControlsNeverProve(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "x/a_test.go"), "package x\n// parity:u1\nfunc TestA(t *testing.T) {}\n// parity:u2\nfunc TestB(t *testing.T) {}\n// parity:u3\nfunc TestC(t *testing.T) {}\n")
	write(t, filepath.Join(d, "t.json"), `{"Action":"pass","Package":"app/x","Test":"TestA"}
{"Action":"pass","Package":"app/x","Test":"TestB"}
{"Action":"fail","Package":"app/x","Test":"TestC"}
not json
`)
	write(t, filepath.Join(d, "o.json"), `[
{"case":"c1","units":["u1"],"expect":"match","pass":true},
{"case":"c2","units":["u2"],"expect":"match","pass":true},
{"case":"c3","units":["u2"],"expect":"match","pass":false},
{"case":"c4","units":["u3"],"expect":"match","pass":true},
{"case":"neg","units":["u4"],"expect":"mismatch","pass":true}]`)
	ev, err := LoadEvidence(d, filepath.Join(d, "t.json"), filepath.Join(d, "o.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Tested["u1"] || !ev.Tested["u2"] || ev.Tested["u3"] {
		t.Fatalf("tested %v", ev.Tested)
	}
	if !ev.Proven["u1"] || ev.Proven["u2"] || ev.Proven["u3"] || ev.Proven["u4"] {
		t.Fatalf("proven %v", ev.Proven)
	}
	if len(ev.Failures) != 1 || len(ev.CaseUnits["u4"]) != 1 {
		t.Fatalf("%+v", ev)
	}
}

func TestEffectiveCapsClaimByEvidence(t *testing.T) {
	u := Unit{ID: "a", Status: Ported}
	if got := Effective(u, Evidence{}); got != "ported (untested)" {
		t.Fatal(got)
	}
	if got := Effective(u, Evidence{Tested: set("a")}); got != "tested" {
		t.Fatal(got)
	}
	if got := Effective(u, Evidence{Tested: set("a"), Proven: set("a")}); got != "proven" {
		t.Fatal(got)
	}
	if got := Effective(Unit{ID: "a", Status: Deferred}, Evidence{Tested: set("a")}); got != "deferred" {
		t.Fatal(got)
	}
	if got := Effective(Unit{ID: "a", Status: Todo}, Evidence{Tested: set("a")}); got != "todo" {
		t.Fatal(got)
	}
}
