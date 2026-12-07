package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/buildinfo"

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
	var doc struct {
		Entries []map[string]any `yaml:"entries"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) == 0 {
		t.Fatal("rebrand map is empty")
	}
	for i, e := range doc.Entries {
		if s, _ := e["source"].(string); s == "" {
			t.Errorf("entry %d (%v) has no source", i, e["from"])
		}
	}
	if _, err := LoadRebrand(p); err != nil {
		t.Fatal(err)
	}
}

// The project URL lives once, in project_url; entries use ${project_url}
// and the Go constant mirrors it.
func TestRebrandProjectURLIsDefinedOnce(t *testing.T) {
	p := filepath.Join("..", "rebrand.yaml")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		ProjectURL string `yaml:"project_url"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.ProjectURL == "" || doc.ProjectURL != buildinfo.ProjectURL {
		t.Fatalf("project_url %q, buildinfo.ProjectURL %q", doc.ProjectURL, buildinfo.ProjectURL)
	}
	if n := strings.Count(string(raw), doc.ProjectURL); n != 1 {
		t.Fatalf("project URL spelled out %d times; use ${project_url}", n)
	}
	r, err := LoadRebrand(p)
	if err != nil {
		t.Fatal(err)
	}
	expanded := 0
	for _, e := range r {
		if strings.Contains(e.From+e.To, "${project_url}") {
			t.Errorf("unexpanded token in %q", e.From)
		}
		if strings.Contains(e.To, doc.ProjectURL) {
			expanded++
		}
	}
	if expanded == 0 {
		t.Fatal("no entry uses ${project_url}")
	}
}

func TestLoadRebrandExpandsProjectURL(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, "project_url: https://x.invalid/p\nentries:\n- {from: a, to: '${project_url}#b', source: t}\n")
	r, err := LoadRebrand(p)
	if err != nil || len(r) != 1 || r[0].To != "https://x.invalid/p#b" {
		t.Fatalf("%+v %v", r, err)
	}
	write(t, p, "entries:\n- {from: a, to: '${project_url}', source: t}\n")
	if _, err := LoadRebrand(p); err == nil {
		t.Fatal("want error for ${project_url} without project_url")
	}
}

func TestLoadRebrandRejectsEntriesWithoutSource(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.yaml")
	write(t, p, "entries:\n- {from: Discourse, to: Disgo}\n")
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
