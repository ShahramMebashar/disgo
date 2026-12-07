package feature_test

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"app/resources/frontend"
	"app/tests"
)

const immutable = "max-age=31556952, public, immutable"

type frontendMeta struct {
	ThemeLastModified  map[string]string `json:"theme_last_modified"`
	SVGSpriteVersion   string            `json:"svg_sprite_version"`
	HighlightJSVersion string            `json:"highlight_js_version"`
	Stylesheets        []string          `json:"stylesheets"`
}

func vendoredMeta(t *testing.T) frontendMeta {
	t.Helper()
	raw, err := fs.ReadFile(frontend.Files, "meta.json")
	if err != nil {
		t.Fatal(err)
	}
	var m frontendMeta
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func vendoredFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := fs.ReadFile(frontend.Files, path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// Reference curl /stylesheets/common_<digest>.css (oracle): text/css under
// immutable caching with CORS open, inline disposition, StylesheetCache's
// created_at as Last-Modified; the target without a digest serves the latest.
//
// parity:route:GET /stylesheets/:name.:format
// parity:action:stylesheets#show
func TestStylesheetServedImmutable(t *testing.T) {
	c := tests.New(t)
	for _, name := range vendoredMeta(t).Stylesheets {
		r := c.Get("/stylesheets/"+name+".css?__ws=localhost").AssertOK().
			AssertHeader("Content-Type", "text/css").
			AssertHeader("Cache-Control", immutable).
			AssertHeader("Access-Control-Allow-Origin", "*").
			AssertHeader("Content-Disposition", `inline; filename="`+name+`.css"; filename*=UTF-8''`+name+".css")
		if r.Header.Get("Last-Modified") == "" || r.Header.Get("Set-Cookie") != "" {
			t.Errorf("%s: Last-Modified %q, Set-Cookie %q", name, r.Header.Get("Last-Modified"), r.Header.Get("Set-Cookie"))
		}
		if r.Body != vendoredFile(t, "css/"+name+".css") {
			t.Errorf("%s: body differs from the vendored CSS", name)
		}
	}
	c.Get("/stylesheets/common.css").AssertOK().AssertHeader("Content-Type", "text/css")
	c.Get("/stylesheets/common_" + strings.Repeat("0", 40) + ".css").AssertStatus(404)
	c.Get("/stylesheets/nope.css").AssertStatus(404)
	c.Get("/stylesheets/Common.css").AssertStatus(404)
}

// Reference curl /theme-javascripts/<digest>.js: the Foundation theme's JS,
// text/javascript, JavascriptCache's updated_at as Last-Modified; unknown
// digests are 404.
//
// parity:route:GET /theme-javascripts/:digest.:format
// parity:action:theme_javascripts#show
func TestThemeJavascriptServed(t *testing.T) {
	c := tests.New(t)
	m := vendoredMeta(t)
	if len(m.ThemeLastModified) == 0 {
		t.Fatal("no vendored theme JS")
	}
	for digest, lm := range m.ThemeLastModified {
		r := c.Get("/theme-javascripts/"+digest+".js?__ws=localhost").AssertOK().
			AssertHeader("Content-Type", "text/javascript").
			AssertHeader("Cache-Control", immutable).
			AssertHeader("Last-Modified", lm).
			AssertHeader("Access-Control-Allow-Origin", "*")
		if r.Body != vendoredFile(t, "theme/"+digest+".js") {
			t.Error("body differs from the vendored theme JS")
		}
		c.WithHeader("If-Modified-Since", lm).Get("/theme-javascripts/" + digest + ".js").AssertStatus(304)
	}
	c.Get("/theme-javascripts/" + strings.Repeat("0", 40) + ".js").AssertStatus(404)
	c.Get("/theme-javascripts/abc.js").AssertStatus(404)
}

// Reference curl /svg-sprite/localhost/svg--1-<version>.js: the sprite as
// application/javascript, a Last-Modified ten years back; a stale version
// redirects to the current path.
//
// parity:route:GET /svg-sprite/:hostname/svg-:theme_id-:version.js
// parity:action:svg_sprite#show
func TestSVGSpriteServed(t *testing.T) {
	c := tests.New(t)
	v := vendoredMeta(t).SVGSpriteVersion
	r := c.Get("/svg-sprite/localhost/svg--1-"+v+".js").AssertOK().
		AssertHeader("Content-Type", "application/javascript; charset=utf-8").
		AssertHeader("Cache-Control", immutable).
		AssertHeader("Access-Control-Allow-Origin", "*")
	if !strings.HasPrefix(r.Body, "window.__svg_sprite = ") || r.Body != vendoredFile(t, "svg-sprite/svg--1-"+v+".js") {
		t.Error("body is not the vendored sprite")
	}
	if !strings.HasSuffix(r.Header.Get("Last-Modified"), " GMT") {
		t.Errorf("Last-Modified %q", r.Header.Get("Last-Modified"))
	}
	c.Get("/svg-sprite/localhost/svg--1-"+strings.Repeat("0", 40)+".js").AssertStatus(302).
		AssertHeader("Location", "http://localhost/svg-sprite/localhost/svg--1-"+v+".js")
	c.Get("/svg-sprite/localhost/svg--1-short.js").AssertStatus(404)
}

// Reference curl /highlight-js/localhost/<version>.js: the bundle for the
// default highlighted_languages; another version redirects.
//
// parity:route:GET /highlight-js/:hostname/:version.js
// parity:action:highlight_js#show
func TestHighlightJSServed(t *testing.T) {
	c := tests.New(t)
	v := vendoredMeta(t).HighlightJSVersion
	r := c.Get("/highlight-js/localhost/"+v+".js").AssertOK().
		AssertHeader("Content-Type", "application/javascript; charset=utf-8").
		AssertHeader("Cache-Control", immutable).
		AssertHeader("Access-Control-Allow-Origin", "*")
	if r.Body != vendoredFile(t, "highlight-js/"+v+".js") {
		t.Error("body is not the vendored bundle")
	}
	c.Get("/highlight-js/localhost/abc.js").AssertStatus(302).
		AssertHeader("Location", "http://localhost/highlight-js/localhost/"+v+".js")
}

// /assets/* negotiates brotli: Accept-Encoding: br gets the .br sibling with
// Content-Encoding: br, anything else the raw file; both vary on the encoding.
func TestAssetsBrotliNegotiation(t *testing.T) {
	c := tests.New(t)
	const chunk = "js/discourse-b1w9vrqr.digested.js"
	raw, br := vendoredFile(t, "ember/assets/"+chunk), vendoredFile(t, "ember/assets/"+chunk+".br")
	r := c.WithHeader("Accept-Encoding", "gzip, deflate, br").Get("/assets/"+chunk).AssertOK().
		AssertHeader("Content-Encoding", "br").
		AssertHeader("Content-Type", "application/javascript").
		AssertHeader("Vary", "accept-encoding").
		AssertHeader("Cache-Control", immutable)
	if r.Body != br {
		t.Error("br body differs from the vendored .br")
	}
	r = c.WithHeader("Accept-Encoding", "gzip").Get("/assets/"+chunk).AssertOK().
		AssertHeader("Vary", "accept-encoding")
	if r.Header.Get("Content-Encoding") != "" || r.Body != raw {
		t.Errorf("raw: Content-Encoding %q, body equal %v", r.Header.Get("Content-Encoding"), r.Body == raw)
	}
	c.Get("/assets/js/nope.js").AssertStatus(404)
	c.Get("/assets/../meta.json").AssertStatus(404)
}

// /images, /fonts and /javascripts are plain static files; the kept logo
// paths serve Disgo's image, not the reference's.
func TestStaticImagesAndFonts(t *testing.T) {
	c := tests.New(t)
	c.Get("/fonts/InterVariable.woff2?v=0.0.19").AssertOK().AssertHeader("Content-Type", "application/font-woff2")
	c.Get("/images/lock.svg").AssertOK().AssertHeader("Content-Type", "image/svg+xml")
	c.Get("/images/emoji/twitter/smile.png?v=16").AssertOK().AssertHeader("Content-Type", "image/png")
	c.Get("/javascripts/embed.js").AssertOK().AssertHeader("Content-Type", "application/javascript")
	logo := c.Get("/images/discourse-logo-sketch.png").AssertOK().AssertHeader("Content-Type", "image/png")
	if logo.Body != vendoredFile(t, "public/images/discourse-logo-sketch.png") || len(logo.Body) == 69835 {
		t.Error("logo is not the Disgo placeholder")
	}
	c.Get("/images/nope.png").AssertStatus(404)
}

// vendoredMtime is the reference image's mtime of a vendored file, as an
// HTTP date (Rack's static Last-Modified).
func vendoredMtime(t *testing.T, path string) string {
	t.Helper()
	var mtimes map[string]int64
	if err := json.Unmarshal([]byte(vendoredFile(t, "mtimes.json")), &mtimes); err != nil {
		t.Fatal(err)
	}
	unix, ok := mtimes[path]
	if !ok {
		t.Fatalf("no mtime for %s", path)
	}
	return time.Unix(unix, 0).UTC().Format(http.TimeFormat)
}

// Static files behave like Rack's file server: the reference image's mtime
// as Last-Modified, Content-Length, If-Modified-Since → 304 and byte ranges
// (206) over the chosen encoding.
func TestStaticFilesServeRangesAndConditionals(t *testing.T) {
	c := tests.New(t)
	const chunk = "js/chunk-0nk97b1p.digested.js"
	raw, br := vendoredFile(t, "ember/assets/"+chunk), vendoredFile(t, "ember/assets/"+chunk+".br")
	lm := vendoredMtime(t, "ember/assets/"+chunk)
	r := c.WithHeader("Accept-Encoding", "identity").Get("/assets/"+chunk).AssertOK().
		AssertHeader("Last-Modified", lm).
		AssertHeader("Content-Length", strconv.Itoa(len(raw)))
	if r.Body != raw {
		t.Error("identity body differs")
	}
	c.WithHeader("Accept-Encoding", "br").Get("/assets/"+chunk).AssertOK().
		AssertHeader("Content-Length", strconv.Itoa(len(br))).
		AssertHeader("Last-Modified", vendoredMtime(t, "ember/assets/"+chunk+".br"))
	part := c.WithHeader("Range", "bytes=0-9").Get("/assets/"+chunk).AssertStatus(206).
		AssertHeader("Content-Range", "bytes 0-9/"+strconv.Itoa(len(raw)))
	if part.Body != raw[:10] {
		t.Errorf("range body %q", part.Body)
	}
	brPart := c.WithHeader("Accept-Encoding", "br").WithHeader("Range", "bytes=0-9").Get("/assets/"+chunk).AssertStatus(206).
		AssertHeader("Content-Encoding", "br")
	if brPart.Body != br[:10] {
		t.Error("br range body differs")
	}
	c.WithHeader("If-Modified-Since", lm).Get("/assets/" + chunk).AssertStatus(304)

	const img = "images/lock.svg"
	imgLM := vendoredMtime(t, "public/"+img)
	c.Get("/"+img).AssertOK().
		AssertHeader("Last-Modified", imgLM).
		AssertHeader("Content-Length", strconv.Itoa(len(vendoredFile(t, "public/"+img))))
	c.WithHeader("If-Modified-Since", imgLM).Get("/" + img).AssertStatus(304)
	c.WithHeader("Range", "bytes=0-9").Get("/" + img).AssertStatus(206)
}
