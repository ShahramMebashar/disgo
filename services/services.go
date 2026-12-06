package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/domain/i18n"
	"app/resources"
)

// Services holds application-wide dependencies.
type Services struct {
	ClusterName string
}

// New builds Services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	if err := loadServerStrings(); err != nil {
		panic("disgo: cannot start: loading the vendored server strings (resources/locales): " + err.Error())
	}
	return Services{ClusterName: env.String("DISGO_CLUSTER_NAME", "")}
}

// From returns the Services bound to ctx.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// loadServerStrings makes the vendored, rebranded server strings the default
// domain/i18n bundle. A failure stops startup.
func loadServerStrings() error {
	rebrand, err := i18n.LoadRebrand(resources.Locales, "rebrand.yaml")
	if err != nil {
		return err
	}
	b, err := i18n.Load(resources.Locales, rebrand)
	if err != nil {
		return err
	}
	i18n.SetDefault(b)
	return nil
}
