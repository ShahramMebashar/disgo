// Derived from Discourse config/environments/production.rb, lib/middleware/enforce_hostname.rb and the Rack static file server it relies on (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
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
	// AssetVersion is Discourse.assets_digest and LetterAvatarVersion
	// LetterAvatar.version, both computed at runtime by the reference and
	// read off its layout when vendoring.
	AssetVersion        string `json:"asset_version"`
	LetterAvatarVersion string `json:"letter_avatar_version"`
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
// that is not a vendored file.
func readVendored(name string) ([]byte, bool) {
	name, ok := vendoredName(name)
	if !ok {
		return nil, false
	}
	raw, err := fs.ReadFile(frontend.Files, name)
	return raw, err == nil
}

// vendoredName maps a request path to its name in the tree: go:embed refuses
// "*", which is stored as "%2A".
func vendoredName(name string) (string, bool) {
	name = strings.ReplaceAll(name, "*", "%2A")
	return name, fs.ValidPath(name)
}

var (
	mtimes     map[string]int64
	mtimesOnce sync.Once
)

// mtime is the file's mtime in the reference image (mtimes.json), zero when
// unknown.
func mtime(name string) time.Time {
	mtimesOnce.Do(func() {
		raw, err := fs.ReadFile(frontend.Files, "mtimes.json")
		if err == nil {
			_ = json.Unmarshal(raw, &mtimes)
		}
	})
	if unix, ok := mtimes[name]; ok {
		return time.Unix(unix, 0)
	}
	return time.Time{}
}

// Assets serves /assets/* (the Ember build) like the reference's static
// server: the .br sibling with Content-Encoding: br when the client accepts
// brotli, else the raw file, varying on Accept-Encoding. The reference
// sends no Cache-Control; its production nginx adds a year of immutable
// caching, which Disgo sends itself (ADR 0008).
var Assets = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	name := "ember/assets/" + r.PathValue("path")
	h := w.Header()
	h.Set("Vary", "accept-encoding") // the reference's spelling
	h.Set("Cache-Control", immutableForAYear)
	served := name
	if acceptsBrotli(r.Header.Get("Accept-Encoding")) && exists(name) && exists(name+".br") {
		served = name + ".br"
		h.Set("Content-Encoding", "br")
	}
	if !serveFile(w, r, served, contentType(name)) {
		h.Del("Content-Encoding")
		h.Del("Vary")
		writeNotFound(w)
	}
})

// Public serves the static files under public/<dir>: /images, /fonts and
// /javascripts.
func Public(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := "public/" + dir + "/" + r.PathValue("path")
		if !serveFile(w, r, name, contentType(name)) {
			writeNotFound(w)
		}
	})
}

func exists(name string) bool {
	name, ok := vendoredName(name)
	if !ok {
		return false
	}
	info, err := fs.Stat(frontend.Files, name)
	return err == nil && !info.IsDir()
}

// serveFile answers with http.ServeContent straight from the embedded file
// (no copy): Content-Length, Last-Modified (the reference mtime),
// If-Modified-Since and byte ranges, as Rack's file server does. It reports
// false when name is not a vendored file.
func serveFile(w http.ResponseWriter, r *http.Request, name, ctype string) bool {
	embedded, ok := vendoredName(name)
	if !ok {
		return false
	}
	f, err := frontend.Files.Open(embedded)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	content, seekable := f.(io.ReadSeeker)
	if err != nil || info.IsDir() || !seekable {
		return false
	}
	w.Header().Set("Content-Type", ctype)
	if w.Header().Get("Content-Encoding") != "" {
		w = &lengthWriter{ResponseWriter: w, size: info.Size()}
	}
	http.ServeContent(w, r, "", mtime(embedded), content)
	return true
}

// lengthWriter adds the Content-Length http.ServeContent leaves out when a
// Content-Encoding is set; the reference sends it for the .br variant too.
type lengthWriter struct {
	http.ResponseWriter
	size int64
}

func (w *lengthWriter) WriteHeader(code int) {
	h := w.Header()
	switch {
	case h.Get("Content-Length") != "":
	case code == http.StatusOK:
		h.Set("Content-Length", strconv.FormatInt(w.size, 10))
	case code == http.StatusPartialContent:
		var first, last, total int64
		if n, _ := fmt.Sscanf(h.Get("Content-Range"), "bytes %d-%d/%d", &first, &last, &total); n == 3 {
			h.Set("Content-Length", strconv.FormatInt(last-first+1, 10))
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func writeNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", noCache)
	w.WriteHeader(http.StatusNotFound)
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
