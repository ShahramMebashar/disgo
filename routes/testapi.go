//go:build disgotest

package routes

import (
	"net/http"
	"net/http/pprof"

	"go.laravel.com/routing"

	"app/compat/testapi"
)

func registerTestAPI(route *routing.Router) {
	route.Post("/__test/drain", testapi.Drain)
	route.Post("/__test/reset", testapi.Reset)
	route.Post("/__test/settings", testapi.Settings)
	route.Get("/__test/not-found-extras", testapi.NotFoundExtras)
	route.Get("/__test/build", testapi.Build)
	// Go profiles of the test build (Task 9b: profile before optimizing).
	route.Handle("GET /__test/pprof/profile", http.HandlerFunc(pprof.Profile))
	route.Handle("GET /__test/pprof/{name}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pprof.Handler(r.PathValue("name")).ServeHTTP(w, r)
	}))
}
