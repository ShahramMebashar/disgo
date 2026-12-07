// Package crawler is Discourse's CrawlerDetection and MobileDetection for
// user agents.
//
// Derived from Discourse (GPLv2): lib/crawler_detection.rb,
// lib/mobile_detection.rb and lib/middleware/anonymous_cache.rb
// (Helper#is_crawler?).
package crawler

import (
	"regexp"
	"strings"
	"sync"

	"app/domain/settings"
)

// archive is CrawlerDetection::WAYBACK_MACHINE_URL.
const archive = "archive.org"

// Is is AnonymousCache::Helper#is_crawler? for a request without the crawler
// render flag: CrawlerDetection.crawler?(user_agent, via_header), or a
// "discourse" user agent that is not mobile. An empty user agent is a missing
// one (nil), which counts as a crawler.
func Is(s *settings.Settings, userAgent, via string) bool {
	if Detected(s, userAgent, via) {
		return true
	}
	ua := strings.ToLower(userAgent)
	return strings.Contains(ua, "discourse") && !strings.Contains(ua, "mobile")
}

// Detected is CrawlerDetection.crawler?: a missing user agent or the
// Wayback Machine is a crawler; so is a user agent that does not look like a
// browser; one that does is a crawler only when it also matches a known bot
// and not a bypass agent.
func Detected(s *settings.Settings, userAgent, via string) bool {
	if userAgent == "" || strings.Contains(userAgent, archive) || strings.Contains(via, archive) {
		return true
	}
	return detected(s, userAgent)
}

// Blocked is CrawlerDetection.is_blocked_crawler?: a crawler the allow list
// does not name, or one the block list does.
func Blocked(s *settings.Settings, userAgent string) bool {
	if !Detected(s, userAgent, "") {
		return false
	}
	allowed, blocked := s.String("allowed_crawler_user_agents"), s.String("blocked_crawler_user_agents")
	switch {
	case strings.TrimSpace(allowed) != "":
		return !matcher(s.List("allowed_crawler_user_agents")).MatchString(userAgent)
	case strings.TrimSpace(blocked) != "":
		return matcher(s.List("blocked_crawler_user_agents")).MatchString(userAgent)
	}
	return false
}

// ShowBrowserUpdate is CrawlerDetection.show_browser_update?: the user
// agent is a browser too old for the app.
func ShowBrowserUpdate(s *settings.Settings, userAgent string) bool {
	if strings.TrimSpace(s.String("browser_update_user_agents")) == "" {
		return false
	}
	return matcher(s.List("browser_update_user_agents")).MatchString(userAgent)
}

// detected is CrawlerDetection.crawler? past its nil and archive checks.
func detected(s *settings.Settings, ua string) bool {
	if !matcher(s.List("non_crawler_user_agents")).MatchString(ua) {
		return true
	}
	if !matcher(s.List("crawler_user_agents")).MatchString(ua) {
		return false
	}
	return !matcher(s.List("crawler_check_bypass_agents")).MatchString(ua)
}

// matchers caches compiled matchers by their source, as the reference keeps
// one per setting value.
var matchers sync.Map

// matcher is CrawlerDetection.to_matcher: the escaped alternatives as a
// case-insensitive regexp. An empty list is the empty regexp, which matches
// every string.
func matcher(agents []string) *regexp.Regexp {
	quoted := make([]string, len(agents))
	for i, a := range agents {
		quoted[i] = regexp.QuoteMeta(a)
	}
	src := "(?i)" + strings.Join(quoted, "|")
	if re, ok := matchers.Load(src); ok {
		return re.(*regexp.Regexp)
	}
	re, _ := matchers.LoadOrStore(src, regexp.MustCompile(src))
	return re.(*regexp.Regexp)
}
