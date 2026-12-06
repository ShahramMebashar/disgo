package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResetRejectsBadNames(t *testing.T) {
	err := run([]string{"reset", "-fixture", "Bad-Name", "-db", "disgo_ref"})
	if err == nil || !strings.Contains(err.Error(), "invalid fixture name") {
		t.Fatalf("err = %v, want invalid fixture name", err)
	}
	err = run([]string{"reset", "-fixture", "basic", "-db", "other"})
	if err == nil || !strings.Contains(err.Error(), "-db") {
		t.Fatalf("err = %v, want -db error", err)
	}
}

func TestLoadFixtureMergesBaseline(t *testing.T) {
	d := t.TempDir()
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(d, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(baselineFile, "name: _baseline\nsite_settings: {chat_enabled: false, title: Base}\nusers: [{username: b}]\n")
	write("x.yaml", "name: x\nsite_settings: {title: Mine}\nusers: [{username: a}]\n")
	doc, err := loadFixture(filepath.Join(d, "x.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(doc)
	want := `{"name":"x","site_settings":{"chat_enabled":false,"title":"Mine"},"users":[{"username":"b"},{"username":"a"}]}`
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestRepoFixturesIncludeBaseline(t *testing.T) {
	for _, f := range []string{"basic", "anon"} {
		doc, err := loadFixture(filepath.Join("..", "..", "fixtures", f+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		ss, _ := doc.(map[string]any)["site_settings"].(map[string]any)
		if ss["has_login_hint"] != false || ss["global_notice"] != "" || ss["boards_enabled"] != false {
			t.Fatalf("%s: baseline missing: %v", f, ss)
		}
	}
}

// The rebrand map rewrites "Discourse" in reference output in a few anchored
// contexts; seeded content containing the name could be rewritten with it.
func TestFixturesSeedNoDiscourseNames(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "fixtures", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	fields := map[string][]string{"topics": {"title"}, "categories": {"name", "slug"}, "users": {"username", "name"}}
	for _, f := range files {
		doc, err := readYAML(f)
		if err != nil {
			t.Fatal(err)
		}
		m, _ := doc.(map[string]any)
		for list, keys := range fields {
			items, _ := m[list].([]any)
			for _, it := range items {
				rec, _ := it.(map[string]any)
				for _, k := range keys {
					if s, _ := rec[k].(string); strings.Contains(s, "Discourse") {
						t.Errorf("%s: %s.%s %q contains Discourse", f, list, k, s)
					}
				}
			}
		}
	}
}
