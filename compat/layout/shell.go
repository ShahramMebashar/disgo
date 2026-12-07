// Derived from Discourse app/helpers/application_helper.rb and app/controllers/application_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/web"

	"app/compat/anoncache"
	"app/compat/assets"
	"app/compat/request"
	"app/domain/colorscheme"
	"app/domain/guardian"
	"app/domain/settings"
	"app/services"
	storesettings "app/store/settings"
	store "app/store/site"
)

// Shell is what every layout reads besides the page: the request, the
// site's settings, the default theme and its palettes, and the vendored
// build. Anonymous visitors only: no user, no user palette or theme choice.
type Shell struct {
	ctx      context.Context
	req      *web.Request
	Settings *settings.Settings
	snap     *storesettings.Snapshot
	Guardian *guardian.Guardian
	// Crawler is use_crawler_layout?: actions render their crawler
	// branches and the response says X-Discourse-Crawler-View.
	Crawler bool
	// crawlerLayout is set_layout == "crawler".
	crawlerLayout bool
	// BaseURL is Discourse.base_url (no subfolder support).
	BaseURL string
	// Hostname is Discourse.current_hostname.
	Hostname string
	Locale   string
	Nonce    string
	// noncePlaceholder: Nonce is a placeholder (a cacheable request).
	noncePlaceholder bool
	// trackView is the track-view session id placeholder.
	trackView string
	// ThemeID is the resolved theme (SiteSetting.default_theme_id; -1 is
	// the Foundation system theme), 0 without a theme.
	ThemeID   int64
	themeName string
	// light and dark are the theme's palettes; nil light means the base
	// palette. darkID is -1 without a dark palette.
	light, dark *colorscheme.Scheme
	lightID     int64
	darkID      int64
	Assets      *assets.Layout
}

// Load reads the shell for an anonymous request.
func Load(r *web.Request) (*Shell, error) {
	ctx := r.Context()
	base := strings.TrimSuffix(services.From(ctx).BaseURL, "/")
	snap, err := request.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	s := snap.Settings()
	nonce, placeholder, err := newNonce(ctx)
	if err != nil {
		return nil, err
	}
	trackView, err := anoncache.TrackViewPlaceholder()
	if err != nil {
		return nil, err
	}
	a, err := assets.LayoutAssets()
	if err != nil {
		return nil, err
	}
	sh := &Shell{ctx: ctx, req: r, Settings: s, snap: snap, Guardian: guardian.New(guardian.Anonymous(s), s),
		BaseURL: base, Hostname: hostname(s, base), Locale: s.String("default_locale"), Nonce: nonce,
		noncePlaceholder: placeholder, trackView: trackView,
		lightID: -1, darkID: -1, Assets: a}
	sh.Crawler = request.Crawler(r, s)
	sh.crawlerLayout = request.CrawlerLayout(r, sh.Crawler)
	return sh, sh.loadTheme()
}

// loadTheme resolves the default theme and its palettes (scheme_id,
// dark_scheme_id in application_helper.rb:1029-1083).
func (sh *Shell) loadTheme() error {
	theme, err := store.DefaultTheme(sh.ctx, sh.Settings.Int("default_theme_id"))
	if err != nil || theme == nil {
		return err
	}
	sh.ThemeID, sh.themeName = theme.ID, theme.Name
	if theme.ColorSchemeID != nil {
		sh.lightID = *theme.ColorSchemeID
		if sh.light, err = store.ColorScheme(sh.ctx, theme.ColorSchemeID); err != nil {
			return err
		}
	}
	if theme.DarkColorSchemeID != nil {
		sh.darkID = *theme.DarkColorSchemeID
		sh.dark, err = store.ColorScheme(sh.ctx, theme.DarkColorSchemeID)
	}
	return err
}

// hostname is Discourse.current_hostname: force_hostname, else the base URL's host.
func hostname(s *settings.Settings, base string) string {
	if h := strings.TrimSpace(s.String("force_hostname")); h != "" {
		return h
	}
	if u, err := url.Parse(base); err == nil {
		return u.Hostname()
	}
	return ""
}

// lightHex is light_color_hex_for_name: ColorScheme.hex_for_name with the
// theme's light palette, else the default theme's, else the base palette.
func (sh *Shell) lightHex(name string) string {
	hex, _ := colorscheme.HexForName(sh.light, name)
	return hex
}

// darkHex is dark_color_hex_for_name.
func (sh *Shell) darkHex(name string) string {
	if sh.dark == nil {
		return sh.lightHex(name)
	}
	hex, _ := colorscheme.HexForName(sh.dark, name)
	return hex
}

// darkScheme is dark_color_scheme?: the light palette is itself dark.
func (sh *Shell) darkScheme() bool {
	if sh.light == nil {
		return false
	}
	dark := sh.light.IsDark()
	return dark != nil && *dark
}

// forcedMode is the forced_color_mode cookie an anonymous visitor may set:
// "light", "dark" or "" (forced_light_mode?, forced_dark_mode?).
func (sh *Shell) forcedMode() string {
	if sh.darkScheme() {
		return ""
	}
	switch c := sh.req.CookieValue("forced_color_mode"); {
	case c == "light":
		return "light"
	case c == "dark" && sh.darkID != -1:
		return "dark"
	}
	return ""
}

// lightMedia is light_elements_media_query.
func (sh *Shell) lightMedia() string {
	switch sh.forcedMode() {
	case "light":
		return "all"
	case "dark":
		return "none"
	}
	return "(prefers-color-scheme: light)"
}

// darkMedia is dark_elements_media_query.
func (sh *Shell) darkMedia() string {
	switch sh.forcedMode() {
	case "light":
		return "none"
	case "dark":
		return "all"
	}
	return "(prefers-color-scheme: dark)"
}

// SmallAvatarURL is User#small_avatar_url made absolute as the profile
// view uses it (get_absolute_image_url): the template at size 45.
func (sh *Shell) SmallAvatarURL(template string) string {
	return sh.absoluteImage(sh.absolute(strings.ReplaceAll(template, "{size}", "45")))
}

// Context is the request context.
func (sh *Shell) Context() context.Context { return sh.ctx }

// fullURL is GlobalPath#full_cdn_url.
func (sh *Shell) fullURL(u string) string { return sh.snap.FullURL(u) }
