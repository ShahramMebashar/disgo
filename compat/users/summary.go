// Derived from Discourse app/controllers/users_controller.rb (summary), app/views/users/show.html.erb and lib/guardian/user_guardian.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package users ports the parts of Discourse's UsersController an
// anonymous visitor reaches. M1 Task 8 serves the summary's HTML shell; the
// profile JSON arrives with Task 12.
package users

import (
	"html"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/i18n"
	"app/domain/user"
	"app/store/users"
)

const summaryRoute = "users/summary"

// noindex is the header UsersController adds to every action
// (before_action :add_noindex_header).
var noindex = [][2]string{{"X-Robots-Tag", "noindex"}}

// Summary ports UsersController#summary for an anonymous browser: the
// application layout with the profile's noscript content, or the not-found
// page when the profile is hidden or missing.
func Summary(r *web.Request) *web.Response {
	ctx := r.Context()
	sh, err := layout.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	s, g := sh.Settings, sh.Guardian
	if g.LoginRequired() { // redirect_to_login_if_required
		if request.JSONFormat(r) || request.XHR(r) {
			return exceptions.RespondShell(r, sh, exceptions.Options{NotLoggedIn: true, Route: summaryRoute, Headers: noindex})
		}
		return compatsite.RedirectToLogin(r)
	}
	if !g.PublicCanSeeProfiles() { // ensure_public_can_see_profiles!
		return exceptions.RespondShell(r, sh, exceptions.Options{Status: http.StatusForbidden, Route: summaryRoute, Headers: noindex})
	}
	p, err := users.ByUsername(ctx, r.PathValue("username"), s.Bool("show_inactive_accounts"))
	if err != nil {
		return web.Fail(err)
	}
	if p == nil || !g.CanSeeProfile(p.Facts()) {
		return exceptions.RespondShell(r, sh, exceptions.Options{Route: summaryRoute, Headers: noindex})
	}
	if request.JSONFormat(r) || request.XHR(r) {
		return exceptions.RespondShell(r, sh, exceptions.Options{Route: summaryRoute, Headers: noindex}) // the summary JSON is Task 12
	}
	// restrict_user_fields?: a new user's profile shows no bio to anonymous visitors.
	restrict := p.TrustLevel == 0
	avatar := sh.SmallAvatarURL(user.AvatarTemplate(user.Context{Settings: s, Hostname: sh.Hostname}, p.Avatar()))
	content := "<div class=\"user-crawler\">\n\t<img src='" + layout.Escape(avatar) + "' alt='" + layout.Escape(p.Username) +
		"' title='" + layout.Escape(p.Username) + "' />\n\t<h2 class='username'>" + layout.Escape(p.Username) + "</h2>\n</div>\n\n"
	if !restrict {
		bio := ""
		if p.BioCooked != nil {
			bio = *p.BioCooked // bio_processed: links are kept for TL1+ (suspension is not modelled)
		}
		content += "<p>" + layout.HTML(bio) + "</p>\n" // cooked HTML
	}
	content += "\n\n"
	title := "  " + layout.Escape(i18n.T(sh.Locale, "js.user.profile", nil)) + " - " + layout.Escape(p.Username) +
		" - " + layout.Escape(s.String("title")) + "\n"
	meta := layout.CrawlableMeta{Title: p.Username, Image: avatar, ImageWidth: 45, ImageHeight: 45}
	if !restrict {
		meta.Description = bioSummary(p.BioCooked)
	}
	return sh.Respond(layout.Page{Route: summaryRoute, Title: title, Head: "    " + sh.CrawlableMeta(meta) + "\n",
		Content: content, Headers: noindex})
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// bioSummary is UserProfile#bio_summary without the excerpt parser (the
// 500 character cut, entities): the bio's text. No M1 fixture has a bio.
func bioSummary(cooked *string) string {
	if cooked == nil {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(tagRe.ReplaceAllString(*cooked, "")))
}
