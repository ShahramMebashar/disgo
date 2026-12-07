// Command vendorassets vendors the pinned reference's built frontend (ADR
// 0008) into resources/frontend: the Ember manifest and BUILD_INFO.json, the
// served JS under public/assets/js (with the .br siblings; plugin JS stays
// out while plugins are off), public/images (only the default "twitter"
// emoji set), public/fonts and public/javascripts, copied from the running
// oracle container; and, fetched over HTTP from a baseline home page, the
// compiled CSS (theme -1, light-default and dark scheme 13), the theme -1 JS,
// the SVG sprite and the highlight.js bundle. It then runs the asset rebrand
// pass (oracle/rebrand.yaml entries marked assets: true) and writes Disgo's
// brand images over the kept logo paths. Reset the oracle to the basic
// fixture first, so the CSS and theme digests are the M1 baseline ones.
//
// With -check it only verifies that the vendored manifest matches the pinned
// image (BUILD_INFO.json core_tree_hash and manifest bytes).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"app/oracle/harness"
)

const (
	discourseRoot = "/var/www/discourse"
	distDir       = "frontend/discourse/dist"
	browserUA     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"
)

type options struct {
	container, oracle, rebrand, out string
}

func main() {
	var o options
	flag.StringVar(&o.container, "container", "disgo-oracle-discourse-1", "reference oracle container")
	flag.StringVar(&o.oracle, "oracle", "http://localhost:9292", "reference oracle base URL")
	flag.StringVar(&o.rebrand, "rebrand", "oracle/rebrand.yaml", "rebrand map")
	flag.StringVar(&o.out, "out", "resources/frontend", "output directory")
	check := flag.Bool("check", false, "only verify the vendored manifest against the pinned image")
	flag.Parse()
	run := vendor
	if *check {
		run = verify
	}
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, "vendorassets:", err)
		os.Exit(1)
	}
}

// Meta is resources/frontend/meta.json: what the serving code needs besides
// the files themselves.
type Meta struct {
	CoreTreeHash string `json:"core_tree_hash"`
	VendoredAt   string `json:"vendored_at"` // Last-Modified of the static files
	// ThemeLastModified maps a theme JS digest to its JavascriptCache updated_at.
	ThemeLastModified  map[string]string `json:"theme_last_modified"`
	SVGSpriteVersion   string            `json:"svg_sprite_version"`
	HighlightJSVersion string            `json:"highlight_js_version"`
	Stylesheets        []string          `json:"stylesheets"`
	// AssetVersion (Discourse.assets_digest) and LetterAvatarVersion
	// (LetterAvatar.version) are runtime values the layout's setup data carries.
	AssetVersion        string   `json:"asset_version"`
	LetterAvatarVersion string   `json:"letter_avatar_version"`
	Rebranded           []string `json:"rebranded"`    // files the asset rebrand pass changed
	BrandImages         []string `json:"brand_images"` // placeholder Disgo images over kept paths
}

func vendor(o options) error {
	rb, err := harness.LoadRebrand(o.rebrand)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(o.out + "/ember"); err != nil {
		return err
	}
	for _, d := range []string{"public", "css", "theme", "svg-sprite", "highlight-js"} {
		if err := os.RemoveAll(filepath.Join(o.out, d)); err != nil {
			return err
		}
	}
	if err := copyFromContainer(o); err != nil {
		return err
	}
	if err := escapeUnembeddable(filepath.Join(o.out, "public")); err != nil {
		return err
	}
	if err := recordMtimes(o.out); err != nil {
		return err
	}
	meta := Meta{VendoredAt: time.Now().UTC().Format(http.TimeFormat), ThemeLastModified: map[string]string{}}
	if meta.CoreTreeHash, err = vendoredTreeHash(o.out); err != nil {
		return err
	}
	if err := fetchDynamic(o, &meta); err != nil {
		return err
	}
	if meta.Rebranded, err = rebrandAssets(o.out, rb); err != nil {
		return err
	}
	if meta.Rebranded == nil {
		meta.Rebranded = []string{}
	}
	if meta.BrandImages, err = writeBrandImages(filepath.Join(o.out, "public/images")); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(o.out, "meta.json"), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("vendored core_tree_hash %s, %d stylesheets, %d rebranded, %d brand images\n",
		meta.CoreTreeHash, len(meta.Stylesheets), len(meta.Rebranded), len(meta.BrandImages))
	return nil
}

// copyFromContainer streams the built files out of the container with tar,
// following symlinks (fonts and emoji are links into gems).
func copyFromContainer(o options) error {
	sets := []struct {
		dest string
		args []string
	}{
		{"ember", []string{"-C", discourseRoot + "/" + distDir, "manifest/manifest.json", "BUILD_INFO.json"}},
		{"ember", []string{"-C", discourseRoot + "/public", "--exclude=assets/js/plugins", "assets/js"}},
		{"public", []string{"-C", discourseRoot + "/public", "--exclude=images/emoji", "images", "fonts", "javascripts"}},
		{"public", []string{"-C", discourseRoot + "/public", "images/emoji/twitter"}},
	}
	for _, s := range sets {
		dest := filepath.Join(o.out, s.dest)
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return err
		}
		args := append([]string{"exec", o.container, "tar", "-chf", "-"}, s.args...)
		cmd := exec.Command("docker", args...)
		untar := exec.Command("tar", "-xf", "-", "-C", dest)
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		untar.Stdin = pipe
		var stderr bytes.Buffer
		cmd.Stderr, untar.Stderr = &stderr, &stderr
		if err := untar.Start(); err != nil {
			return err
		}
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("docker %s: %w: %s", strings.Join(args, " "), err, stderr.String())
		}
		if err := untar.Wait(); err != nil {
			return fmt.Errorf("untar into %s: %w: %s", dest, err, stderr.String())
		}
	}
	return nil
}

// escapeUnembeddable renames files go:embed refuses ("keycap_*.png"): a
// "*" is stored as "%2A", which the static handler looks up.
func escapeUnembeddable(root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !strings.Contains(d.Name(), "*") {
			return err
		}
		return os.Rename(p, filepath.Join(filepath.Dir(p), strings.ReplaceAll(d.Name(), "*", "%2A")))
	})
}

// recordMtimes writes mtimes.json: each copied file's mtime in the
// reference image (tar keeps it), which the static handler sends as
// Last-Modified, as Rack's file server does. It runs before the rebrand pass
// and the brand images, which keep the reference mtime.
func recordMtimes(out string) error {
	mtimes := map[string]int64{}
	for _, root := range []string{"ember", "public"} {
		err := filepath.WalkDir(filepath.Join(out, root), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(out, p)
			mtimes[filepath.ToSlash(rel)] = info.ModTime().Unix()
			return nil
		})
		if err != nil {
			return err
		}
	}
	raw, err := json.Marshal(mtimes)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "mtimes.json"), append(raw, '\n'), 0o644)
}

func vendoredTreeHash(out string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(out, "ember/BUILD_INFO.json"))
	if err != nil {
		return "", err
	}
	return treeHash(raw)
}

func treeHash(buildInfo []byte) (string, error) {
	var info struct {
		CoreTreeHash string `json:"core_tree_hash"`
	}
	if err := json.Unmarshal(buildInfo, &info); err != nil || info.CoreTreeHash == "" {
		return "", fmt.Errorf("BUILD_INFO.json without core_tree_hash: %v", err)
	}
	return info.CoreTreeHash, nil
}

var (
	stylesheetRe = regexp.MustCompile(`href="(/stylesheets/([-a-z0-9_]+)\.css)\?__ws=[^"]*"`)
	themeJSRe    = regexp.MustCompile(`src="(/theme-javascripts/([0-9a-f]{40})\.js)\?__ws=[^"]*"`)
	svgSpriteRe  = regexp.MustCompile(`data-svg-sprite-path="(/svg-sprite/[^/"]+/svg--1-([0-9a-f]{40})\.js)"`)
	highlightRe  = regexp.MustCompile(`data-highlight-js-path="(/highlight-js/[^/"]+/([0-9a-f]{40})\.js)"`)
	assetVerRe   = regexp.MustCompile(`data-asset-version="([0-9a-f]+)"`)
	letterVerRe  = regexp.MustCompile(`data-letter-avatar-version="([^"]+)"`)
)

// fetchDynamic reads the asset URLs off a baseline home page (as a browser:
// crawlers get no Ember assets) and fetches each one, which also makes the
// reference compile the CSS.
func fetchDynamic(o options, meta *Meta) error {
	home, _, err := fetch(o.oracle + "/")
	if err != nil {
		return err
	}
	css := stylesheetRe.FindAllStringSubmatch(string(home), -1)
	themes := themeJSRe.FindAllStringSubmatch(string(home), -1)
	svg := svgSpriteRe.FindStringSubmatch(string(home))
	hl := highlightRe.FindStringSubmatch(string(home))
	assetVer := assetVerRe.FindStringSubmatch(string(home))
	letterVer := letterVerRe.FindStringSubmatch(string(home))
	if len(css) == 0 || len(themes) == 0 || svg == nil || hl == nil || assetVer == nil || letterVer == nil {
		return errors.New("home page lacks stylesheet, theme, sprite, highlight.js links or setup data (is the oracle up and at the basic fixture?)")
	}
	meta.AssetVersion, meta.LetterAvatarVersion = assetVer[1], letterVer[1]
	for _, m := range css {
		if err := fetchTo(o, m[1], filepath.Join("css", m[2]+".css")); err != nil {
			return err
		}
		meta.Stylesheets = append(meta.Stylesheets, m[2])
	}
	for _, m := range themes {
		body, hdr, err := fetch(o.oracle + m[1])
		if err != nil {
			return err
		}
		if err := write(filepath.Join(o.out, "theme", m[2]+".js"), body); err != nil {
			return err
		}
		meta.ThemeLastModified[m[2]] = hdr.Get("Last-Modified")
	}
	meta.SVGSpriteVersion, meta.HighlightJSVersion = svg[2], hl[2]
	if err := fetchTo(o, svg[1], filepath.Join("svg-sprite", "svg--1-"+svg[2]+".js")); err != nil {
		return err
	}
	return fetchTo(o, hl[1], filepath.Join("highlight-js", hl[2]+".js"))
}

func fetchTo(o options, path, dest string) error {
	body, _, err := fetch(o.oracle + path)
	if err != nil {
		return err
	}
	return write(filepath.Join(o.out, dest), body)
}

func fetch(url string) ([]byte, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	return body, resp.Header, err
}

func write(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

// verify compares the vendored BUILD_INFO.json core_tree_hash and manifest
// with the pinned image's.
func verify(o options) error {
	want, err := vendoredTreeHash(o.out)
	if err != nil {
		return err
	}
	info, err := exec.Command("docker", "exec", o.container, "cat", discourseRoot+"/"+distDir+"/BUILD_INFO.json").Output()
	if err != nil {
		return fmt.Errorf("read the image's BUILD_INFO.json: %w", err)
	}
	got, err := treeHash(info)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("vendored core_tree_hash %s, pinned image has %s: re-run cmd/vendorassets", want, got)
	}
	imageManifest, err := exec.Command("docker", "exec", o.container, "cat", discourseRoot+"/"+distDir+"/manifest/manifest.json").Output()
	if err != nil {
		return fmt.Errorf("read the image's manifest: %w", err)
	}
	vendored, err := os.ReadFile(filepath.Join(o.out, "ember/manifest/manifest.json"))
	if err != nil {
		return err
	}
	if !bytes.Equal(vendored, imageManifest) {
		return errors.New("vendored manifest.json differs from the pinned image's: re-run cmd/vendorassets")
	}
	fmt.Printf("vendored frontend matches the pinned image (core_tree_hash %s)\n", got)
	return nil
}
