// Derived from Discourse app/controllers/about_controller.rb and app/views/about/index.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

// Package about ports Discourse's AboutController#index: the about JSON
// (AboutSerializer) and the page, whose content only crawlers get.
package about

import (
	"embed"
	"encoding/json"
	"strconv"
	"strings"
	"text/template"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/guardian"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/rburi"
	"app/domain/user"
	"app/services"
	"app/store/users"
)

const route = "about/index"

//go:embed templates/index.html
var templateFiles embed.FS

var indexTemplate = template.Must(template.ParseFS(templateFiles, "templates/index.html"))

// Index ports AboutController#index for an anonymous visitor: the about
// JSON, or the application layout with the page's meta data (and, for a
// crawler, the about content). While login is required
// redirect_to_login_if_required answers first.
func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		return web.Fail(err)
	}
	base := strings.TrimSuffix(services.From(ctx).BaseURL, "/")
	g := guardian.New(guardian.Anonymous(s), s)
	if g.LoginRequired() { // redirect_to_login_if_required, before the action's own redirect
		if request.FormatJSON(r) || request.XHR(r) {
			return exceptions.Respond(r, exceptions.Options{Route: route, NotLoggedIn: true})
		}
		return compatsite.RedirectToLogin(r)
	}
	snap, err := request.Snapshot(ctx)
	if err != nil {
		return web.Fail(err)
	}
	host := strings.TrimSpace(s.String("force_hostname"))
	if host == "" {
		host = request.HostOf(base)
	}
	a := &about{ctx: ctx, s: s, snap: snap, g: g, locale: s.String("default_locale"),
		avatar: user.Context{Settings: s, Hostname: host}}
	if request.FormatJSON(r) {
		return respondJSON(a)
	}
	return page(r, a)
}

// respondJSON is render_json_dump(AboutSerializer.new(@about, scope: guardian)).
func respondJSON(a *about) *web.Response {
	if err := a.loadStaff(); err != nil {
		return web.Fail(err)
	}
	if err := a.loadCategoryMods(); err != nil {
		return web.Fail(err)
	}
	stats, err := a.loadStats()
	if err != nil {
		return web.Fail(err)
	}
	o, err := a.JSON(stats)
	if err != nil {
		return web.Fail(err)
	}
	body, err := rbjson.Encode(o, true)
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(string(body))
	for _, h := range layout.DefaultHeaders(route) {
		res = res.WithHeader(h[0], h[1])
	}
	res = res.WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	return request.Finish(res, a.s)
}

// page is about/index.html.erb in the application layout.
func page(r *web.Request, a *about) *web.Response {
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	title := i18n.T(sh.Locale, "js.about.simple_title", nil) + " - " + a.s.String("title")
	description := a.s.String("site_description")
	content := layout.HTML("\n  \n\n")
	if sh.CrawlerLayout() {
		crawler, err := a.crawlerContent(sh)
		if err != nil {
			return web.Fail(err)
		}
		content = crawler + content
	}
	return sh.Respond(layout.Page{
		Route: route, Title: layout.Escape(title), Description: &description,
		Head:    "  " + sh.CrawlableMeta(layout.CrawlableMeta{Title: title, Description: description}) + "\n",
		Content: content,
	})
}

type staffItem struct{ Path, Avatar, Username, Name layout.HTML }

type statsRow struct {
	Label                 layout.HTML
	All, Day, Week, Month string
}

// crawlerContent is the template's crawler_layout? branch.
func (a *about) crawlerContent(sh *layout.Shell) (layout.HTML, error) {
	if err := a.loadStaff(); err != nil {
		return "", err
	}
	raw, err := a.loadStats()
	if err != nil {
		return "", err
	}
	var stats map[string]int64
	if err := json.Unmarshal([]byte(raw), &stats); err != nil {
		return "", err
	}
	t := func(key string, args map[string]any) layout.HTML { return layout.Escape(i18n.T(sh.Locale, key, args)) }
	items := func(list []users.AboutUser) []staffItem {
		out := make([]staffItem, len(list))
		for i, u := range list {
			path := layout.Escape("/u/" + rburi.EncodeComponent(strings.ToLower(u.Username)))
			out[i] = staffItem{Path: path, Username: layout.Escape(u.Username),
				Avatar: layout.Escape(smallAvatarURL(sh.BaseURL, user.AvatarTemplate(a.avatar,
					user.Avatar{ID: u.ID, Username: u.Username, UploadedAvatarID: u.UploadedAvatarID})))}
			if u.Name != nil && strings.TrimSpace(*u.Name) != "" && a.s.Bool("enable_names") {
				out[i].Name = layout.Escape(*u.Name)
			}
		}
		return out
	}
	// stats["topic_count"] and the like are keys the stats never have.
	cell := func(key string) string {
		if n, ok := stats[key]; ok {
			return strconv.FormatInt(n, 10)
		}
		return ""
	}
	row := func(label, name, all string) statsRow {
		return statsRow{Label: t("js.about."+label, nil), All: all,
			Day: cell(name + "_last_day"), Week: cell(name + "_7_days"), Month: cell(name + "_30_days")}
	}
	data := map[string]any{
		"Title": t("js.about.title", map[string]any{"title": a.s.String("title")}), "Description": layout.Escape(a.s.String("site_description")),
		"OurAdmins": t("js.about.our_admins", nil), "OurModerators": t("js.about.our_moderators", nil),
		"Admins": items(a.admins), "Moderators": items(a.moderators),
		"StatsTitle": t("js.about.stats", nil), "AllTime": t("js.about.stat.all_time", nil),
		"LastDay": t("js.about.stat.last_day", nil), "Last7Days": t("js.about.stat.last_7_days", nil),
		"Last30Days": t("js.about.stat.last_30_days", nil),
		"Rows": []statsRow{
			row("topic_count", "topics", cell("topic_count")), row("post_count", "posts", cell("post_count")),
			row("user_count", "users", cell("user_count")), row("active_user_count", "active_users", "&mdash;"),
			row("like_count", "likes", cell("like_count")),
		},
	}
	var b strings.Builder
	err = indexTemplate.Execute(&b, data)
	return layout.HTML(b.String()), err
}

// smallAvatarURL is User#small_avatar_url: the avatar template made
// absolute (UrlHelper.absolute), then schemaless, at size 45.
func smallAvatarURL(base, template string) string {
	u := template
	if len(u) > 1 && u[0] == '/' && u[1] != '/' {
		u = base + u
	}
	if l := strings.ToLower(u); strings.HasPrefix(l, "http:") {
		u = u[len("http:"):]
	} else if strings.HasPrefix(l, "https:") {
		u = u[len("https:"):]
	}
	return strings.ReplaceAll(u, "{size}", "45")
}
