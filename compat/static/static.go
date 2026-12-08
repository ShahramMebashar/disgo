// Derived from Discourse app/controllers/static_controller.rb and app/views/static/service-worker.js.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

// Package static ports the StaticController actions Disgo serves itself: the
// proxied favicon and the service worker.
package static

import (
	_ "embed"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/request"
	"app/domain/settings"
	"app/services"
)

//go:embed default-favicon.png
var defaultFavicon string

// serviceWorker is the service-worker.js.erb output with the bundled chat
// plugin's extension appended (the plugin registers it whether or not chat
// is enabled), %BASE_URL% standing for Discourse.base_url.
//
//go:embed service-worker.js
var serviceWorker string

// sketchFavicon is Disgo's placeholder mark (cmd/vendorassets placeholder,
// the rebranded logo_small) at 32x32: what the reference serves from the
// sketch logo upload's 32x32 optimized image.
//
//go:embed sketch-favicon.png
var sketchFavicon string

// sketchLogoID is SiteIconManager::SKETCH_LOGO_ID.
const sketchLogoID = -6

// Favicon ports StaticController#favicon (static_controller.rb:198-224).
// SiteIconManager.favicon is the first of favicon, large_icon and
// logo_small, else the sketch logo (fallback_to_sketch); the sketch logo is
// served from Disgo's own mark, cached for a year. M1 has no upload store,
// so any other upload gets the default favicon, as the reference does when
// it cannot download one.
func Favicon(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	var res *web.Response
	if id := faviconUpload(s); id == 0 || id == sketchLogoID {
		res = web.Text(sketchFavicon).
			WithHeader("Cache-Control", "max-age=31556952, public, immutable").
			WithHeader("Expires", time.Now().UTC().AddDate(1, 0, 0).Format(http.TimeFormat)).
			WithHeader("Last-Modified", "Sat, 01 Jan 2000 00:00:00 GMT")
	} else {
		res = web.Text(defaultFavicon)
	}
	res = res.WithHeader("Content-Type", "image/png; charset=utf-8").
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Vary", request.Vary)
	return request.Finish(res, s)
}

// faviconUpload is the upload id SiteIconManager.favicon resolves from the
// settings (0 for none).
func faviconUpload(s *settings.Settings) int64 {
	for _, name := range []string{"favicon", "large_icon", "logo_small"} {
		if id := s.Int(name); id != 0 {
			return id
		}
	}
	return 0
}

// ServiceWorker ports StaticController#service_worker_asset
// (static_controller.rb:249-260).
func ServiceWorker(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	base := strings.TrimSuffix(services.From(r.Context()).BaseURL, "/")
	res := web.Text(strings.ReplaceAll(serviceWorker, "%BASE_URL%", base)).
		WithHeader("Content-Type", "text/javascript; charset=utf-8").
		WithHeader("Cache-Control", "max-age=31556952, public, immutable").
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Vary", request.Vary)
	return request.Finish(res, s)
}
