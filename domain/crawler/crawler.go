// Package crawler is Discourse's CrawlerDetection.crawler? for user agents.
//
// Derived from Discourse (GPLv2): lib/crawler_detection.rb and
// lib/middleware/anonymous_cache.rb (Helper#is_crawler?).
package crawler

import (
	"regexp"
	"strings"

	"app/domain/settings"
)

// archive is CrawlerDetection::WAYBACK_MACHINE_URL.
const archive = "archive.org"

// Is is AnonymousCache::Helper#is_crawler? for a request without the crawler
// render flag: CrawlerDetection.crawler?(user_agent, via_header), or a
// "discourse" user agent that is not mobile. An empty user agent is a missing
// one (nil), which counts as a crawler.
func Is(s *settings.Settings, userAgent, via string) bool {
	if userAgent == "" || strings.Contains(userAgent, archive) || strings.Contains(via, archive) {
		return true
	}
	if detected(s, userAgent) {
		return true
	}
	ua := strings.ToLower(userAgent)
	return strings.Contains(ua, "discourse") && !strings.Contains(ua, "mobile")
}

// detected is CrawlerDetection.crawler?: a user agent that does not look like
// a browser is a crawler; one that does is a crawler only when it also
// matches a known bot and not a bypass agent.
func detected(s *settings.Settings, ua string) bool {
	if !matcher(s.List("non_crawler_user_agents")).MatchString(ua) {
		return true
	}
	if !matcher(s.List("crawler_user_agents")).MatchString(ua) {
		return false
	}
	return !matcher(s.List("crawler_check_bypass_agents")).MatchString(ua)
}

// matcher is CrawlerDetection.to_matcher: the escaped alternatives as a
// case-insensitive regexp. An empty list is the empty regexp, which matches
// every string.
func matcher(agents []string) *regexp.Regexp {
	quoted := make([]string, len(agents))
	for i, a := range agents {
		quoted[i] = regexp.QuoteMeta(a)
	}
	return regexp.MustCompile("(?i)" + strings.Join(quoted, "|"))
}
