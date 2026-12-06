package harness

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRebrandAppliesOnlyToReference(t *testing.T) {
	cfg := Config{Rebrand: Rebrand{{From: "Discourse Search", To: "Disgo Search", Source: "test"}}}
	c := Case{ID: "r", Compare: Compare{Body: "text", Headers: []string{"X-Title"}}}
	s := sidesWith("Discourse Search", "Disgo Search")
	s[0].resp.headers.Set("X-Title", "Discourse Search")
	s[1].resp.headers.Set("X-Title", "Disgo Search")
	if d := responseDiffs(cfg, c, s); len(d) != 0 {
		t.Fatalf("%+v", d)
	}
	s = sidesWith("Discourse Search", "Discourse Search")
	if d := responseDiffs(cfg, c, s); len(d) != 1 || d[0].Path != "body" {
		t.Fatalf("Disgo saying Discourse must differ: %+v", d)
	}
}

func TestRebrandAppliesInOrderAndInJSMode(t *testing.T) {
	r := Rebrand{{From: "a", To: "b", Source: "t"}, {From: "b", To: "c", Source: "t"}}
	if got := string(r.Apply([]byte("ab"))); got != "cc" {
		t.Fatalf("got %q", got)
	}
	c := Case{ID: "js", Compare: Compare{Body: "js"}}
	if d := responseDiffs(Config{Rebrand: r}, c, sidesWith("a", "c")); len(d) != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestRebrandMapEntriesHaveSourceComment(t *testing.T) {
	p := filepath.Join("..", "rebrand.yaml")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := yaml.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("rebrand map is empty")
	}
	for i, e := range entries {
		if s, _ := e["source"].(string); s == "" {
			t.Errorf("entry %d (%v) has no source", i, e["from"])
		}
	}
	if _, err := LoadRebrand(p); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRebrandRejectsEntriesWithoutSource(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, "- {from: Discourse, to: Disgo}\n")
	if _, err := LoadRebrand(p); err == nil {
		t.Fatal("want error for entry without source")
	}
}

func TestRebrandScopedEntriesApplyOnlyInTheirScope(t *testing.T) {
	r := Rebrand{
		{From: "Discourse.Formatter", To: "@@k@@", Source: "t", Scope: ScopeLocales},
		{From: "Discourse", To: "Disgo", Source: "t", Scope: ScopeLocales},
		{From: "@@k@@", To: "Discourse.Formatter", Source: "t", Scope: ScopeLocales},
	}
	in := []byte("Discourse Discourse.Formatter")
	if got := string(r.Apply(in)); got != string(in) {
		t.Fatalf("unscoped pass rewrote %q", got)
	}
	if got := string(r.ApplyScope(in, ScopeLocales)); got != "Disgo Discourse.Formatter" {
		t.Fatalf("locales pass: %q", got)
	}
	c := Case{ID: "js", Compare: Compare{Body: "js"}}
	if d := responseDiffs(Config{Rebrand: r}, c, sidesWith("Discourse", "Disgo")); len(d) != 0 {
		t.Fatalf("%+v", d)
	}
}
