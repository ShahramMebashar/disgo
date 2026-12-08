// Derived from Discourse app/controllers/application_controller.rb (build_not_found_page, rescue_discourse_actions, render_json_error), app/controllers/exceptions_controller.rb and app/views/exceptions/not_found.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

// Package exceptions renders Discourse's not-found and forbidden pages:
// the no_ember HTML page, the JSON error and the JSON error with the page
// as extras.html (topics#show).
package exceptions

import (
	"context"
	"embed"
	"net/http"
	"strings"
	"text/template"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/web"

	"app/compat/assets"
	compatcategory "app/compat/category"
	"app/compat/layout"
	"app/compat/request"
	"app/domain/category"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/store/categories"
	store "app/store/site"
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
	// InvalidParameters is Discourse::InvalidParameters' message: a 400
	// whose JSON type is invalid_parameters and whose page title is the
	// invalid_params message.
	InvalidParameters string
	// MarkdownAlternate is the raising action's markdown_alternate_url,
	// linked from the error page's head.
	MarkdownAlternate string
	// Canonical is the page's canonical URL when the raising action
	// changed params[:page] first; "" is default_canonical.
	Canonical string
	// CustomMessage is the exception's translated custom_message: the
	// JSON error and the page's heading.
	CustomMessage string
	// Group is the group a "not in group" InvalidAccess names.
	Group *Group
	// BodyClasses is body_classes for an error in the application layout
	// (the action's @category).
	BodyClasses string
}

// NotFound answers a request no route matches (ExceptionsController#not_found).
// The exceptions app sees the path /404, so only the Accept header or an
// XHR asks for JSON.
func NotFound(r *web.Request) *web.Response {
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	if request.AcceptsJSON(r) || request.XHR(r) {
		return jsonError(sh, Options{}, false)
	}
	return html(sh, Options{})
}

// Respond is rescue_discourse_actions for a not-found or forbidden error
// without permalinks: the JSON error for JSON and XHR requests, else the
// page in the no_ember layout (bootstrap_error_pages is off).
func Respond(r *web.Request, o Options) *web.Response {
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	return RespondShell(r, sh, o)
}

// RespondShell is Respond for an action that already loaded the shell.
func RespondShell(r *web.Request, sh *layout.Shell, o Options) *web.Response {
	if request.FormatJSON(r) || request.XHR(r) {
		return jsonError(sh, o, false)
	}
	return html(sh, o)
}

// HTML is the error page: InvalidAccess (a 403 an action raised after
// preload_json) renders in the application layout (include_ember), any
// other error in the no_ember layout.
func HTML(r *web.Request, o Options) *web.Response {
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	return html(sh, o)
}

func html(sh *layout.Shell, o Options) *web.Response {
	if o.InvalidParameters != "" {
		o.Status = http.StatusBadRequest
	}
	if o.Status == 0 {
		o.Status = http.StatusNotFound
	}
	body, err := Body(sh, o)
	if err != nil {
		return web.Fail(err)
	}
	title := layout.Escape(pageTitle(sh, o.Status)) + " - " + layout.Escape(sh.Settings.String("title"))
	if o.Status == http.StatusForbidden && o.Route != "" && !o.NotLoggedIn {
		return sh.Respond(layout.Page{Route: o.Route, Status: o.Status, Title: title, Head: errorHead, Content: body,
			Headers: o.Headers, MarkdownAlternate: o.MarkdownAlternate, Canonical: o.Canonical, BodyClasses: o.BodyClasses})
	}
	page := layout.NoEmberPage{
		Title:   title,
		Content: body, ContainerClass: "wrap not-found-container",
		Head:              errorHead,
		MarkdownAlternate: o.MarkdownAlternate, Canonical: o.Canonical,
	}
	if o.Route == "" { // the exceptions app renders a routing error at /404
		page.Canonical, page.Path = sh.BaseURL+"/404", "/404"
	}
	var b strings.Builder
	if err := sh.RenderNoEmber(&b, page); err != nil {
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
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	return jsonError(sh, o, extras)
}

// errorHead is exceptions/not_found's content_for(:head).
const errorHead layout.HTML = "  <meta id=\"discourse-error\" data-discourse-error=\"true\">\n"

func jsonError(sh *layout.Shell, o Options, extras bool) *web.Response {
	if o.Status == 0 {
		o.Status = http.StatusNotFound
	}
	typ, key := "not_found", "not_found"
	var args map[string]any
	switch {
	case o.NotLoggedIn:
		o.Status, typ, key = http.StatusForbidden, "not_logged_in", "not_logged_in"
	case o.InvalidParameters != "":
		o.Status, typ, key, args = http.StatusBadRequest, "invalid_parameters", "invalid_params", map[string]any{"message": o.InvalidParameters}
	case o.Status == http.StatusForbidden:
		typ, key = "invalid_access", "invalid_access"
	}
	message := i18n.T(sh.Locale, key, args)
	if o.CustomMessage != "" {
		message = o.CustomMessage
	}
	out := rbjson.Object{{Key: "errors", Val: []string{message}}, {Key: "error_type", Val: typ}}
	if extras {
		body, err := Body(sh, o)
		if err != nil {
			return web.Fail(err)
		}
		o.Headers = append(o.Headers, sh.NonceHeaders()...)
		var group any
		if o.Group != nil {
			group = o.Group.JSON
		}
		out = append(out, rbjson.Member{Key: "extras", Val: rbjson.Object{
			{Key: "title", Val: pageTitle(sh, o.Status)}, {Key: "html", Val: string(body)}, {Key: "group", Val: group},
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
	// GroupPath, GroupIcon and GroupButton are the membership button.
	GroupPath, GroupIcon, GroupButton string
}

type topicLists struct {
	TopViewed, Recent                  []string
	PopularTitle, RecentTitle, SeeMore string
}

// Body is build_not_found_page's exceptions/not_found template, without
// a layout.
func Body(sh *layout.Shell, o Options) (layout.HTML, error) {
	t := func(key string) string { return i18n.T(sh.Locale, key, nil) }
	title := layout.EscapeString(t("page_not_found.title"))
	switch {
	case o.CustomMessage != "":
		title = sanitizeText(o.CustomMessage)
	case o.InvalidParameters != "": // custom_message
		title = layout.EscapeString(i18n.T(sh.Locale, "invalid_params", map[string]any{"message": o.InvalidParameters}))
	case o.Status == http.StatusForbidden:
		title = layout.EscapeString(t("page_forbidden.title"))
	}
	data := notFound{
		Title: title, BaseURL: layout.EscapeString(sh.BaseURL), HouseIcon: assets.RawSVG("house"), Home: layout.EscapeString(t("page_not_found.home")),
		ShowSearch:  !sh.Settings.Bool("login_required") && sh.Guardian.CanSearch(),
		SearchTitle: layout.EscapeString(t("page_not_found.search_title")), Placeholder: layout.EscapeString(t("page_not_found.placeholder")),
		Slug: layout.EscapeString(o.Slug), SearchIcon: assets.RawSVG("magnifying-glass"), SearchButton: layout.EscapeString(t("page_not_found.search_button")),
		OnPopState: sh.PreloadScript("js/onpopstate-handler", false),
	}
	if g := o.Group; g != nil && (g.AllowMembershipRequests || g.PublicAdmission) {
		data.GroupPath, data.GroupIcon = layout.EscapeString("/groups/"+g.Name), assets.RawSVG("user-plus")
		data.GroupButton = layout.EscapeString(t("not_in_group.join_group"))
		if g.AllowMembershipRequests {
			data.GroupButton = layout.EscapeString(t("not_in_group.request_membership"))
		}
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
	return layout.HTML(b.String()), err
}

// topicsTTL is the reference's cache lifetime for the topics partial.
const topicsTTL = 10 * time.Minute

// topicsPartial is exceptions/_not_found_topics, cached for ten minutes per
// locale like the reference ("page_not_found_topics:<locale>"); the key
// also carries the data version, so category changes miss it.
func topicsPartial(sh *layout.Shell, t func(string) string) (string, error) {
	ctx := sh.Context()
	version, err := store.DataVersion(ctx)
	if err != nil {
		return "", err
	}
	key := "page_not_found_topics:" + sh.Locale + ":" + version
	return cache.Remember(ctx, key, topicsTTL, func(ctx context.Context) (string, error) {
		return renderTopics(ctx, sh, version, t)
	})
}

// renderTopics renders the month's top topics and the recent ones with
// their category badges.
func renderTopics(ctx context.Context, sh *layout.Shell, version string, t func(string) string) (string, error) {
	top, err := topics.TopViewed(ctx, sh.Guardian)
	if err != nil {
		return "", err
	}
	recent, err := topics.Recent(ctx, sh.Guardian)
	if err != nil {
		return "", err
	}
	all, err := categories.All(ctx, sh.Locale, version)
	if err != nil {
		return "", err
	}
	byID := make(map[int64]category.Category, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}
	emojiSet := sh.Settings.String("emoji_set")
	link := func(l topics.Link) string {
		out := `<a href="` + layout.EscapeString(l.RelativeURL()) + `">` + assets.CodesToImg(emojiSet, l.FancyTitle) + "</a>"
		if l.CategoryID != nil {
			if c, ok := byID[*l.CategoryID]; ok {
				out += compatcategory.Badge(c, byID, sh.Settings.Int("uncategorized_category_id"), emojiSet)
			}
		}
		return out
	}
	lists := topicLists{PopularTitle: layout.EscapeString(t("page_not_found.popular_topics")),
		RecentTitle: layout.EscapeString(t("page_not_found.recent_topics")), SeeMore: layout.EscapeString(t("page_not_found.see_more"))}
	discoverable := func(l topics.Link) bool {
		var c *category.Category
		if l.CategoryID != nil {
			if cat, ok := byID[*l.CategoryID]; ok {
				c = &cat
			}
		}
		return sh.Guardian.CanDiscoverTopic(l.Facts(c))
	}
	for _, l := range top {
		if discoverable(l) {
			lists.TopViewed = append(lists.TopViewed, link(l))
		}
	}
	for _, l := range recent {
		if discoverable(l) {
			lists.Recent = append(lists.Recent, link(l))
		}
	}
	var b strings.Builder
	err = topicsTemplate.Execute(&b, lists)
	return b.String(), err
}

var textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// sanitizeText is sanitize(message, tags: %w[a]) for a message that is
// text: Nokogiri escapes only &, < and > in text nodes.
func sanitizeText(s string) string { return textEscaper.Replace(s) }

// Routed is ExceptionsController#not_found routed at /404: it raises
// Discourse::NotFound inside a controller, so the page carries the
// controller's headers.
func Routed(r *web.Request) *web.Response {
	return Respond(r, Options{Route: "exceptions/not_found"})
}

// NotFoundBody is ExceptionsController#not_found_body (/404-body): the
// not-found page's body without a layout, with status 200, for the Ember
// app's 404 route.
func NotFoundBody(r *web.Request) *web.Response {
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	body, err := Body(sh, Options{Status: http.StatusOK})
	if err != nil {
		return web.Fail(err)
	}
	res := web.HTML(string(body)).WithHeader("Content-Type", "text/html; charset=utf-8")
	for _, h := range append(layout.DefaultHeaders("exceptions/not_found_body"), sh.NonceHeaders()...) {
		res = res.WithHeader(h[0], h[1])
	}
	return request.Finish(res, sh.Settings)
}
