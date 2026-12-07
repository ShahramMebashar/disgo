package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"app/oracle/harness"
)

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := write(filepath.Join(dir, name), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var rb = harness.Rebrand{
	{From: "Hello Discourse", To: "Hello Disgo", Source: "x", Assets: true},
	{From: "Discourse", To: "Disgo", Source: "y"}, // not an asset entry
}

func TestRebrandAssetsRewritesMarkedEntriesAndDropsStaleBrotli(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"ember/manifest/manifest.json": `{}`,
		"ember/assets/js/a.js":         "Hello Discourse; window.Discourse",
		"ember/assets/js/a.js.br":      "stale",
		"ember/assets/js/b.js":         "window.Discourse",
		"css/c.css":                    "/* Hello Discourse */",
		"public/images/x.txt":          "Hello Discourse",
	})
	changed, err := rebrandAssets(dir, rb)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"css/c.css", "ember/assets/js/a.js"}; !slices.Equal(changed, want) {
		t.Fatalf("changed = %v", changed)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "ember/assets/js/a.js")); string(got) != "Hello Disgo; window.Discourse" {
		t.Fatalf("a.js = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "ember/assets/js/a.js.br")); !os.IsNotExist(err) {
		t.Fatal("stale .br kept")
	}
}

func TestRebrandAssetsRefusesIntegrityHashes(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"ember/manifest/manifest.json": `{"integrity":"sha384-x"}`,
		"ember/assets/js/a.js":         "Hello Discourse",
	})
	if _, err := rebrandAssets(dir, rb); err == nil {
		t.Fatal("rewrote a build with integrity hashes")
	}
}

func TestBrandImagesKeepSize(t *testing.T) {
	dir := t.TempDir()
	for _, name := range brandImages {
		var b bytes.Buffer
		if err := png.Encode(&b, placeholder(40, 20)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	written, err := writeBrandImages(dir)
	if err != nil || len(written) != len(brandImages) {
		t.Fatalf("written %v, %v", written, err)
	}
	f, err := os.Open(filepath.Join(dir, brandImages[0]))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	cfg, err := png.DecodeConfig(f)
	if err != nil || cfg.Width != 40 || cfg.Height != 20 {
		t.Fatalf("size %dx%d, %v", cfg.Width, cfg.Height, err)
	}
}

func TestEscapeUnembeddable(t *testing.T) {
	dir := writeTree(t, map[string]string{"images/keycap_*.png": "x", "images/keycap_#.png": "y"})
	if err := escapeUnembeddable(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "images/keycap_%2A.png")); err != nil {
		t.Fatal(err)
	}
}
