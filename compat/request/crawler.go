// Derived from Discourse app/controllers/application_controller.rb (use_crawler_layout?, set_layout) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package request

import (
	"path"
	"strings"

	"go.laravel.com/web"

	"app/domain/crawler"
	"app/domain/settings"
)

// Crawler is use_crawler_layout?: params[:format] is the route's extension
// or ?format=, the media type the request's own Content-Type. routeParams
// are parameter names the route's defaults add.
func Crawler(r *web.Request, s *settings.Settings, routeParams ...string) bool {
	q := r.URL.Query()
	for _, k := range routeParams {
		if !q.Has(k) {
			q.Set(k, "true")
		}
	}
	if ext := strings.TrimPrefix(path.Ext(r.URL.Path), "."); ext != "" && q.Get("format") == "" {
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
