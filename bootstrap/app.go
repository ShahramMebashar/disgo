package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/compat/anoncache"
	"app/compat/request"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
)

// defaultProxies is ActionDispatch::RemoteIp::TRUSTED_PROXIES: the loopback
// and private ranges whose X-Forwarded-* headers the reference believes.
var defaultProxies = []string{"127.0.0.0/8", "::1/128", "fc00::/7", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

// trustedProxies is the list of proxies whose X-Forwarded-* headers are
// believed: TRUSTED_PROXIES (comma-separated IPs or CIDRs, "*", or "none" to
// trust nobody), else the reference's default.
func trustedProxies(env *config.Env) []string {
	value, set := env.Lookup("TRUSTED_PROXIES")
	switch {
	case !set:
		return defaultProxies
	case strings.EqualFold(value, "none"):
		return nil
	}
	return env.List("TRUSTED_PROXIES")
}

// Options returns the application options.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Bare:     routes.Bare,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = trustedProxies(config.ReadEnv("."))
			// Rack order: the nonce injectors wrap the anonymous cache, so a
			// cached page still gets fresh per-response values.
			m.Global.Append(testMiddleware...)
			m.Global.Append(request.Memo, anoncache.Injector, anoncache.Middleware)
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:       []db.Driver{postgres.Driver},
		QueryListener: queryListener,
		Migrations:    migrations.All,
		Schema:        schema.Dumps,
		Seeders:       seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
