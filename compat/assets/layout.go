// Derived from Discourse app/helpers/application_helper.rb, lib/stylesheet/manager.rb and lib/svg_sprite.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"sync"

	"app/resources/frontend"
)

// Layout is what the application layout reads from the vendored build: the
// Ember manifest, the compiled stylesheet names, the theme JS digests and
// the reference's runtime versions.
type Layout struct {
	Ember               *Ember
	Stylesheets         []string
	ThemeJavascripts    []string // digests, sorted
	SVGSpriteVersion    string
	HighlightJSVersion  string
	AssetVersion        string
	LetterAvatarVersion string
}

// LayoutAssets loads the vendored manifest and meta.json (once).
func LayoutAssets() (*Layout, error) {
	e, err := Default()
	if err != nil {
		return nil, err
	}
	m, err := loadMeta()
	if err != nil {
		return nil, err
	}
	themes := make([]string, 0, len(m.ThemeLastModified))
	for d := range m.ThemeLastModified {
		themes = append(themes, d)
	}
	slices.Sort(themes)
	return &Layout{Ember: e, Stylesheets: m.Stylesheets, ThemeJavascripts: themes,
		SVGSpriteVersion: m.SVGSpriteVersion, HighlightJSVersion: m.HighlightJSVersion,
		AssetVersion: m.AssetVersion, LetterAvatarVersion: m.LetterAvatarVersion}, nil
}

// Stylesheet is the vendored stylesheet named prefix + "_" + digest.
func (l *Layout) Stylesheet(prefix string) (string, bool) {
	for _, n := range l.Stylesheets {
		if m := digestSplitRe.FindStringSubmatch(n); m != nil && m[1] == prefix {
			return n, true
		}
	}
	return "", false
}

// plainScriptRe matches a propshaft-digested script: name-<8 hex>.js.
var plainScriptRe = regexp.MustCompile(`^(.+)-([0-9a-f]{8})\.js$`)

var (
	plainScripts     map[string]string
	plainScriptsOnce sync.Once
)

// ScriptPath is script_asset_path(logical) without a CDN: Ember chunks keep
// their name, other scripts ("js/browser-update") resolve to the digested
// file propshaft serves. An unknown script keeps its logical path.
func ScriptPath(logical string) string {
	plainScriptsOnce.Do(func() {
		plainScripts = map[string]string{}
		entries, _ := fs.ReadDir(frontend.Files, "ember/assets/js")
		for _, e := range entries {
			if m := plainScriptRe.FindStringSubmatch(e.Name()); m != nil && !strings.Contains(m[1], ".digested") {
				plainScripts["js/"+m[1]] = "js/" + strings.TrimSuffix(e.Name(), ".js")
			}
		}
	})
	if real, ok := plainScripts[logical]; ok {
		return AssetPath(real)
	}
	return AssetPath(logical)
}

var (
	spriteSymbols     map[string]string
	spriteSymbolsOnce sync.Once
	symbolRe          = regexp.MustCompile(`(?s)<symbol id="([^"]+)"(.*?)</symbol>`)
)

// RawSVG is SvgSprite.raw_svg(name): the icon's symbol from the vendored
// sprite as an inline <svg>, "" for an icon the sprite lacks.
func RawSVG(name string) string {
	spriteSymbolsOnce.Do(func() {
		spriteSymbols = map[string]string{}
		m, err := loadMeta()
		if err != nil {
			return
		}
		raw, ok := readVendored("svg-sprite/svg--1-" + m.SVGSpriteVersion + ".js")
		if !ok {
			return
		}
		literal, _ := strings.CutPrefix(strings.TrimSpace(string(raw)), "window.__svg_sprite = ")
		var sprite string
		if json.Unmarshal([]byte(strings.TrimSuffix(literal, ";")), &sprite) != nil {
			return
		}
		for _, s := range symbolRe.FindAllStringSubmatch(sprite, -1) {
			spriteSymbols[s[1]] = `<svg id="` + s[1] + `"` + s[2] + `</svg>`
		}
	})
	symbol, ok := spriteSymbols[strings.TrimSpace(name)]
	if !ok {
		return ""
	}
	return `<svg class="fa d-icon svg-icon svg-node" aria-hidden="true">` + symbol + "</svg>\n"
}

// EmojiImage is Emoji.url_for(code) for a standard emoji the vendored set
// holds, "" for an unknown one (Emoji.exists?; aliases are not resolved):
// "name" or "name:tN" (a skin tone) with the emoji set and EMOJI_VERSION.
func EmojiImage(set, code string) string {
	name := code
	if base, tone, ok := strings.Cut(code, ":t"); ok && len(tone) == 1 && tone[0] >= '1' && tone[0] <= '6' {
		name = base + "/" + tone
	}
	if !exists("public/images/emoji/" + set + "/" + name + ".png") {
		return ""
	}
	return "/images/emoji/" + set + "/" + name + ".png?v=16"
}
