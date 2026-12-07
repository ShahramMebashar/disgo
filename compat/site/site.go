// Derived from Discourse app/controllers/site_controller.rb, app/models/site.rb and app/controllers/application_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package site ports Discourse's SiteController: /site.json and
// /site/basic-info.json for anonymous visitors.
package site

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/web"

	compatcategory "app/compat/category"
	compatrequest "app/compat/request"
	"app/domain/category"
	"app/domain/colorscheme"
	"app/domain/guardian"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/user"
	"app/services"
	"app/store/categories"
	store "app/store/site"
)

const (
	contentTypeJSON = "application/json; charset=utf-8"
	noStore         = "no-cache, no-store"
)

// request is the per-request state every action needs.
type request struct {
	ctx context.Context
	s   *settings.Settings
	g   *guardian.Guardian
}

func load(r *web.Request) (*request, error) {
	ctx := r.Context()
	s, err := compatrequest.Settings(ctx)
	if err != nil {
		return nil, err
	}
	return &request{ctx: ctx, s: s, g: guardian.New(guardian.Anonymous(s), s)}, nil
}

// respond renders JSON like the reference: no caching, and the
// Discourse-No-Onebox header while login is required (application_controller.rb:121).
func (q *request) respond(body []byte, status int) *web.Response {
	res := web.Text(string(body)).WithStatus(status).
		WithHeader("Content-Type", contentTypeJSON).WithHeader("Cache-Control", noStore)
	if q.s.Bool("login_required") {
		res = res.WithHeader("Discourse-No-Onebox", "1")
	}
	return res
}

// notLoggedIn is Discourse::NotLoggedIn rendered for a JSON request.
func (q *request) notLoggedIn() *web.Response {
	body, _ := rbjson.Encode(rbjson.Object{ // a static object always encodes
		{Key: "errors", Val: []string{tr(q.s, "not_logged_in")}}, {Key: "error_type", Val: "not_logged_in"},
	}, true)
	return q.respond(body, 403)
}

// wantsJSON is request.format.json? || request.xhr? || !request.get? from
// redirect_to_login_if_required (application_controller.rb:940-945).
func wantsJSON(r *web.Request) bool {
	return strings.HasSuffix(r.URL.Path, ".json") || strings.Contains(r.Header.Get("Accept"), "application/json") ||
		strings.EqualFold(r.Header.Get("X-Requested-With"), "XMLHttpRequest") || r.Method != "GET"
}

// redirectToLogin is ApplicationController#redirect_to_login's default
// branch (application_controller.rb:882-905): remember the URL in the
// destination_url cookie and redirect to /login. The auth_immediately
// branches are not modelled.
func redirectToLogin(r *web.Request) *web.Response { return RedirectToLogin(r) }

// RedirectToLogin is redirectToLogin for other controllers' HTML actions.
func RedirectToLogin(r *web.Request) *web.Response {
	base := strings.TrimSuffix(services.From(r.Context()).BaseURL, "/")
	return web.Text("").WithStatus(302).
		WithHeader("Location", base+"/login").
		WithHeader("Content-Type", "text/html; charset=utf-8").
		WithHeader("Cache-Control", noStore).
		WithHeader("Discourse-No-Onebox", "1").
		WithHeader("Set-Cookie", "destination_url="+url.QueryEscape(base+r.URL.RequestURI())+"; path=/; SameSite=Lax")
}

// Site ports SiteController#site (site_controller.rb:10-12). /site.json is
// not exempt from redirect_to_login_if_required.
func Site(r *web.Request) *web.Response {
	q, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	if q.g.LoginRequired() {
		if wantsJSON(r) {
			return q.notLoggedIn()
		}
		return redirectToLogin(r)
	}
	js, err := JSONFor(q.ctx, q.s, q.g)
	if err != nil {
		return web.Fail(err)
	}
	return q.respond([]byte(js), 200)
}

// JSONFor is Site.json_for(guardian) (site.rb:245-307) for an anonymous
// guardian: the login_required hash, else the SiteSerializer JSON cached in
// Redis and validated by the /site_json MessageBus seq and a version: the
// build revision (Services.Revision) plus store.DataVersion, which stands in for the reference's
// model callbacks (Site.clear_anon_cache!, Site.clear_cache). The categories
// cache is keyed by the same version.
func JSONFor(ctx context.Context, s *settings.Settings, g *guardian.Guardian) (string, error) {
	if g.LoginRequired() {
		hash, err := loginRequiredHash(ctx, s)
		if err != nil {
			return "", err
		}
		b, err := rbjson.Encode(hash, true)
		return string(b), err
	}
	suffix := ""
	if s.Bool("content_localization_enabled") {
		suffix = "_" + s.String("default_locale")
	}
	seq, err := store.SiteJSONSeq(ctx)
	if err != nil {
		return "", err
	}
	data, err := store.DataVersion(ctx)
	if err != nil {
		return "", err
	}
	version := services.From(ctx).Revision + ":" + data
	if js, ok, err := store.CachedSiteJSON(ctx, suffix, seq, version); err != nil || ok {
		return js, err
	}
	if s.Bool("wizard_enabled") && !s.Bool("bypass_wizard_check") { // include_wizard_required?
		if err := store.BypassWizardCheck(ctx); err != nil {
			return "", err
		}
	}
	d, err := loadSite(ctx, s, g, version)
	if err != nil {
		return "", err
	}
	b, err := rbjson.Encode(serialize(d), true) // MultiJson.dump of a serializer: ActiveSupport escaping (verified)
	if err != nil {
		return "", err
	}
	return string(b), store.StoreSiteJSON(ctx, suffix, string(b), seq, version)
}

// loginRequiredHash is site.rb:246-270.
func loginRequiredHash(ctx context.Context, s *settings.Settings) (rbjson.Object, error) {
	tos, err := policyURL(ctx, s, "tos_url", "tos_topic_id", "/tos")
	if err != nil {
		return nil, err
	}
	privacy, err := policyURL(ctx, s, "privacy_policy_url", "privacy_topic_id", "/privacy")
	if err != nil {
		return nil, err
	}
	fields, err := store.UserFields(ctx)
	if err != nil {
		return nil, err
	}
	o := rbjson.Object{{Key: "periods", Val: periods}, {Key: "filters", Val: filters},
		{Key: "anonymous_list_filters", Val: anonymousListFilters}, {Key: "user_fields", Val: userFields(fields)},
		{Key: "auth_providers", Val: authProviders(s)}, {Key: "full_name_required_for_signup", Val: fullNameRequired(s)},
		{Key: "full_name_visible_in_signup", Val: fullNameVisible(s)}}
	return append(o, rbjson.Member{Key: "tos_url", Val: nilIfEmpty(tos)},
		rbjson.Member{Key: "privacy_policy_url", Val: nilIfEmpty(privacy)},
		rbjson.Member{Key: "upcoming_changes_with_css", Val: upcomingWithCSS()}), nil
}

func nilIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// loadSite reads everything SiteSerializer needs (a Site object).
func loadSite(ctx context.Context, s *settings.Settings, g *guardian.Guardian, version string) (siteData, error) {
	d := siteData{s: s, g: g, locale: s.String("default_locale"), smtp: services.From(ctx).SMTPAddress != ""}
	all, err := categories.All(ctx, d.locale, version)
	if err != nil {
		return d, err
	}
	d.categories = visibleCategories(compatcategory.Context{Settings: s, Locale: d.locale}, g, all)
	steps := []func() error{
		func() (err error) {
			d.groups, err = store.VisibleGroups(ctx, !s.Bool("granular_anonymous_and_logged_in_groups_permissions"))
			return
		},
		func() (err error) { d.postFlags, err = store.Flags(ctx, false); return },
		func() (err error) { d.topicFlags, err = store.Flags(ctx, true); return },
		func() (err error) { d.themes, err = store.UserThemes(ctx, s.Int("default_theme_id")); return },
		func() (err error) { d.schemes, err = store.SelectableColorSchemes(ctx); return },
		func() error { return loadDefaultSchemes(ctx, s, &d) },
		func() (err error) { d.sidebar, err = store.PublicSidebarSections(ctx); return },
		func() (err error) { d.userFields, err = store.UserFields(ctx); return },
		func() error { return loadSystemAvatar(ctx, s, &d) },
		func() (err error) { d.linkIDs, err = store.TopicFeaturedLinkAllowedCategoryIDs(ctx); return },
		func() (err error) { d.tosURL, err = policyURL(ctx, s, "tos_url", "tos_topic_id", "/tos"); return },
		func() (err error) {
			d.privacyURL, err = policyURL(ctx, s, "privacy_policy_url", "privacy_topic_id", "/privacy")
			return
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return d, err
		}
	}
	return d, nil
}

func loadSystemAvatar(ctx context.Context, s *settings.Settings, d *siteData) error {
	if !s.Bool("show_user_menu_avatars") {
		return nil
	}
	system, err := store.SystemUser(ctx)
	if err != nil {
		return err
	}
	d.systemAvatar = user.AvatarTemplate(user.Context{Settings: s, Hostname: hostname(ctx, s)}, system)
	return nil
}

// hostname is Discourse.current_hostname: force_hostname, else the base URL's host.
func hostname(ctx context.Context, s *settings.Settings) string {
	if h := strings.TrimSpace(s.String("force_hostname")); h != "" {
		return h
	}
	if u, err := url.Parse(services.From(ctx).BaseURL); err == nil {
		return u.Hostname()
	}
	return ""
}

func loadDefaultSchemes(ctx context.Context, s *settings.Settings, d *siteData) error {
	theme, err := store.DefaultTheme(ctx, s.Int("default_theme_id"))
	if err != nil || theme == nil {
		return err
	}
	if d.light, err = store.ColorScheme(ctx, theme.ColorSchemeID); err != nil {
		return err
	}
	d.dark, err = store.ColorScheme(ctx, theme.DarkColorSchemeID)
	return err
}

// policyURL is Discourse.tos_url / privacy_policy_url (lib/discourse.rb:755-792).
func policyURL(ctx context.Context, s *settings.Settings, urlSetting, topicSetting, path string) (string, error) {
	if u := s.String(urlSetting); strings.TrimSpace(u) != "" {
		return u, nil
	}
	id := s.Int(topicSetting)
	if id <= 0 {
		return "", nil
	}
	ok, err := store.TopicExists(ctx, id)
	if err != nil || !ok {
		return "", err
	}
	return path, nil
}

// visibleCategories is Site#categories (site.rb:147-215) for an anonymous
// guardian: lazy loading is off, nothing is creatable, nothing is editable.
func visibleCategories(x compatcategory.Context, g *guardian.Guardian, all []category.Category) []rbjson.Object {
	var seen []category.Category
	withChildren := map[int64]bool{}
	for _, c := range all {
		if g.CanSeeSerializedCategory(c.ID, c.ReadRestricted) {
			seen = append(seen, c)
			if c.ParentCategoryID != 0 {
				withChildren[c.ParentCategoryID] = true
			}
		}
	}
	levels := anonNotificationLevels(x.Settings)
	byID := map[int64]bool{}
	for _, c := range seen {
		byID[c.ID] = true
	}
	var out []rbjson.Object
	for _, c := range seen {
		if c.ParentCategoryID != 0 && !byID[c.ParentCategoryID] {
			continue
		}
		o := compatcategory.Site(x, c)
		level, ok := levels[c.ID]
		if !ok {
			level = defaultNotificationLevel(x.Settings)
		}
		o.Set("notification_level", level)
		o.Set("has_children", withChildren[c.ID])
		o.Set("can_edit", g.CanEditSerializedCategory(c.ID, c.ReadRestricted))
		out = append(out, o)
	}
	return out
}

// NotificationLevels muted and regular (NotificationLevels.all).
const (
	levelMuted   = 0
	levelRegular = 1
)

// anonNotificationLevels is CategoryUser.notification_levels_for(nil).
func anonNotificationLevels(s *settings.Settings) map[int64]int {
	levels := map[int64]int{}
	for _, name := range []string{"default_categories_watching", "default_categories_tracking",
		"default_categories_watching_first_post", "default_categories_normal"} {
		for _, id := range splitIDs(s.String(name)) {
			levels[id] = levelRegular
		}
	}
	for _, id := range splitIDs(s.String("default_categories_muted")) {
		levels[id] = levelMuted
	}
	return levels
}

// defaultNotificationLevel is CategoryUser.default_notification_level.
func defaultNotificationLevel(s *settings.Settings) int {
	if s.Bool("mute_all_categories_by_default") {
		return levelMuted
	}
	return levelRegular
}

func splitIDs(v string) []int64 {
	var ids []int64
	for _, p := range strings.Split(v, "|") {
		if p == "" {
			continue
		}
		var n int64
		for _, c := range p {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int64(c-'0')
		}
		ids = append(ids, n)
	}
	return ids
}

// BasicInfo ports SiteController#basic_info (site_controller.rb:30-55),
// exempt from login_required.
func BasicInfo(r *web.Request) *web.Response {
	q, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	theme, err := store.DefaultTheme(q.ctx, q.s.Int("default_theme_id"))
	if err != nil {
		return web.Fail(err)
	}
	var scheme *colorscheme.Scheme
	if theme != nil {
		if scheme, err = store.ColorScheme(q.ctx, theme.ColorSchemeID); err != nil {
			return web.Fail(err)
		}
	}
	base := services.From(q.ctx).BaseURL
	o := rbjson.Object{
		{Key: "logo_url", Val: absolute(base, q.s.Computed("site_logo_url"))},
		{Key: "logo_small_url", Val: absolute(base, q.s.Computed("site_logo_small_url"))},
		{Key: "apple_touch_icon_url", Val: absolute(base, q.s.Computed("site_apple_touch_icon_url"))},
		{Key: "favicon_url", Val: absolute(base, q.s.Computed("site_favicon_url"))},
		{Key: "title", Val: q.s.String("title")},
		{Key: "description", Val: q.s.String("site_description")},
		{Key: "header_primary_color", Val: hexOr(scheme, "header_primary", "333333")},
		{Key: "header_background_color", Val: hexOr(scheme, "header_background", "ffffff")},
		{Key: "login_required", Val: q.s.Bool("login_required")},
		{Key: "locale", Val: q.s.String("default_locale")},
		{Key: "include_in_discourse_discover", Val: q.s.Bool("include_in_discourse_discover")},
	}
	if mobile := q.s.Computed("site_mobile_logo_url"); strings.TrimSpace(mobile) != "" {
		o = append(o, rbjson.Member{Key: "mobile_logo_url", Val: absolute(base, mobile)})
	}
	body, err := rbjson.Encode(o, true) // render json: (ActiveSupport to_json)
	if err != nil {
		return web.Fail(err)
	}
	return q.respond(body, 200)
}

// hexOr is ColorScheme.hex_for_name(name) || fallback.
func hexOr(scheme *colorscheme.Scheme, name, fallback string) string {
	if hex, ok := colorscheme.HexForName(scheme, name); ok {
		return hex
	}
	return fallback
}

// absolute is UrlHelper.absolute without a CDN: site-relative paths get the base URL.
func absolute(base, url string) string {
	if len(url) > 1 && url[0] == '/' && url[1] != '/' {
		return strings.TrimSuffix(base, "/") + url
	}
	return url
}

func tr(s *settings.Settings, key string) string {
	return i18n.T(s.String("default_locale"), key, nil)
}
