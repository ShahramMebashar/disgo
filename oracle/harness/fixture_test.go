package harness

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTemplateForMapsNames(t *testing.T) {
	for in, want := range map[string]string{"": "disgo_snapshot", "snapshot": "disgo_snapshot", "basic": "disgo_fx_basic", "a_1": "disgo_fx_a_1", "vol_small": "disgo_vol_small", "vol_1m": "disgo_vol_1m"} {
		got, err := TemplateFor(in)
		if err != nil || got != want {
			t.Fatalf("TemplateFor(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"Bad-Name", "a b", "x;drop", "../x", "vol_", "vol_Bad", "vol_snapshot"} {
		if _, err := TemplateFor(bad); err == nil {
			t.Fatalf("TemplateFor(%q) should fail", bad)
		}
	}
}

func TestCaseFixtureDefaultsToSnapshot(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "a.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	write(t, filepath.Join(d, "b.yaml"), "id: c2\nfixture: basic\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	cs, err := LoadCorpus(d)
	if err != nil || len(cs) != 2 || cs[0].Fixture != "snapshot" || cs[1].Fixture != "basic" {
		t.Fatalf("%+v %v", cs, err)
	}
	write(t, filepath.Join(d, "c.yaml"), "id: c3\nfixture: Bad-Name\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	if _, err := LoadCorpus(d); err == nil {
		t.Fatal("want bad fixture error")
	}
}

func TestCheckTemplateCurrentReportsMissingMigrations(t *testing.T) {
	got := missingMigrations([]string{"a", "b", "c"}, []string{"b"})
	if !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("got %v", got)
	}
	if len(missingMigrations([]string{"a"}, []string{"a", "z"})) != 0 {
		t.Fatal("expected none missing")
	}
	err := staleError("disgo_fx_basic", []string{"a", "c"})
	if e := staleError("disgo_vol_small", nil); !strings.Contains(e.Error(), "oracle/bin/volume small") {
		t.Fatalf("volume hint missing: %v", e)
	}
	for _, s := range []string{"template disgo_fx_basic is stale: missing migrations [a c]", "oracle/bin/fixture basic"} {
		if !strings.Contains(err.Error(), s) {
			t.Fatalf("%q missing %q", err, s)
		}
	}
	if !strings.Contains(staleError("disgo_snapshot", []string{"a"}).Error(), "oracle/bin/snapshot") {
		t.Fatal("snapshot hint")
	}
}
