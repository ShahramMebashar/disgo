package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/compat/assets"
	"app/compat/avatars"
	"app/compat/forums"
	"app/compat/locales"
	"app/compat/metadata"
	"app/compat/pageview"
	"app/compat/robots"
	"app/compat/session"
	"app/compat/site"
	"app/compat/static"
)

// Bare registers routes outside the web/API stacks (no session, CSRF or prefix).
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/srv/status", forums.Status)
	route.Get("/extra-locales/{digest}/{locale}/{bundle}", locales.Show)
	route.Get("/site.json", site.Site)
	route.Get("/site", site.Site)
	route.Get("/site/basic-info.json", site.BasicInfo)
	route.Get("/site/basic-info", site.BasicInfo)
	route.Get("/manifest.webmanifest", metadata.Manifest)
	route.Get("/manifest.json", metadata.Manifest)
	route.Get("/opensearch.xml", metadata.Opensearch)
	route.Get("/robots.txt", robots.Index)
	route.Get("/favicon/proxied", static.Favicon)
	route.Get("/service-worker.js", static.ServiceWorker)
	route.Get("/session/csrf", session.CSRF)
	route.Get("/session/csrf.json", session.CSRF)
	pageview.Register(route)
	// The :size and :version segments carry the ".png" the reference routes as a format.
	route.Get("/letter_avatar_proxy/{version}/letter/{letter}/{color}/{size}", avatars.ProxyLetter)
	route.Get("/user_avatar/{hostname}/{username}/{size}/{version}", avatars.User)
	registerAssets(route)
	registerTestAPI(route)
}

// registerAssets serves the vendored frontend (ADR 0008). Rails routes
// "stylesheets/:name" with a .css format, "theme-javascripts/:digest" with
// .js, and "svg-sprite/:hostname/svg-:theme_id-:version.js"; each segment
// here keeps its suffix and the handlers apply the constraints.
func registerAssets(route *routing.Router) {
	route.Handle("GET /assets/{path...}", assets.Assets)
	route.Handle("GET /images/{path...}", assets.Public("images"))
	route.Handle("GET /fonts/{path...}", assets.Public("fonts"))
	route.Handle("GET /javascripts/{path...}", assets.Public("javascripts"))
	route.Get("/stylesheets/{name}", assets.Stylesheet)
	route.Get("/theme-javascripts/{digest}", assets.ThemeJavascript)
	route.Get("/svg-sprite/{hostname}/{file}", assets.SVGSprite)
	route.Get("/highlight-js/{hostname}/{file}", assets.HighlightJS)
}
