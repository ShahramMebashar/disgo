// Derived from Discourse app/controllers/application_controller.rb (build_not_found_page, rescue_discourse_actions, render_json_error), app/controllers/exceptions_controller.rb and app/views/exceptions/not_found.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package exceptions renders Discourse's not-found and forbidden pages:
// the no_ember HTML page, the JSON error and the JSON error with the page
// as extras.html (topics#show).
package exceptions

import (
	"embed"
	"net/http"
	"strings"
	"text/template"

	"go.laravel.com/web"

	"app/compat/assets"
	compatcategory "app/compat/category"
	"app/compat/layout"
	"app/compat/request"
	"app/domain/category"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/store/categories"
	"app/store/topics"
)

//go:embed templates/*.html
var templateFiles embed.FS

var (
	notFoundTemplate = template.Must(template.ParseFS(templateFiles, "templates/not_found.html"))
	topicsTemplate   = template.Must(template.ParseFS(templateFiles, "templates/not_found_topics.html"))
)

// Options are build_not_found_page's options.
type Options struct {
	// Status is 404, or 403 for a forbidden page.
	Status int
	// Route is the X-Discourse-Route of the action that raised; "" is a
	// routing error, which Rails answers without the controller headers.
	Route string
	// Slug is @slug: params[:slug] or params[:id] with "-" as " ", the
	// search box's value.
	Slug string
	// Headers are extra response headers the action set before raising.
	Headers [][2]string
	// NotLoggedIn is Discourse::NotLoggedIn (403, not_logged_in).
	NotLoggedIn bool
}

// NotFound answers a request no route matches (ExceptionsController#not_found).
// The exceptions app sees the path /404, so only the Accept header or an
// XHR asks for JSON.
func NotFound(r *web.Request) *web.Response {
	if request.AcceptsJSON(r) || request.XHR(r) {
		return JSON(r, Options{Status: http.StatusNotFound}, false)
	}
	return HTML(r, Options{Status: http.StatusNotFound})
}

// Respond is rescue_discourse_actions for a not-found or forbidden error
// without permalinks: the JSON error for JSON and XHR requests, else the
// page in the no_ember layout (bootstrap_error_pages is off).
func Respond(r *web.Request, o Options) *web.Response {
	if o.Status == 0 {
		o.Status = http.StatusNotFound
	}
	if request.JSONFormat(r) || request.XHR(r) {
		return JSON(r, o, false)
	}
	return HTML(r, o)
}

// HTML is the error page in the no_ember layout.
func HTML(r *web.Request, o Options) *web.Response {
	if o.Status == 0 {
		o.Status = http.StatusNotFound
	}
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	body, err := Body(sh, o)
	if err != nil {
		return web.Fail(err)
	}
	var b strings.Builder
	canonical := ""
	if o.Route == "" { // the exceptions app renders the routing error at /404
		canonical = sh.BaseURL + "/404"
	}
	err = sh.RenderNoEmber(&b, layout.NoEmberPage{Canonical: canonical,
		Title: esc(pageTitle(sh, o.Status)) + " - " + esc(sh.Settings.String("title")), Content: body,
		Head:           "  <meta id=\"discourse-error\" data-discourse-error=\"true\">\n",
		ContainerClass: "wrap not-found-container",
	})
	if err != nil {
		return web.Fail(err)
	}
	res := web.HTML(b.String()).WithStatus(o.Status)
	for _, h := range sh.ControllerHeaders(o.Route) {
		res = res.WithHeader(h[0], h[1])
	}
	for _, h := range o.Headers {
		res = res.WithHeader(h[0], h[1])
	}
	return request.Finish(res, sh.Settings)
}

// JSON is render_json_error for the error; extras adds the page as
// extras.html, as topics#show and categories#find_by_slug do.
func JSON(r *web.Request, o Options, extras bool) *web.Response {
	if o.Status == 0 {
		o.Status = http.StatusNotFound
	}
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	typ, key := "not_found", "not_found"
	switch {
	case o.NotLoggedIn:
		o.Status, typ, key = http.StatusForbidden, "not_logged_in", "not_logged_in"
	case o.Status == http.StatusForbidden:
		typ, key = "invalid_access", "invalid_access"
	}
	out := rbjson.Object{{Key: "errors", Val: []string{i18n.T(sh.Locale, key, nil)}}, {Key: "error_type", Val: typ}}
	if extras {
		body, err := Body(sh, o)
		if err != nil {
			return web.Fail(err)
		}
		out = append(out, rbjson.Member{Key: "extras", Val: rbjson.Object{
			{Key: "title", Val: pageTitle(sh, o.Status)}, {Key: "html", Val: body}, {Key: "group", Val: nil},
		}})
	}
	b, err := rbjson.Encode(out, false) // MultiJson.dump
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(string(b)).WithStatus(o.Status)
	if o.Route != "" {
		for _, h := range layout.DefaultHeaders(o.Route) {
			res = res.WithHeader(h[0], h[1])
		}
	} else { // the exceptions app's JSON answer
		res = res.WithHeader("Vary", request.Vary).WithHeader("X-Permitted-Cross-Domain-Policies", "none").
			WithHeader("Referrer-Policy", "strict-origin-when-cross-origin")
	}
	res = res.WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	for _, h := range o.Headers {
		res = res.WithHeader(h[0], h[1])
	}
	return request.Finish(res, sh.Settings)
}

// pageTitle is error_page_title.
func pageTitle(sh *layout.Shell, status int) string {
	if status == http.StatusForbidden {
		return i18n.T(sh.Locale, "js.errors.reasons.forbidden", nil)
	}
	return i18n.T(sh.Locale, "page_not_found.page_title", nil)
}

type notFound struct {
	Title, BaseURL, HouseIcon, Home                          string
	ShowSearch                                               bool
	SearchTitle, Placeholder, Slug, SearchIcon, SearchButton string
	OnPopState, Topics                                       string
}

type topicLists struct {
	TopViewed, Recent                  []string
	PopularTitle, RecentTitle, SeeMore string
}

// Body is build_not_found_page's exceptions/not_found template, without
// a layout.
func Body(sh *layout.Shell, o Options) (string, error) {
	t := func(key string) string { return i18n.T(sh.Locale, key, nil) }
	title := t("page_not_found.title")
	if o.Status == http.StatusForbidden {
		title = t("page_forbidden.title")
	}
	data := notFound{
		Title: title, BaseURL: esc(sh.BaseURL), HouseIcon: assets.RawSVG("house"), Home: esc(t("page_not_found.home")),
		ShowSearch:  !sh.Settings.Bool("login_required") && sh.Guardian.CanSearch(),
		SearchTitle: esc(t("page_not_found.search_title")), Placeholder: esc(t("page_not_found.placeholder")),
		Slug: esc(o.Slug), SearchIcon: assets.RawSVG("magnifying-glass"), SearchButton: esc(t("page_not_found.search_button")),
		OnPopState: sh.PreloadScript("js/onpopstate-handler", false),
	}
	if !sh.Settings.Bool("login_required") {
		lists, err := topicsPartial(sh, t)
		if err != nil {
			return "", err
		}
		data.Topics = lists
	}
	var b strings.Builder
	err := notFoundTemplate.Execute(&b, data)
	return b.String(), err
}

// topicsPartial is exceptions/_not_found_topics: the month's top topics
// and the recent ones, with their category badges. The reference caches it
// for ten minutes per locale; Disgo renders it per request.
func topicsPartial(sh *layout.Shell, t func(string) string) (string, error) {
	ctx := sh.Context()
	top, err := topics.TopViewed(ctx, sh.Guardian)
	if err != nil {
		return "", err
	}
	recent, err := topics.Recent(ctx, sh.Guardian)
	if err != nil {
		return "", err
	}
	all, err := categories.Load(ctx)
	if err != nil {
		return "", err
	}
	byID := make(map[int64]category.Category, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}
	link := func(l topics.Link) string {
		emojiSet := sh.Settings.String("emoji_set")
		out := `<a href="` + esc(l.RelativeURL()) + `">` + assets.CodesToImg(emojiSet, l.FancyTitle) + "</a>"
		if l.CategoryID != nil {
			if c, ok := byID[*l.CategoryID]; ok {
				out += compatcategory.Badge(c, byID, sh.Settings.Int("uncategorized_category_id"), emojiSet)
			}
		}
		return out
	}
	lists := topicLists{PopularTitle: esc(t("page_not_found.popular_topics")),
		RecentTitle: esc(t("page_not_found.recent_topics")), SeeMore: esc(t("page_not_found.see_more"))}
	for _, l := range top {
		lists.TopViewed = append(lists.TopViewed, link(l))
	}
	for _, l := range recent {
		lists.Recent = append(lists.Recent, link(l))
	}
	var b strings.Builder
	err = topicsTemplate.Execute(&b, lists)
	return b.String(), err
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// esc is ERB::Util.html_escape.
func esc(s string) string { return escaper.Replace(s) }
