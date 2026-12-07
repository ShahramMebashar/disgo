package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"app/oracle/harness"
)

// rebrandRoots are the vendored trees holding .js and .css.
var rebrandRoots = []string{"ember/assets", "css", "theme", "svg-sprite", "highlight-js", "public/javascripts"}

// rebrandAssets applies the rebrand entries marked assets: true to every
// vendored .js and .css. Filenames (and so digests) are kept: the Ember
// manifest references them. A rewritten file loses its stale .br sibling
// (served raw instead). The pass refuses to run when the build carries
// integrity hashes, which a rewrite would break.
func rebrandAssets(out string, rb harness.Rebrand) ([]string, error) {
	var entries harness.Rebrand
	for _, e := range rb {
		if e.Assets {
			entries = append(entries, e)
		}
	}
	if len(entries) == 0 {
		return nil, nil
	}
	var changed []string
	for _, root := range rebrandRoots {
		if _, err := os.Stat(filepath.Join(out, root)); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(filepath.Join(out, root), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || (!strings.HasSuffix(p, ".js") && !strings.HasSuffix(p, ".css")) {
				return err
			}
			rewritten, err := rebrandFile(p, entries)
			if rewritten {
				rel, _ := filepath.Rel(out, p)
				changed = append(changed, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if err := refuseIntegrity(out, changed); err != nil {
		return nil, err
	}
	sort.Strings(changed)
	return changed, nil
}

// rebrandFile rewrites one file in place and drops its stale .br sibling.
func rebrandFile(p string, entries harness.Rebrand) (bool, error) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return false, err
	}
	next := applyAssets(raw, entries)
	if bytes.Equal(raw, next) {
		return false, nil
	}
	if err := os.WriteFile(p, next, 0o644); err != nil {
		return false, err
	}
	if err := os.Remove(p + ".br"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return true, err
	}
	return true, nil
}

// refuseIntegrity fails when files were rewritten and the manifest carries
// integrity hashes the rewrite would break.
func refuseIntegrity(out string, changed []string) error {
	if len(changed) == 0 {
		return nil
	}
	manifest, err := os.ReadFile(filepath.Join(out, "ember/manifest/manifest.json"))
	if err != nil {
		return err
	}
	if bytes.Contains(manifest, []byte("integrity")) {
		return errors.New("the manifest carries integrity hashes; recompute them for the rebranded files")
	}
	return nil
}

func applyAssets(b []byte, entries harness.Rebrand) []byte {
	for _, e := range entries {
		b = bytes.ReplaceAll(b, []byte(e.From), []byte(e.To))
	}
	return b
}

// brandImages are the Discourse logos kept at their paths (docs/branding-
// exceptions.md "Kept asset paths"); Disgo serves a placeholder of the same
// size there.
var brandImages = []string{
	"discourse-logo-sketch.png", "discourse-logo-sketch-small.png",
	"d-logo-sketch.png", "d-logo-sketch-small.png",
}

// writeBrandImages replaces each brand image with a placeholder Disgo mark of
// the same dimensions: a plain rounded tile, no wordmark (M1-followups).
func writeBrandImages(dir string) ([]string, error) {
	var written []string
	for _, name := range brandImages {
		p := filepath.Join(dir, name)
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		cfg, err := png.DecodeConfig(f)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, placeholder(cfg.Width, cfg.Height)); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
			return nil, err
		}
		written = append(written, "images/"+name)
	}
	return written, nil
}

// disgoTeal is the placeholder mark's colour.
var disgoTeal = color.NRGBA{R: 0x00, G: 0x7d, B: 0x9c, A: 0xff}

// placeholder draws a centred rounded square in a transparent w×h canvas.
func placeholder(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	side := min(w, h) * 4 / 5
	x0, y0 := (w-side)/2, (h-side)/2
	r := side / 5
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			if insideRounded(x, y, side, r) {
				img.SetNRGBA(x0+x, y0+y, disgoTeal)
			}
		}
	}
	return img
}

func insideRounded(x, y, side, r int) bool {
	cx, cy := x, y
	if cx < r {
		cx = r
	} else if cx > side-1-r {
		cx = side - 1 - r
	}
	if cy < r {
		cy = r
	} else if cy > side-1-r {
		cy = side - 1 - r
	}
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}
