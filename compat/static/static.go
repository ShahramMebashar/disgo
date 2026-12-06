// Derived from Discourse app/controllers/static_controller.rb and app/views/static/service-worker.js.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package static ports the StaticController actions Disgo serves itself: the
// proxied favicon and the service worker.
package static

import (
	_ "embed"
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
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

// Favicon ports StaticController#favicon (static_controller.rb:198-224) for
// a site without a favicon file on disk: M1 has no upload store, so the
// default favicon is served, as the reference does when the file cannot be
// downloaded.
func Favicon(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(defaultFavicon).
		WithHeader("Content-Type", "image/png; charset=utf-8").
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Vary", request.Vary)
	return request.Finish(res, s)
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
