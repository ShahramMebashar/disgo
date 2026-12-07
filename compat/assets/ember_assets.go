// Derived from Discourse lib/ember_assets.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package assets serves the vendored frontend (ADR 0008): the Ember build
// and static files under /assets, /images, /fonts and /javascripts, and the
// controller-served compiled CSS, theme JS, SVG sprite and highlight.js
// bundle. It also reads the Ember manifest the layout builds script tags,
// modulepreloads and the import map from.
package assets

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"strings"
	"sync"

	"app/resources/frontend"
)

// manifestPath is frontend/discourse/dist/manifest/manifest.json in the
// vendored tree.
const manifestPath = "ember/manifest/manifest.json"

// Ember is the rolldown manifest of the Ember build (EmberAssets).
type Ember struct {
	chunks    map[string][]string
	importMap map[string]string
}

type manifest struct {
	Entrypoints        map[string]string `json:"entrypoints"`
	DynamicEntrypoints map[string]string `json:"dynamicEntrypoints"`
	Chunks             map[string]struct {
		Imports []string `json:"imports"`
	} `json:"chunks"`
	ImportMap map[string]string `json:"importMap"`
}

// EmberAssets loads the manifest at manifestPath on disk.
func EmberAssets(manifestPath string) (*Ember, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	return parseEmber(raw)
}

var (
	defaultEmber     *Ember
	defaultEmberErr  error
	defaultEmberOnce sync.Once
)

// Default is the vendored build's manifest, loaded once (the reference's
// production cache).
func Default() (*Ember, error) {
	defaultEmberOnce.Do(func() {
		raw, err := fs.ReadFile(frontend.Files, manifestPath)
		if err != nil {
			defaultEmberErr = err
			return
		}
		defaultEmber, defaultEmberErr = parseEmber(raw)
	})
	return defaultEmber, defaultEmberErr
}

// parseEmber precomputes EmberAssets.script_chunks and import_map.
func parseEmber(raw []byte) (*Ember, error) {
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	imports := make(map[string][]string, len(m.Chunks))
	for name, c := range m.Chunks {
		imports[name] = c.Imports
	}
	e := &Ember{chunks: map[string][]string{}, importMap: map[string]string{}}
	for _, entries := range []map[string]string{m.Entrypoints, m.DynamicEntrypoints} {
		for name, file := range entries {
			var chunks []string
			for _, f := range deepImports(file, imports, map[string]bool{}) {
				chunks = append(chunks, logicalName(f))
			}
			e.chunks[strings.TrimSuffix(name, ".js")] = chunks
		}
	}
	for stable, real := range m.ImportMap {
		e.importMap[logicalName(stable)] = logicalName(real)
	}
	return e, nil
}

// deepImports is EmberAssets.deep_imports_for: the chunk, then depth first
// its imports, each file once.
func deepImports(file string, imports map[string][]string, seen map[string]bool) []string {
	if seen[file] {
		return nil
	}
	seen[file] = true
	out := []string{file}
	for _, imp := range imports[file] {
		out = append(out, deepImports(imp, imports, seen)...)
	}
	return out
}

// logicalName is EmberAssets.logical_name: no "assets/" prefix, no ".js".
func logicalName(file string) string {
	return strings.TrimSuffix(strings.TrimPrefix(file, "assets/"), ".js")
}

// ScriptChunks is EmberAssets.script_chunks[entry]: the logical names of
// the entrypoint's chunk and everything it imports, nil for an unknown entry.
func (e *Ember) ScriptChunks(entry string) []string {
	return e.chunks[entry]
}

// ImportMap is EmberAssets.import_map: stable chunk names to the
// content-hashed ones (a copy).
func (e *Ember) ImportMap() map[string]string {
	return maps.Clone(e.importMap)
}

// AssetPath is script_asset_path without a CDN: the URL a logical chunk
// name is served at.
func AssetPath(logical string) string {
	return "/assets/" + logical + ".js"
}
