package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/compat/forums"
	"app/compat/locales"
	"app/compat/site"
)

// Bare registers routes outside the web/API stacks (no session, CSRF or prefix).
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/srv/status", forums.Status)
	route.Get("/extra-locales/{digest}/{locale}/{bundle}", locales.Show)
	route.Get("/site.json", site.Site)
	route.Get("/site", site.Site)
	route.Get("/site/basic-info.json", site.BasicInfo)
	route.Get("/site/basic-info", site.BasicInfo)
	registerTestAPI(route)
}
