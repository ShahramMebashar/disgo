package routes

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/compat/about"
	"app/compat/assets"
	"app/compat/avatars"
	"app/compat/categories"
	"app/compat/exceptions"
	"app/compat/forums"
	"app/compat/list"
	"app/compat/locales"
	"app/compat/messagebus"
	"app/compat/metadata"
	"app/compat/pageview"
	"app/compat/request"
	"app/compat/robots"
	"app/compat/session"
	"app/compat/site"
	"app/compat/static"
	"app/compat/topics"
	"app/compat/users"
)

// Bare registers routes outside the web/API stacks (no session, CSRF or prefix).
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/srv/status", forums.Status)
	route.Get("/extra-locales/{digest}/{locale}/{bundle}", locales.Show)
	route.Get("/site.json", site.Site)
	route.Get("/site", site.Site)
	route.Get("/site/basic-info.json", site.BasicInfo)
	route.Get("/site/basic-info", site.BasicInfo)
	route.Get("/manifest.webmanifest", metadata.Manifest)
	route.Get("/manifest.json", metadata.Manifest)
	route.Get("/opensearch.xml", metadata.Opensearch)
	route.Get("/robots.txt", robots.Index)
	route.Get("/favicon/proxied", static.Favicon)
	route.Get("/service-worker.js", static.ServiceWorker)
	route.Get("/session/csrf", session.CSRF)
	route.Get("/session/csrf.json", session.CSRF)
	route.Get("/about", about.Index)
	route.Get("/about.json", about.Index)
	registerUsers(route)
	registerLists(route)
	route.Get("/t/{path...}", topics.Route)
	pageview.Register(route)
	messagebus.Register(route)
	// The :size and :version segments carry the ".png" the reference routes as a format.
	route.Get("/letter_avatar_proxy/{version}/letter/{letter}/{color}/{size}", avatars.ProxyLetter)
	route.Get("/user_avatar/{hostname}/{username}/{size}/{version}", avatars.User)
	registerAssets(route)
	registerTestAPI(route)
	route.Get("/404", exceptions.Routed)
	route.Get("/404-body", exceptions.NotFoundBody)
	// Rails answers an unrouted path with ExceptionsController#not_found.
	route.Fallback(exceptions.NotFound)
}

// registerUsers routes the profile pages config/routes.rb gives users#show,
// users#show_card, users#summary and user_actions#index. The :username
// segment keeps a ".json" format; the handlers read it.
func registerUsers(route *routing.Router) {
	route.Get("/u/{username}", users.Show)
	route.Get("/u/{username}/activity", users.Show)
	route.Get("/u/{username}/activity/{filter}", users.Show)
	route.Get("/u/{username}/card.json", users.Card)
	route.Get("/u/{username}/summary", users.Summary)
	route.Get("/u/{username}/summary.json", users.Summary)
	route.Get("/user_actions", users.UserActions)
	route.Get("/user_actions.json", users.UserActions)
}

// registerLists routes ListController's anonymous lists (config/routes.rb:
// the filters, the top period redirects, the c/*category_slug_path_with_id
// scope and the homepage).
func registerLists(route *routing.Router) {
	route.Get("/", homepage)
	for _, f := range []string{"latest", "top"} {
		h := list.Latest
		if f == "top" {
			h = list.Top
		}
		route.Get("/"+f, h)
		route.Get("/"+f+".json", h)
	}
	for _, f := range []string{"unread", "new", "unseen", "read", "posted", "bookmarks"} {
		route.Get("/"+f, list.LoggedInFilter(f))
		route.Get("/"+f+".json", list.LoggedInFilter(f))
	}
	route.Get("/top/{period}", list.TopPeriod)
	route.Get("/c/{path...}", categoryScope)
	route.Get("/categories", categories.Index)
	route.Get("/categories.json", categories.Index)
	route.Get("/categories/{parent}", categories.Parent)
	for _, f := range []string{"", ".json"} {
		route.Get("/categories_and_latest"+f, categories.CategoriesAndLatest)
		route.Get("/categories_and_top"+f, categories.CategoriesAndTop)
	}
}

// homepage is the "/" route for an anonymous visitor: categories#index
// when the homepage is categories (HomePageConstraint), else the list.
func homepage(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if site.AnonymousHomepage(s) == "categories" {
		return categories.Index(r)
	}
	return list.Homepage(r)
}

// categoryScope is the c/*category_slug_path_with_id scope: its
// subcategories route goes to categories#index, the rest to the lists.
func categoryScope(r *web.Request) *web.Response {
	rest, _ := strings.CutSuffix(r.PathValue("path"), ".json")
	if p, ok := strings.CutSuffix(rest, "/subcategories"); ok && p != "" {
		return categories.Subcategories(r, p)
	}
	return list.Category(r)
}

// registerAssets serves the vendored frontend (ADR 0008). Rails routes
// "stylesheets/:name" with a .css format, "theme-javascripts/:digest" with
// .js, and "svg-sprite/:hostname/svg-:theme_id-:version.js"; each segment
// here keeps its suffix and the handlers apply the constraints.
func registerAssets(route *routing.Router) {
	route.Handle("GET /assets/{path...}", assets.Assets)
	route.Handle("GET /images/{path...}", assets.Public("images"))
	route.Handle("GET /fonts/{path...}", assets.Public("fonts"))
	route.Handle("GET /javascripts/{path...}", assets.Public("javascripts"))
	route.Get("/stylesheets/{name}", assets.Stylesheet)
	route.Get("/theme-javascripts/{digest}", assets.ThemeJavascript)
	route.Get("/svg-sprite/{hostname}/{file}", assets.SVGSprite)
	route.Get("/highlight-js/{hostname}/{file}", assets.HighlightJS)
}
