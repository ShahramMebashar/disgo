package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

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
	route.Post("/srv/pv", pageview.Beacon)
	// The :size and :version segments carry the ".png" the reference routes as a format.
	route.Get("/letter_avatar_proxy/{version}/letter/{letter}/{color}/{size}", avatars.ProxyLetter)
	route.Get("/user_avatar/{hostname}/{username}/{size}/{version}", avatars.User)
	registerTestAPI(route)
}
