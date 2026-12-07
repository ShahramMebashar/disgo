// Derived from Discourse app/controllers/application_controller.rb (use_crawler_layout?, set_layout) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package request

import (
	"path"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"app/domain/crawler"
	"app/domain/settings"
)

// printRoute is config/routes.rb's t/:slug/:topic_id/print, whose
// defaults add print: "true" to the params.
var printRoute = regexp.MustCompile(`\A/t/[^/]+/\d+/print\z`)

// Crawler is use_crawler_layout?. params[:format] is the route's extension,
// else ?format=; params include the print route's defaults; the media type
// is the request's own Content-Type. The anonymous cache key and the layout
// both decide with it.
func Crawler(r *web.Request, s *settings.Settings) bool {
	q := r.URL.Query()
	if printRoute.MatchString(r.URL.Path) {
		q.Set("print", "true")
	}
	if ext := strings.TrimPrefix(path.Ext(r.URL.Path), "."); ext != "" {
		q.Set("format", ext)
	}
	return crawler.IsCrawlerRequest(r.UserAgent(), r.Header.Get("Via"), q, r.Header.Get("Content-Type"), s)
}

// CrawlerLayout is set_layout == "crawler": the Discourse-Render header
// picks the layout, else use_crawler_layout? (crawl) does.
func CrawlerLayout(r *web.Request, crawl bool) bool {
	switch r.Header.Get("Discourse-Render") {
	case "desktop":
		return false
	case "crawler":
		return true
	}
	return crawl
}
