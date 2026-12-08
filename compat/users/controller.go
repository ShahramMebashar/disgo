// Derived from Discourse app/controllers/users_controller.rb (show, show_card, summary, track_visit_to_user_profile), app/controllers/user_actions_controller.rb (index) and app/controllers/application_controller.rb (fetch_user_from_params, redirect_to_login_if_required, check_xhr, rescue_discourse_actions) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package users ports the parts of Discourse's UsersController and
// UserActionsController an anonymous visitor reaches: the profile (JSON
// and the HTML page with its user_<username> preload), the user card, the
// summary and the activity stream.
package users

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/guardian"
	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/user"
	"app/services"
	"app/store/users"
)

// handler is one request to a UsersController or UserActionsController action.
type handler struct {
	r      *web.Request
	s      *settings.Settings
	g      *guardian.Guardian
	route  string
	json   bool
	avatar user.Context
	now    time.Time
}

func newHandler(r *web.Request, route string) (*handler, error) {
	s, err := request.Settings(r.Context())
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(services.From(r.Context()).BaseURL, "/")
	host := strings.TrimSpace(s.String("force_hostname"))
	if host == "" {
		host = request.HostOf(base)
	}
	return &handler{r: r, s: s, g: guardian.New(guardian.Anonymous(s), s), route: route,
		json:   strings.HasSuffix(r.URL.Path, ".json") || request.AcceptFormatJSON(r),
		avatar: user.Context{Settings: s, Hostname: host}, now: time.Now()}, nil
}

// username is params[:username] without the ".json" the route keeps.
func (h *handler) username() string { return strings.TrimSuffix(h.r.PathValue("username"), ".json") }

// noindex is UsersController's add_noindex_header, which only show and
// summary (of the ported actions) run: on a GET (request.get? is false for
// a HEAD), noindex_header_value,
// "noindex, nofollow" while the site is kept out of search engines.
func (h *handler) noindex() [][2]string {
	if h.route != "users/show" && h.route != "users/summary" || h.r.Method != http.MethodGet {
		return nil
	}
	if !h.s.Bool("allow_index_in_robots_txt") {
		return [][2]string{{"X-Robots-Tag", "noindex, nofollow"}}
	}
	return [][2]string{{"X-Robots-Tag", "noindex"}}
}

// failure is an exception an action raises.
type failure struct {
	notLoggedIn bool
	forbidden   bool
}

// fail is rescue_discourse_actions: the JSON error for JSON and XHR
// requests, else the error page.
func (h *handler) fail(f failure) *web.Response {
	o := exceptions.Options{Route: h.route, Headers: h.noindex(), NotLoggedIn: f.notLoggedIn}
	if f.forbidden {
		o.Status = http.StatusForbidden
	}
	if h.json || request.XHR(h.r) {
		return exceptions.JSON(h.r, o, false)
	}
	return exceptions.HTML(h.r, o)
}

func (h *handler) notFound() *web.Response { return h.fail(failure{}) }

// loginRequired is redirect_to_login_if_required: nil when the site is open.
func (h *handler) loginRequired() *web.Response {
	if !h.g.LoginRequired() {
		return nil
	}
	if h.json || request.XHR(h.r) {
		return h.fail(failure{notLoggedIn: true})
	}
	return compatsite.RedirectToLogin(h.r)
}

// renderEmpty is check_xhr's RenderEmpty: a browser asking an XHR-only
// action for HTML gets the application shell.
func (h *handler) renderEmpty() *web.Response {
	return layout.Respond(h.r, layout.Page{Route: h.route, Content: "empty\n", Headers: h.noindex(), RenderEmpty: true})
}

// fetchUser is fetch_user_from_params; nil (after answering 404) when
// there is no such user.
func (h *handler) fetchUser(username string, includeInactive bool) (*users.Profile, *web.Response) {
	p, err := users.ByUsername(h.r.Context(), username, includeInactive)
	if err != nil {
		return nil, web.Fail(err)
	}
	if p == nil {
		return nil, h.notFound()
	}
	return p, nil
}

// respondJSON is render_json_dump / render json: (ActiveSupport escaping).
func (h *handler) respondJSON(v any) *web.Response {
	body, err := rbjson.Encode(v, true)
	if err != nil {
		return web.Fail(err)
	}
	return h.jsonBody(string(body), http.StatusOK)
}

func (h *handler) jsonBody(body string, status int) *web.Response {
	res := web.Text(body).WithStatus(status)
	for _, hd := range layout.DefaultHeaders(h.route) {
		res = res.WithHeader(hd[0], hd[1])
	}
	for _, hd := range h.noindex() {
		res = res.WithHeader(hd[0], hd[1])
	}
	res = res.WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	return request.Finish(res, h.s)
}

// parameterMissing is ActionController::ParameterMissing's 400.
func (h *handler) parameterMissing(name string) *web.Response {
	body, _ := rbjson.Encode(rbjson.Object{{Key: "errors", Val: []string{ // a static shape always encodes
		"param is missing or the value is empty or invalid: " + name}}}, true)
	return h.jsonBody(string(body), http.StatusBadRequest)
}
