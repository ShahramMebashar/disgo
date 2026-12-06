// Derived from Discourse app/controllers/application_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package request holds what the metadata and static handlers share: the
// site settings of the current request and the headers every
// ApplicationController action sends.
package request

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/web"

	"app/domain/settings"
	"app/services"
	storesettings "app/store/settings"
)

// Settings loads the current site's settings.
func Settings(ctx context.Context) (*settings.Settings, error) {
	snap, err := storesettings.Load(ctx, services.From(ctx).BaseURL)
	if err != nil {
		return nil, err
	}
	return settings.New(settings.Defs, snap, snap), nil
}

// Finish adds what ApplicationController#dont_cache_page adds to every
// action's response: Discourse-No-Onebox while login is required
// (application_controller.rb:117-123).
func Finish(res *web.Response, s *settings.Settings) *web.Response {
	if s.Bool("login_required") {
		res = res.WithHeader("Discourse-No-Onebox", "1")
	}
	return res
}

// Vary is the Vary header Rails adds to responses that depend on Accept.
const Vary = "Accept, X-Requested-With"

// Absolute is UrlHelper.absolute without a CDN: site-relative paths get the
// base URL.
func Absolute(base, u string) string {
	if len(u) > 1 && u[0] == '/' && u[1] != '/' {
		return strings.TrimSuffix(base, "/") + u
	}
	return u
}

// HostOf is URI.parse(u).host: "" for a URL that does not parse or has no
// host.
func HostOf(u string) string {
	parsed, err := url.Parse(u)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}
