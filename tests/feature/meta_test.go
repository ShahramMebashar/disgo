package feature_test

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "meta", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func setSetting(t *testing.T, c *laraveltest.Client, name, value string) {
	t.Helper()
	mustExec(t, c.Context(), `delete from site_settings where name = ?`, name)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values (?, 1, ?, now(), now())`, name, value)
}

// Reference curl http://localhost:9292/manifest.webmanifest and /manifest.json
// (basic fixture): application/manifest+json, max-age=60 private, Vary.
//
// parity:route:GET /manifest.webmanifest
// parity:action:metadata#manifest
func TestManifest(t *testing.T) {
	c := tests.New(t)
	seedBasicSettings(t, c.Context())
	want := golden(t, "manifest.json")
	for _, path := range []string{"/manifest.webmanifest", "/manifest.json"} {
		r := c.Get(path).AssertOK().
			AssertHeader("Content-Type", "application/manifest+json; charset=utf-8").
			AssertHeader("Cache-Control", "max-age=60, private").
			AssertHeader("Vary", "Accept, X-Requested-With")
		if r.Body != want {
			t.Errorf("%s\n got %s\nwant %s", path, r.Body, want)
		}
		if len(r.Header.Values("Set-Cookie")) != 0 {
			t.Errorf("%s sets cookies: %v", path, r.Header.Values("Set-Cookie"))
		}
	}
}

// display is "browser" when the user agent matches pwa_display_browser_regex;
// short_name is short_title, else title.truncate(12, separator: " ").
//
// parity:action:metadata#manifest
func TestManifestDisplayAndShortName(t *testing.T) {
	c := tests.New(t)
	setSetting(t, c, "title", "A Very Long Forum Title")
	setSetting(t, c, "pwa_display_browser_regex", "Firefox")
	got := c.WithHeader("User-Agent", "Mozilla/5.0 Firefox/120").Get("/manifest.webmanifest").AssertOK().Body
	if !strings.Contains(got, `"short_name":"A Very Long"`) || !strings.Contains(got, `"display":"browser"`) {
		t.Errorf("manifest = %s", got)
	}
	if !strings.Contains(got, `"icons":[]`) {
		t.Errorf("no manifest icon expected: %s", got)
	}
	setSetting(t, c, "short_title", "Short")
	got = c.Get("/manifest.webmanifest").AssertOK().Body
	if !strings.Contains(got, `"short_name":"Short"`) || !strings.Contains(got, `"display":"standalone"`) {
		t.Errorf("manifest = %s", got)
	}
}

// Reference: /opensearch.xml is application/xml, max-age=60 private, no Vary;
// /opensearch (no format) is a 404 (constraints: { format: :xml }).
//
// parity:route:GET /opensearch
// parity:action:metadata#opensearch
func TestOpensearch(t *testing.T) {
	c := tests.New(t)
	seedBasicSettings(t, c.Context())
	r := c.Get("/opensearch.xml").AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertHeader("Cache-Control", "max-age=60, private")
	if r.Body != golden(t, "opensearch.xml") {
		t.Errorf("opensearch.xml\n got %s\nwant %s", r.Body, golden(t, "opensearch.xml"))
	}
	c.Get("/opensearch").AssertStatus(404)
}

// A .ico favicon gets the 16x16 image/vnd.microsoft.icon element.
//
// parity:action:metadata#opensearch
func TestOpensearchIconFavicon(t *testing.T) {
	c := tests.New(t)
	mustExec(t, c.Context(), `insert into uploads (id, user_id, original_filename, filesize, url, sha1, extension, created_at, updated_at)
		values (9, -1, 'f.ico', 1, '/uploads/default/original/1X/f.ico', 'a', 'ico', now(), now())`)
	setSetting(t, c, "favicon", "9")
	got := c.Get("/opensearch.xml").AssertOK().Body
	want := `<Image height="16" width="16" type="image/vnd.microsoft.icon">http://localhost/uploads/default/original/1X/f.ico</Image>`
	if !strings.Contains(got, want) {
		t.Errorf("opensearch = %s\nwant %s", got, want)
	}
}

// Reference curl /robots.txt (basic fixture). Default blocked agents, the
// Sitemap line; no cookies; no-cache.
//
// parity:route:GET /robots.txt
// parity:action:robots_txt#index
func TestRobotsTxtDefault(t *testing.T) {
	c := tests.New(t)
	r := c.Get("/robots.txt").AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertHeader("Cache-Control", "no-cache, no-store").
		AssertHeader("Vary", "Accept, X-Requested-With")
	if r.Body != golden(t, "robots.txt") {
		t.Errorf("robots.txt\n got %q\nwant %q", r.Body, golden(t, "robots.txt"))
	}
}

// parity:action:robots_txt#index
func TestRobotsTxtVariants(t *testing.T) {
	c := tests.New(t)
	setSetting(t, c, "login_required", "t")
	got := c.Get("/robots.txt").AssertOK().Body
	if strings.Contains(got, "Sitemap:") || !strings.Contains(got, "User-agent: mauibot") {
		t.Errorf("login_required robots.txt = %q", got)
	}

	setSetting(t, c, "login_required", "f")
	setSetting(t, c, "allowed_crawler_user_agents", "Googlebot|Bingbot")
	got = c.Get("/robots.txt").AssertOK().Body
	if !strings.Contains(got, "User-agent: Googlebot\nDisallow: /admin/\nDisallow: /auth/\nDisallow: /assets/js/browser-update*.js\nDisallow: /email/\nDisallow: /session\nDisallow: /user-api-key\nDisallow: /*?api_key*\nDisallow: /*?*api_key*\n\n\nUser-agent: Bingbot\nDisallow: /admin/") ||
		!strings.Contains(got, "User-agent: *\nDisallow: /\n\n\n") || strings.Contains(got, "mauibot") {
		t.Errorf("allowed_crawler_user_agents robots.txt = %q", got)
	}

	setSetting(t, c, "allow_index_in_robots_txt", "f")
	got = c.Get("/robots.txt").AssertOK().Body
	if want := "User-agent: googlebot\nAllow: /\nDisallow: /uploads/*\n\nUser-agent: *\nDisallow: /\n\n"; got != want {
		t.Errorf("no_index robots.txt = %q, want %q", got, want)
	}

	setSetting(t, c, "overridden_robots_txt", "User-agent: *\nDisallow: /x")
	c.Get("/robots.txt").AssertOK().AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("User-agent: *\nDisallow: /x")
}

// Without a favicon, large_icon or logo_small upload the favicon is the
// sketch logo (upload -6) at 32x32, cached for a year (SiteIconManager's
// fallback_to_sketch): Disgo serves its own mark there. Another upload
// needs the upload store, so the default favicon is served as the
// reference does when it cannot download one.
//
// parity:route:GET /favicon/proxied
// parity:action:static#favicon
func TestFaviconProxiedServesTheSketchMark(t *testing.T) {
	c := tests.New(t)
	r := c.Get("/favicon/proxied").AssertOK().
		AssertHeader("Content-Type", "image/png; charset=utf-8").
		AssertHeader("Cache-Control", "max-age=31556952, public, immutable").
		AssertHeader("Last-Modified", "Sat, 01 Jan 2000 00:00:00 GMT").
		AssertHeader("Access-Control-Allow-Origin", "*")
	cfg, err := png.DecodeConfig(strings.NewReader(r.Body))
	if err != nil || cfg.Width != 32 || cfg.Height != 32 {
		t.Fatalf("favicon %dx%d %v, want a 32x32 PNG", cfg.Width, cfg.Height, err)
	}
	if r.Header.Get("Expires") == "" {
		t.Error("no Expires")
	}
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('favicon', 18, '42', now(), now())`)
	r = c.Get("/favicon/proxied").AssertOK().AssertHeader("Content-Type", "image/png; charset=utf-8")
	if len(r.Body) != 3917 || r.Header.Get("Cache-Control") == "max-age=31556952, public, immutable" {
		t.Errorf("an uploaded favicon: %d bytes, Cache-Control %q; want the uncached 3917 byte default", len(r.Body), r.Header.Get("Cache-Control"))
	}
}

// parity:route:GET /service-worker.js
// parity:action:static#service_worker_asset
func TestServiceWorker(t *testing.T) {
	r := tests.New(t).Get("/service-worker.js").AssertOK().
		AssertHeader("Content-Type", "text/javascript; charset=utf-8").
		AssertHeader("Cache-Control", "max-age=31556952, public, immutable").
		AssertHeader("Access-Control-Allow-Origin", "*")
	for _, want := range []string{"fetch('http://localhost/push_notifications/subscribe'", "var SHARE_TARGET_PATH = '/share-target';", "Chat quick reply failed"} {
		if !strings.Contains(r.Body, want) {
			t.Errorf("service worker lacks %q", want)
		}
	}
	if strings.Contains(r.Body, "{{") || strings.Contains(r.Body, "<%") {
		t.Error("service worker has unrendered template tags")
	}
}
