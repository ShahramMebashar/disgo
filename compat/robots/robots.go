// Derived from Discourse app/controllers/robots_txt_controller.rb and app/views/robots_txt/{index,no_index}.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package robots ports Discourse's RobotsTxtController#index.
package robots

import (
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
	"app/domain/settings"
	"app/services"
)

// disallowed is DISALLOWED_PATHS (order is important); withHeader is
// DISALLOWED_WITH_HEADER_PATHS, which Googlebot may crawl.
var (
	disallowed = []string{
		"/admin/", "/auth/", "/assets/js/browser-update*.js", "/email/", "/session", "/user-api-key",
		"/*?api_key*", "/*?*api_key*",
	}
	withHeader = []string{"/badges", "/my", "/search", "/tag/*/l", "/g", "/t/*/*.rss", "/c/*.rss"}
)

const header = "# See https://datatracker.ietf.org/doc/rfc9309 for documentation on how to use the robots.txt file\n" +
	"# Google uses the same format as the standard above. More info at https://developers.google.com/search/docs/crawling-indexing/robots/robots_txt\n"

// agent is one User-agent group of the robots info.
type agent struct {
	name     string
	disallow []string
}

// Index ports RobotsTxtController#index (robots_txt_controller.rb:17-28).
func Index(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	var body string
	switch overridden := s.String("overridden_robots_txt"); {
	case overridden != "":
		body = overridden // anonymous: no "customized" header
	case s.Bool("allow_index_in_robots_txt"):
		body = index(s, sitemapURL(r))
	default:
		body = noIndex
	}
	res := web.Text(body).WithHeader("Cache-Control", "no-cache, no-store").WithHeader("Vary", request.Vary)
	return request.Finish(res, s)
}

// noIndex is views/robots_txt/no_index.erb.
const noIndex = "User-agent: googlebot\nAllow: /\nDisallow: /uploads/*\n\nUser-agent: *\nDisallow: /\n\n"

// fetchDefaultRobotsInfo is RobotsTxtController.fetch_default_robots_info.
func fetchDefaultRobotsInfo(s *settings.Settings) []agent {
	denyGooglebot := disallowed
	deny := append(append([]string{}, disallowed...), withHeader...)
	denyAll := []string{"/"}
	var agents []agent
	if allowed := s.List("allowed_crawler_user_agents"); len(allowed) > 0 {
		for _, name := range allowed {
			paths := deny
			if name == "Googlebot" {
				paths = denyGooglebot
			}
			agents = append(agents, agent{name, paths})
		}
		return append(agents, agent{"*", denyAll})
	}
	for _, name := range s.List("blocked_crawler_user_agents") {
		agents = append(agents, agent{name, denyAll})
	}
	return append(agents, agent{"*", deny}, agent{"Googlebot", denyGooglebot})
}

// index renders views/robots_txt/index.erb. Erubi drops the lines that hold
// only a <% %> tag; the blank lines around them stay.
func index(s *settings.Settings, sitemap string) string {
	var b strings.Builder
	b.WriteString(header + "\n#\n")
	for _, a := range fetchDefaultRobotsInfo(s) {
		b.WriteString("User-agent: " + a.name + "\n")
		for _, p := range a.disallow {
			b.WriteString("Disallow: " + p + "\n")
		}
		b.WriteString("\n\n")
	}
	b.WriteString("\n")
	if s.Bool("enable_sitemap") && !s.Bool("login_required") {
		b.WriteString("Sitemap: " + sitemap + "\n")
	}
	b.WriteString("\n\n") // the blank line and the empty robots_txt_index plugin outlet
	return b.String()
}

// sitemapURL is request.protocol + request.host_with_port + "/sitemap.xml":
// the reference rewrites the request host to the site's hostname.
func sitemapURL(r *web.Request) string {
	proto := "http"
	if r.IsSecure() {
		proto = "https"
	}
	return proto + "://" + request.HostOf(services.From(r.Context()).BaseURL) + "/sitemap.xml"
}
