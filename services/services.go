package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/buildinfo"
	"app/domain/i18n"
	"app/resources"
)

// Services holds application-wide dependencies.
type Services struct {
	ClusterName string
	// BaseURL is Discourse.base_url_no_prefix: scheme and host of absolute URLs.
	BaseURL string
	// SMTPAddress is GlobalSetting.smtp_address (DISCOURSE_SMTP_ADDRESS).
	SMTPAddress string
	// Revision identifies the build (Discourse.git_version): buildinfo.Revision.
	Revision string
}

// New builds Services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	if err := loadServerStrings(); err != nil {
		panic("disgo: cannot start: loading the vendored server strings (resources/locales): " + err.Error())
	}
	revision := buildinfo.Revision()
	if revision == "" {
		if env.String("APP_ENV", "production") == "production" {
			panic("disgo: cannot start: no build revision; build with -ldflags \"-X app/buildinfo.Commit=$(git describe --always --dirty)\" or from a git checkout")
		}
		revision = "dev"
	}
	return Services{
		Revision:    revision,
		ClusterName: env.String("DISGO_CLUSTER_NAME", ""),
		BaseURL:     env.String("DISGO_BASE_URL", "http://localhost"),
		SMTPAddress: env.String("DISCOURSE_SMTP_ADDRESS", ""),
	}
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
