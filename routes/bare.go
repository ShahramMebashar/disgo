package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/compat/forums"
	"app/compat/locales"
)

// Bare registers routes outside the web/API stacks (no session, CSRF or prefix).
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/srv/status", forums.Status)
	route.Get("/extra-locales/{digest}/{locale}/{bundle}", locales.Show)
	registerTestAPI(route)
}
