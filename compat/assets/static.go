// Derived from Discourse config/environments/production.rb, lib/middleware/enforce_hostname.rb and the Rack static file server it relies on (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"go.laravel.com/web"

	"app/resources/frontend"
)

const (
	immutableForAYear = "max-age=31556952, public, immutable" // immutable_for(1.year)
	noCache           = "no-cache, no-store"
)

// meta is resources/frontend/meta.json, written by cmd/vendorassets.
type meta struct {
	VendoredAt         string            `json:"vendored_at"`
	ThemeLastModified  map[string]string `json:"theme_last_modified"`
	SVGSpriteVersion   string            `json:"svg_sprite_version"`
	HighlightJSVersion string            `json:"highlight_js_version"`
	Stylesheets        []string          `json:"stylesheets"`
}

var (
	vendored     meta
	vendoredErr  error
	vendoredOnce sync.Once
)

func loadMeta() (*meta, error) {
	vendoredOnce.Do(func() {
		raw, err := fs.ReadFile(frontend.Files, "meta.json")
		if err != nil {
			vendoredErr = err
			return
		}
		vendoredErr = json.Unmarshal(raw, &vendored)
	})
	return &vendored, vendoredErr
}

// contentTypes are Rack::Mime's types for the vendored extensions (Rack has
// no .webp, which falls back to text/plain as on the reference).
var contentTypes = map[string]string{
	".js": "application/javascript", ".css": "text/css", ".json": "application/json", ".map": "application/json",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".svg": "image/svg+xml", ".ico": "image/vnd.microsoft.icon",
	".woff": "application/font-woff", ".woff2": "application/font-woff2", ".ttf": "application/octet-stream",
	".txt": "text/plain",
}

func contentType(name string) string {
	if t, ok := contentTypes[path.Ext(name)]; ok {
		return t
	}
	return "text/plain"
}

// readVendored reads a file of the vendored tree; ok is false for a path
// that is not a vendored file. Names go:embed refuses hold "%2A" for "*".
func readVendored(name string) ([]byte, bool) {
	name = strings.ReplaceAll(name, "*", "%2A")
	if !fs.ValidPath(name) {
		return nil, false
	}
	raw, err := fs.ReadFile(frontend.Files, name)
	return raw, err == nil
}

// Assets serves /assets/* (the Ember build): the .br sibling with
// Content-Encoding: br when the client accepts brotli, else the raw file.
// The reference's own static server sends no Cache-Control; production
// fronts it with a year of immutable caching, which Disgo sends itself.
func Assets(r *web.Request) *web.Response {
	name := "ember/assets/" + r.PathValue("path")
	raw, ok := readVendored(name)
	if !ok {
		return notFound()
	}
	res := web.Text(string(raw))
	if acceptsBrotli(r.Header.Get("Accept-Encoding")) {
		if br, ok := readVendored(name + ".br"); ok {
			res = web.Text(string(br)).WithHeader("Content-Encoding", "br")
		}
	}
	return staticHeaders(res, name).
		WithHeader("Vary", "accept-encoding").
		WithHeader("Cache-Control", immutableForAYear)
}

// acceptsBrotli reports whether an Accept-Encoding header lists br with a
// non-zero quality.
func acceptsBrotli(header string) bool {
	for _, part := range strings.Split(header, ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(coding), "br") {
			continue
		}
		q := strings.ReplaceAll(strings.TrimSpace(params), " ", "")
		return q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
	}
	return false
}

// Public serves the static files under public/<dir>: /images, /fonts and
// /javascripts.
func Public(dir string) web.Handler {
	return func(r *web.Request) *web.Response {
		name := "public/" + dir + "/" + r.PathValue("path")
		raw, ok := readVendored(name)
		if !ok {
			return notFound()
		}
		return staticHeaders(web.Text(string(raw)), name)
	}
}

func staticHeaders(res *web.Response, name string) *web.Response {
	res = res.WithHeader("Content-Type", contentType(name))
	if m, err := loadMeta(); err == nil && m.VendoredAt != "" {
		res = res.WithHeader("Last-Modified", m.VendoredAt)
	}
	return res
}

// notFound is the 404 the controllers raise (Discourse::NotFound).
func notFound() *web.Response {
	return web.Text("").WithStatus(http.StatusNotFound).
		WithHeader("Content-Type", "text/html; charset=utf-8").
		WithHeader("Cache-Control", noCache)
}

// notModified reports whether If-Modified-Since is at or after modified.
func notModified(r *web.Request, modified time.Time) bool {
	since, err := http.ParseTime(r.Header.Get("If-Modified-Since"))
	return err == nil && !modified.After(since)
}
