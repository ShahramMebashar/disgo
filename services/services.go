package services

import (
	"context"
	"io/fs"
	"time"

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
	// LongPollingInterval is MessageBus.long_polling_interval
	// (GlobalSetting.long_polling_interval, 25 s): how long a poll with
	// nothing to deliver stays open. DISGO_LONG_POLLING_INTERVAL in ms.
	LongPollingInterval time.Duration
	// MessageBusMaxHeld caps the polls held open at once
	// (DISGO_MESSAGE_BUS_MAX_HELD, default 10000); beyond it a poll is
	// answered at once, as with Dont-Chunk.
	MessageBusMaxHeld int64
}

// New builds Services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	if err := loadServerStrings(locales); err != nil {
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
		Revision:            revision,
		ClusterName:         env.String("DISGO_CLUSTER_NAME", ""),
		BaseURL:             env.String("DISGO_BASE_URL", "http://localhost"),
		SMTPAddress:         env.String("DISCOURSE_SMTP_ADDRESS", ""),
		LongPollingInterval: time.Duration(env.Int("DISGO_LONG_POLLING_INTERVAL", 25000)) * time.Millisecond,
		MessageBusMaxHeld:   int64(env.Int("DISGO_MESSAGE_BUS_MAX_HELD", 10000)),
	}
}

// From returns the Services bound to ctx.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// locales holds the vendored server strings (resources/locales).
var locales fs.FS = resources.Locales

// loadServerStrings makes the vendored, rebranded server strings in fsys
// the default domain/i18n bundle. A failure stops startup.
func loadServerStrings(fsys fs.FS) error {
	rebrand, err := i18n.LoadRebrand(fsys, "rebrand.yaml")
	if err != nil {
		return err
	}
	b, err := i18n.Load(fsys, rebrand)
	if err != nil {
		return err
	}
	i18n.SetDefault(b)
	return nil
}
