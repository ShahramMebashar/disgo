package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNegativeControlThatMatchesFails(t *testing.T) {
	r := judge(Case{ID: "x", Expect: "mismatch"}, nil)
	if r.Pass {
		t.Fatal("a matching negative control must fail")
	}
}

func TestJudge(t *testing.T) {
	d := []Difference{{Path: "status"}}
	if !judge(Case{}, nil).Pass || judge(Case{}, d).Pass {
		t.Fatal("match default wrong")
	}
	if !judge(Case{Expect: "mismatch"}, d).Pass {
		t.Fatal("mismatch with diffs must pass")
	}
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

func TestLoadCorpusRejectsDuplicateIDsAndMissingUnits(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "a", "1.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	write(t, filepath.Join(d, "b", "2.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	if _, err := LoadCorpus(d); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("want duplicate error, got %v", err)
	}
	d2 := t.TempDir()
	write(t, filepath.Join(d2, "a", "1.yaml"), "id: c1\nrequest: {method: GET, path: /}\n")
	if _, err := LoadCorpus(d2); err == nil || !strings.Contains(err.Error(), "units") {
		t.Fatalf("want units error, got %v", err)
	}
	d3 := t.TempDir()
	write(t, filepath.Join(d3, "a", "1.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	cs, err := LoadCorpus(d3)
	if err != nil || len(cs) != 1 || cs[0].Expect != "match" || !cs[0].Compare.Status {
		t.Fatalf("%+v %v", cs, err)
	}
}

func TestLoadCorpusRejectsBadOrVacuousCompare(t *testing.T) {
	for name, cmp := range map[string]string{
		"vacuous":  "compare: {}\n",
		"dbfalse":  "compare: {db: false}\n",
		"none":     "compare: {body: none}\n",
		"badbody":  "compare: {status: true, body: JSON}\n",
		"nocmpkey": "",
	} {
		d := t.TempDir()
		write(t, filepath.Join(d, "a", "1.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\n"+cmp)
		if _, err := LoadCorpus(d); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
