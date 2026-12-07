// Derived from Discourse lib/crawler_detection.rb (crawler_layout_request?)
// (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2.
// Ported to Go for Disgo; modified 2026-12-07.

package crawler

import (
	"net/url"
	"strings"

	"app/domain/settings"
)

// IsCrawlerRequest is CrawlerDetection.crawler_layout_request?: a request
// with a user agent, for HTML, that asks for a print or escaped-fragment
// view, comes from an outdated browser or from a crawler. mediaType is the
// request's own media type (Rack's request.media_type, its Content-Type);
// query carries params[:format] when the route has one.
func IsCrawlerRequest(ua, via string, query url.Values, mediaType string, s *settings.Settings) bool {
	if strings.TrimSpace(ua) == "" { // request.user_agent.blank?
		return false
	}
	if mediaType != "" && !strings.Contains(strings.ToLower(mediaType), "html") {
		return false
	}
	if f := query.Get("format"); f == "json" || f == "rss" {
		return false
	}
	if _, ok := query["_escaped_fragment_"]; ok && s.Bool("enable_escaped_fragments") {
		return true
	}
	if _, ok := query["print"]; ok {
		return true
	}
	return ShowBrowserUpdate(s, ua) || Detected(s, ua, via)
}
