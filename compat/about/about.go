// Derived from Discourse app/controllers/about_controller.rb and app/views/about/index.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package about ports Discourse's AboutController. M1 Task 8 serves the
// HTML shell; the about JSON (and the crawler view) arrive with Task 14.
package about

import (
	"strings"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	"app/domain/i18n"
	"app/services"
)

const route = "about/index"

// Index ports AboutController#index for an anonymous browser: the
// application layout with the page's meta data. While login is required
// the visitor is sent to /login.
func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if s.Bool("login_required") {
		base := strings.TrimSuffix(services.From(ctx).BaseURL, "/")
		return request.Finish(web.Text("").WithStatus(302).WithHeader("Location", base+"/login"), s)
	}
	if request.JSONFormat(r) || request.XHR(r) {
		return exceptions.Respond(r, exceptions.Options{Route: route}) // the about JSON is Task 14
	}
	title := i18n.T(s.String("default_locale"), "js.about.simple_title", nil) + " - " + s.String("title")
	description := s.String("site_description")
	return layout.RespondWith(r, func(sh *layout.Shell) layout.Page {
		return layout.Page{
			Route: route, Title: layout.Escape(title), Description: &description,
			Head:    "  " + sh.CrawlableMeta(layout.CrawlableMeta{Title: title, Description: description}) + "\n",
			Content: "\n  \n\n",
		}
	})
}
