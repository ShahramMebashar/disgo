// Derived from Discourse app/controllers/list_controller.rb, lib/topic_list_responder.rb, lib/topic_query_params.rb, lib/markdown_endpoint/controller_support.rb and config/routes.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package list ports Discourse's ListController for anonymous visitors:
// the latest and top lists, their category variants, the logged-in-only
// filters' refusals, the topic list JSON and the HTML page with the
// topic_list preload.
package list

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/guardian"
	"app/domain/settings"
	"app/domain/topicquery"
	"app/services"
	"app/store/categories"
)

// filters is Discourse.filters; anonymousListFilters is
// Discourse.anonymous_list_filters (hot is not ported yet).
var (
	filters              = []string{"latest", "unread", "new", "unseen", "top", "read", "posted", "bookmarks", "hot"}
	anonymousListFilters = []string{"latest", "top", "hot"}
)

// action is the routed ListController action and what it lists.
type action struct {
	// name is action_name: latest, top, category_default, category_latest,
	// category_none_latest, category_top, ...
	name string
	// filter is the list method: latest or top (or a logged-in filter).
	filter string
	// slugPath is params[:category_slug_path_with_id] for category actions.
	slugPath string
	none     bool
	// controllerRoute is the X-Discourse-Route of another controller's
	// action building the list ("" for list/<name>).
	controllerRoute string
}

func (a action) route() string {
	if a.controllerRoute != "" {
		return a.controllerRoute
	}
	return "list/" + a.name
}

func (a action) categorized() bool { return strings.HasPrefix(a.name, "category_") }

// handler is one request to a list action.
type handler struct {
	r        *web.Request
	a        action
	s        *settings.Settings
	g        *guardian.Guardian
	json     bool
	cats     *categories.Lists
	urls     map[int64]string
	category *categories.ListCategory
	opts     topicquery.Options
}

// Latest is list#latest.
func Latest(r *web.Request) *web.Response { return serve(r, action{name: "latest", filter: "latest"}) }

// Top is list#top.
func Top(r *web.Request) *web.Response { return serve(r, action{name: "top", filter: "top"}) }

// Homepage is the "/" route for an anonymous visitor (HomePageConstraint):
// the anonymous homepage's list, or home_page#blank while login is
// required; other homepages are not ported yet.
func Homepage(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	switch compatsite.AnonymousHomepage(s) {
	case "blank":
		return blank(r, s)
	case "latest":
		return Latest(r)
	case "top":
		return Top(r)
	}
	return exceptions.NotFound(r)
}

// blank is HomePageController#blank: the login landing page, the only
// public route at the root while login is required (redirect_to_login,
// application_controller.rb:896-901). A JSON or XHR request, or a visitor
// halfway through signup (authentication_data), still gets
// redirect_to_login_if_required's answer, which Latest gives.
func blank(r *web.Request, s *settings.Settings) *web.Response {
	if _, err := r.Cookie("authentication_data"); err == nil || request.FormatJSON(r) || request.XHR(r) || r.Method != http.MethodGet {
		return Latest(r)
	}
	h := &handler{r: r, s: s}
	res := layout.Respond(r, layout.Page{Route: "home_page/blank", Headers: [][2]string{{"Cache-Control", "no-cache, no-store"}},
		MarkdownAlternate: h.markdownAlternate(strings.TrimSuffix(services.From(r.Context()).BaseURL, "/"))})
	return request.Finish(res, s)
}

// LoggedInFilter is list#<filter> for a filter only logged-in users may
// list (new, unread, ...): ensure_logged_in refuses an anonymous visitor.
func LoggedInFilter(filter string) func(r *web.Request) *web.Response {
	return func(r *web.Request) *web.Response { return serve(r, action{name: filter, filter: filter}) }
}

// TopPeriod is the /top/<period> route: a 301 to /top?period=<period>
// keeping the format (config/routes.rb:1533-1537).
func TopPeriod(r *web.Request) *web.Response {
	period, format := strings.CutSuffix(r.PathValue("period"), ".json")
	if !slices.Contains(topicquery.Periods, period) {
		return exceptions.NotFound(r)
	}
	path := "top"
	if format {
		path += ".json"
	}
	return redirect(r, "/"+path+"?period="+period)
}

// redirect is a Rails redirect route or redirect_to with a path: an empty
// 301 to the absolute URL.
func redirect(r *web.Request, path string) *web.Response {
	base := strings.TrimSuffix(services.From(r.Context()).BaseURL, "/")
	return web.HTML("").WithStatus(http.StatusMovedPermanently).WithHeader("Location", base+path)
}

func serve(r *web.Request, a action) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	h := &handler{r: r, a: a, s: s, g: guardian.New(guardian.Anonymous(s), s), json: request.FormatJSON(r)}
	if h.g.LoginRequired() { // redirect_to_login_if_required: format.json? || xhr?
		if h.json || request.XHR(r) {
			return h.fail(exceptions.Options{NotLoggedIn: true})
		}
		return compatsite.RedirectToLogin(r)
	}
	if a.categorized() {
		if res := h.setCategory(); res != nil {
			return res
		}
	}
	if !slices.Contains(anonymousListFilters, h.a.filter) { // ensure_logged_in
		return h.fail(exceptions.Options{NotLoggedIn: true})
	}
	res, err := h.list()
	if res, ok := h.listError(err); ok {
		return res
	}
	var invalid *topicquery.InvalidParameters
	if errors.As(err, &invalid) {
		return h.fail(exceptions.Options{InvalidParameters: invalid.Message})
	}
	if err != nil {
		return web.Fail(err)
	}
	return res
}

func (h *handler) fail(o exceptions.Options) *web.Response {
	o.Route = h.a.route()
	o.MarkdownAlternate = h.markdownAlternate(strings.TrimSuffix(services.From(h.r.Context()).BaseURL, "/"))
	return exceptions.Respond(h.r, o)
}

// list runs the action: the latest filter, or top with its period.
func (h *handler) list() (*web.Response, error) {
	if h.a.filter == "top" {
		// top validates the period before reading the list options.
		period, err := h.period()
		if err != nil {
			return nil, err
		}
		if h.opts, err = topicquery.ParseOptions(h.r.URL.Query(), int(h.s.Int("max_topic_query_page_param"))); err != nil {
			return nil, err
		}
		return h.top(period)
	}
	var err error
	if h.opts, err = topicquery.ParseOptions(h.r.URL.Query(), int(h.s.Int("max_topic_query_page_param"))); err != nil {
		return nil, err
	}
	return h.latest()
}

// period is list#top's period: params[:period], else best_period_for
// the anonymous visitor.
func (h *handler) period() (string, error) {
	if q := h.r.URL.Query(); q.Has("period") {
		p := q.Get("period")
		return p, topicquery.ValidatePeriod(p)
	}
	var categoryDefault *string
	var categoryID int64
	if h.category != nil {
		categoryDefault, categoryID = h.category.DefaultTopPeriod, h.category.ID
	}
	def := topicquery.DefaultPeriod(categoryDefault, h.s.String("top_page_default_timeframe"))
	return topicquery.BestPeriod(topicquery.BestPeriodsFor(nil, def, nowFunc()), def, func(p string) (bool, error) {
		return topPeriodFull(h.r.Context(), p, categoryID, int(h.s.Int("topics_per_period_in_top_page")))
	})
}
