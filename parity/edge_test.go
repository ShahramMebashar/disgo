package parity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProblemStringWithoutUnit(t *testing.T) {
	if got := (Problem{Msg: "m"}).String(); got != "m" {
		t.Fatalf("String() = %q", got)
	}
	if got := (Problem{UnitID: "u", Msg: "m"}).String(); got != "u: m" {
		t.Fatalf("String() = %q", got)
	}
}

func TestLoadBenchFilesErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none.yaml")
	if _, err := LoadBenchUnits(missing); err == nil {
		t.Fatal("missing file")
	}
	if _, err := LoadBenchProfiles(missing); err == nil {
		t.Fatal("missing file")
	}
	bad := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(bad, []byte("{unit: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadBenchUnits(bad); err == nil {
		t.Fatal("bad yaml")
	}
	if _, err := LoadBenchProfiles(bad); err == nil {
		t.Fatal("bad yaml")
	}
	if err := BenchFresh(t.TempDir(), missing, missing); err == nil {
		t.Fatal("missing results")
	}
}
