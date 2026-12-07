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

// Settings is the current site's settings (SiteSetting).
func Settings(ctx context.Context) (*settings.Settings, error) {
	snap, err := Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	return snap.Settings(), nil
}

type memoKey struct{}

type memo struct{ snap *storesettings.Snapshot }

// Memo gives the request one settings snapshot, so its reads share a
// single fingerprint check.
var Memo = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	*r.Request = *r.Request.WithContext(context.WithValue(r.Context(), memoKey{}, &memo{}))
	return next(r)
})

// Snapshot is the shared settings snapshot, checked once per request.
func Snapshot(ctx context.Context) (*storesettings.Snapshot, error) {
	m, _ := ctx.Value(memoKey{}).(*memo)
	if m != nil && m.snap != nil {
		return m.snap, nil
	}
	snap, err := storesettings.Current(ctx, services.From(ctx).BaseURL)
	if err != nil {
		return nil, err
	}
	if m != nil {
		m.snap = snap
	}
	return snap, nil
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
