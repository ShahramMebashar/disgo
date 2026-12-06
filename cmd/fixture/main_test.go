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
