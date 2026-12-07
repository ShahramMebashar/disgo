// Derived from Discourse app/controllers/topics_controller.rb (show, posts, post_ids, redirect_to_correct_topic, slugs_do_not_match, track_visit_to_topic, perform_show_response, hide_inaccessible_topic_when_detailed_404_disabled), app/controllers/application_controller.rb (add_topic_noindex_header, redirect_to_login_if_required) and config/routes.rb (the t/ routes) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package topics ports Discourse's TopicsController for anonymous
// visitors: the topic page (JSON and HTML with the topic_<id> preload),
// the post stream's posts and post ids, and the canonical-URL redirects.
package topics

import (
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/anoncache"
	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/guardian"
	"app/domain/settings"
	"app/domain/topicview"
	"app/services"
	store "app/store/posts"
)

// lastPostNumber is the post number the t/.../last routes pass.
const lastPostNumber = 99_999_999

// params are the routed path parameters.
type params struct {
	action string // show, posts, post_ids
	// id is params[:id] (the t/:id route), topicID params[:topic_id].
	id, topicID, slug, postNumber string
	hasSlug                       bool
	json                          bool
	print                         bool
}

var digits = regexp.MustCompile(`\A\d+\z`)

// route parses a /t/... path as config/routes.rb's t/ routes do; ok is
// false for a path no ported route matches.
func route(path string) (p params, ok bool) {
	rest := strings.TrimPrefix(path, "/t/")
	if rest == path || rest == "" {
		return p, false
	}
	if s, found := strings.CutSuffix(rest, ".json"); found {
		rest, p.json = s, true
	}
	seg := strings.Split(rest, "/")
	if slices.Contains(seg, "") {
		return p, false
	}
	p.action = "show"
	switch len(seg) {
	case 1:
		p.id = seg[0]
		return p, true
	case 2:
		return route2(p, seg[0], seg[1])
	case 3:
		if !digits.MatchString(seg[1]) {
			return p, false
		}
		p.slug, p.hasSlug, p.topicID = seg[0], true, seg[1]
		return routeTail(p, seg[2])
	}
	return p, false
}

// route2 is the two-segment routes: t/:topic_id/posts, t/:topic_id/post_ids,
// t/:topic_id/:post_number, t/:topic_id/last and t/:slug/:topic_id.
func route2(p params, a, b string) (params, bool) {
	switch {
	case digits.MatchString(a) && (b == "posts" || b == "post_ids"):
		p.action, p.topicID, p.json = b, a, true
		return p, true
	case digits.MatchString(a) && (digits.MatchString(b) || b == "last"):
		p.topicID = a
		return routeTail(p, b)
	case digits.MatchString(b):
		p.slug, p.hasSlug, p.topicID = a, true, b
		return p, true
	}
	return p, false
}

// routeTail is a trailing :post_number, last or print segment.
func routeTail(p params, s string) (params, bool) {
	switch {
	case digits.MatchString(s):
		p.postNumber = s
	case s == "last":
		p.postNumber = strconv.Itoa(lastPostNumber)
	case s == "print" && p.hasSlug:
		p.print = true
	default:
		return p, false
	}
	return p, true
}

// handler is one request to a TopicsController action.
type handler struct {
	r    *web.Request
	p    params
	s    *settings.Settings
	g    *guardian.Guardian
	json bool
	base string
}

// Route answers the t/ routes: topics#show, topics#posts and
// topics#post_ids; any other t/ path is a routing error.
func Route(r *web.Request) *web.Response {
	p, ok := route(r.URL.Path)
	if !ok {
		return exceptions.NotFound(r)
	}
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	h := &handler{r: r, p: p, s: s, g: guardian.New(guardian.Anonymous(s), s),
		json: p.json || jsonFormat(r),
		base: strings.TrimSuffix(services.From(r.Context()).BaseURL, "/")}
	if h.g.LoginRequired() { // redirect_to_login_if_required
		if h.json || p.action != "show" {
			return h.fail(failure{notLoggedIn: true})
		}
		return compatsite.RedirectToLogin(r)
	}
	switch p.action {
	case "posts":
		return h.posts()
	case "post_ids":
		return h.postIDs()
	}
	return h.show()
}

func (h *handler) routeName() string { return "topics/" + h.p.action }

// failure is an exception an action raises.
type failure struct {
	notLoggedIn bool
	forbidden   bool
	// extras adds the page as extras.html (topics#show's JSON errors).
	extras bool
}

func (h *handler) fail(f failure) *web.Response {
	o := exceptions.Options{Route: h.routeName(), NotLoggedIn: f.notLoggedIn}
	if f.forbidden {
		o.Status = http.StatusForbidden
	}
	if h.p.action == "show" {
		o.MarkdownAlternate = h.markdownAlternate()
		// show sets params[:page] to an integer before it can raise, so
		// default_canonical keeps it.
		o.Canonical = h.base + h.r.URL.Path + "?page=" + strconv.FormatInt(toI(h.r.URL.Query().Get("page")), 10)
		if h.p.slug != "" {
			o.Slug = strings.ReplaceAll(h.p.slug, "-", " ")
		} else if h.p.id != "" {
			o.Slug = strings.ReplaceAll(h.p.id, "-", " ")
		}
	}
	if h.json || request.XHR(h.r) { // show_json_errors
		return exceptions.JSON(h.r, o, f.extras && !f.notLoggedIn)
	}
	return exceptions.HTML(h.r, o)
}

// notFound is Discourse::NotFound for the action.
func (h *handler) notFound() *web.Response { return h.fail(failure{extras: h.p.action == "show"}) }

// jsonFormat is request.format.json? as Rails resolves it: the extension,
// else the Accept header's first type, which an XHR request is trusted
// with even when it looks like a browser's (valid_accept_header).
func jsonFormat(r *web.Request) bool {
	if ext := path.Ext(r.URL.Path); ext != "" {
		return ext == ".json"
	}
	accept := r.Header.Get("Accept")
	if !request.XHR(r) || accept == "" {
		return request.AcceptsJSON(r)
	}
	first, _, _ := strings.Cut(accept, ",")
	first, _, _ = strings.Cut(first, ";")
	switch strings.TrimSpace(first) {
	case "application/json", "text/x-json", "application/jsonrequest":
		return true
	}
	return false
}

// redirect is redirect_to with a path: an empty 301 to the absolute URL.
func (h *handler) redirect(path string) *web.Response {
	res := web.HTML("").WithStatus(http.StatusMovedPermanently).WithHeader("Location", h.base+path)
	for _, hd := range layout.DefaultHeaders(h.routeName()) {
		res = res.WithHeader(hd[0], hd[1])
	}
	return request.Finish(res, h.s)
}

// topicIDParam is params[:id] || params[:topic_id].
func (h *handler) topicIDParam() string {
	if h.p.id != "" {
		return h.p.id
	}
	return h.p.topicID
}

// show is topics#show.
func (h *handler) show() *web.Response {
	page := toI(h.r.URL.Query().Get("page"))
	v, res := h.showView(page)
	if res != nil {
		return res
	}
	if page < 0 {
		return h.notFound()
	}
	if page > 1 && int(page-1)*v.chunkSize >= len(v.stream) {
		return h.redirectPastEnd(v)
	}
	anoncache.ExpiresIn(h.r, time.Minute)
	if h.slugsDoNotMatch(v) || (!h.json && !h.p.hasSlug && v.slug() != "") {
		return h.redirectToTopic(v.relativeURL())
	}
	return h.perform(v)
}

// showView is show's TopicView, or the response for a topic that cannot
// be shown: a redirect for a slug, else not found.
func (h *handler) showView(page int64) (*topicView, *web.Response) {
	q := h.r.URL.Query()
	if h.p.id != "" && numericSlug.MatchString(h.p.id) { // a slug starting with digits
		if res := h.redirectBySlug(h.p.id); res != nil {
			return nil, res
		}
	}
	printing := h.p.print || q.Get("print") == "true"
	if printing && h.s.Int("max_prints_per_hour_per_user") == 0 {
		return nil, h.fail(failure{forbidden: true, extras: true}) // InvalidAccess, raised before TopicView
	}
	opts := viewOptions{postNumber: h.postNumberParam(), page: page, print: printing, filters: h.filters(),
		includeSuggested: true}
	v, err := loadView(h, h.topicIDParam(), opts)
	switch err {
	case nil:
		return v, nil
	case errNotFound:
		if h.p.id != "" {
			if res := h.redirectBySlug(h.p.id); res != nil {
				return nil, res
			}
		}
		return nil, h.notFound() // permalinks are not checked (M1 follow-up)
	case errNotLoggedIn, errInvalidAccess:
		return nil, h.notFound() // detailed_404 is off
	}
	return nil, web.Fail(err)
}

// perform is track_visit_to_topic and perform_show_response.
func (h *handler) perform(v *topicView) *web.Response {
	q := h.r.URL.Query()
	if !h.json {
		h.trackVisit(v)
	}
	if q.Has("replies_to_post_number") || q.Has("filter_upwards_post_id") || q.Has("filter_top_level_replies") || v.nextPage() > 0 {
		v.includeSuggested = false
	}
	if err := v.load(); err != nil {
		return web.Fail(err)
	}
	if h.json {
		return h.respondJSON(v)
	}
	return h.respondHTML(v)
}

var numericSlug = regexp.MustCompile(`\A\d+[^\d\\]+\z`)

// postNumberParam is params[:post_number] of show.
func (h *handler) postNumberParam() string {
	if h.p.postNumber != "" {
		return h.p.postNumber
	}
	return h.r.URL.Query().Get("post_number")
}

// filters are show's stream filters.
func (h *handler) filters() store.Filters {
	q := h.r.URL.Query()
	f := store.Filters{MaxReplyHistory: int(h.s.Int("max_reply_history"))}
	if u := q.Get("username_filters"); u != "" {
		for _, name := range strings.Split(u, ",") {
			f.UsernameFilters = append(f.UsernameFilters, strings.ToLower(name))
		}
	}
	f.RepliesToPostNumber = int(toI(q.Get("replies_to_post_number")))
	f.TopLevelReplies = q.Get("filter_top_level_replies") != ""
	f.UpwardsPostID = toI(q.Get("filter_upwards_post_id"))
	return f
}

// redirectBySlug is Topic.find_by_slug then redirect_to_correct_topic;
// nil when no topic has the slug.
func (h *handler) redirectBySlug(slug string) *web.Response {
	id, err := topicsIDBySlug(h.r.Context(), slug, h.s.String("slug_generation_method") == "encoded")
	if err != nil {
		return web.Fail(err)
	}
	if id == 0 {
		return nil
	}
	v, verr := loadView(h, strconv.FormatInt(id, 10), viewOptions{skipPosts: true})
	if verr != nil {
		return h.notFound()
	}
	return h.redirectToTopic(v.relativeURL())
}

// slugsDoNotMatch is slugs_do_not_match.
func (h *handler) slugsDoNotMatch(v *topicView) bool {
	if !h.p.hasSlug {
		return false
	}
	slug := v.slug()
	if h.s.String("slug_generation_method") == "encoded" {
		if u, err := url.QueryUnescape(slug); err == nil {
			slug = u
		}
	}
	return slug != h.p.slug
}

// redirectAllowed are the parameters redirect_to_correct_topic keeps, in
// its order (Discourse::LOCALE_PARAM is tl).
var redirectAllowed = []string{"page", "print", "filter_top_level_replies", "preview_theme_id", "preview_color_scheme_id",
	"preview_dark_color_scheme_id", "preview_base_font", "preview_heading_font", "preview_component_ids",
	"preview_hide_component_ids", "include_raw", "tl"}

// redirectToTopic is redirect_to_correct_topic for a topic the visitor may
// see: its URL with the post number, the format and the kept parameters.
func (h *handler) redirectToTopic(relative string) *web.Response {
	u := relative
	if n := toI(h.postNumberParam()); n > 0 {
		u += "/" + strconv.FormatInt(n, 10)
	}
	if h.p.json {
		u += ".json"
	}
	q := h.r.URL.Query()
	var parts []string
	for _, k := range redirectAllowed {
		if !q.Has(k) {
			continue
		}
		if k == "page" && toI(q.Get(k)) == 0 {
			continue
		}
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(q.Get(k)))
	}
	if len(parts) > 0 {
		u += "?" + strings.Join(parts, "&")
	}
	return h.redirect(u)
}

// redirectPastEnd is show's 301 for a page past the end: the last page.
func (h *handler) redirectPastEnd(v *topicView) *web.Response {
	u := v.relativeURL()
	if h.p.json {
		u += ".json"
	}
	var parts []string
	if last := topicview.LastPage(len(v.stream), v.chunkSize); last > 1 {
		parts = append(parts, "page="+strconv.Itoa(last))
	}
	if tl := h.r.URL.Query().Get("tl"); tl != "" {
		parts = append(parts, "tl="+url.QueryEscape(tl))
	}
	if len(parts) > 0 {
		u += "?" + strings.Join(parts, "&")
	}
	return h.redirect(u)
}

// posts is topics#posts.
func (h *handler) posts() *web.Response {
	q := h.r.URL.Query()
	includeSuggested := q.Get("include_suggested") == "true"
	opts := viewOptions{filterPostNumber: q.Get("post_number"), asc: rubyBool(q.Get("asc")),
		includeSuggested: includeSuggested, filters: h.usernameFilters()}
	if vals, ok := q["post_ids[]"]; ok {
		opts.postIDs, opts.hasPostIDs = castIDs(vals), len(vals) > 0
	} else if vals, ok := q["post_ids"]; ok {
		opts.postIDs, opts.hasPostIDs = castIDs(vals), len(vals) > 0 && vals[0] != ""
	}
	v, res := h.fetchTopicView(opts)
	if res != nil {
		return res
	}
	if err := v.load(); err != nil {
		return web.Fail(err)
	}
	return h.respondPosts(v)
}

// postIDs is topics#post_ids.
func (h *handler) postIDs() *web.Response {
	q := h.r.URL.Query()
	v, res := h.fetchTopicView(viewOptions{filterPostNumber: q.Get("post_number"), skipLimit: true, asc: true,
		filters: h.usernameFilters()})
	if res != nil {
		return res
	}
	ids := make([]int64, len(v.posts))
	for i, p := range v.posts {
		ids[i] = p.ID
	}
	return h.jsonResponse(map[string]any{"post_ids": ids})
}

// usernameFilters is fetch_topic_view's username_filters.
func (h *handler) usernameFilters() store.Filters {
	f := store.Filters{}
	if u := h.r.URL.Query().Get("username_filters"); u != "" {
		for _, name := range strings.Split(u, ",") {
			f.UsernameFilters = append(f.UsernameFilters, strings.ToLower(name))
		}
	}
	return f
}

// fetchTopicView is fetch_topic_view inside
// hide_inaccessible_topic_when_detailed_404_disabled: a topic the visitor
// may not see is not found; a message asks for a login.
func (h *handler) fetchTopicView(opts viewOptions) (*topicView, *web.Response) {
	v, err := loadView(h, h.p.topicID, opts)
	switch err {
	case nil:
		return v, nil
	case errNotFound, errInvalidAccess:
		return nil, h.notFound()
	case errNotLoggedIn:
		return nil, h.fail(failure{notLoggedIn: true})
	}
	return nil, web.Fail(err)
}

// rubyBool is ActiveRecord::Type::Boolean#deserialize: "" and absent are
// nil (false here), the false values false.
func rubyBool(s string) bool {
	switch strings.ToLower(s) {
	case "", "0", "f", "false", "off":
		return false
	}
	return true
}

// castIDs casts the post ids as ActiveRecord does: a value that does not
// start with a number matches nothing.
func castIDs(vals []string) []int64 {
	var out []int64
	for _, v := range vals {
		if n, ok := leadingInt(v); ok {
			out = append(out, n)
		}
	}
	return out
}

var leadingIntRe = regexp.MustCompile(`\A\s*[+-]?\d+`)

func leadingInt(s string) (int64, bool) {
	m := leadingIntRe.FindString(s)
	if m == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimSpace(m), 10, 64)
	return n, err == nil
}

// toI is String#to_i.
func toI(s string) int64 {
	n, _ := leadingInt(s)
	return n
}
