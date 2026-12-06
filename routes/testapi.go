//go:build disgotest

package routes

import (
	"go.laravel.com/routing"

	"app/compat/testapi"
)

func registerTestAPI(route *routing.Router) {
	route.Post("/__test/drain", testapi.Drain)
	route.Post("/__test/reset", testapi.Reset)
	route.Post("/__test/settings", testapi.Settings)
}
