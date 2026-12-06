// Package pageview normalizes the fields of browser page-view beacons the way
// BrowserPageviewEvent does before it stores them.
//
// Derived from Discourse (GPLv2): lib/browser_pageview_event_url_normalizer.rb,
// lib/browser_pageview_event_language_normalizer.rb, lib/browser_detection.rb.
package pageview

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// Normalizer versions stamped on stored rows (BrowserPageviewEventUrlNormalizer).
const (
	ReferrerVersion = 1
	SitePathVersion = 1
	maxLength       = 2000
)

// trackingParams is BrowserPageviewEventUrlNormalizer::TRACKING_PARAMS.
var trackingParams = map[string]bool{
	"utm_source": true, "utm_medium": true, "utm_campaign": true, "utm_term": true, "utm_content": true,
	"fbclid": true, "gclid": true, "mc_cid": true, "mc_eid": true, "ref_src": true, "_hsenc": true, "_hsmi": true,
}

var trailingSlashes = regexp.MustCompile(`/+$`)

// NormalizeReferrer is normalize_referrer: host (lowercase punycode, no
// "www." or trailing dot), path without trailing slashes, and the query
// without tracking parameters. ok is false for nil.
func NormalizeReferrer(raw string) (string, bool) {
	u, ok := parse(raw)
	if !ok {
		return "", false
	}
	host := normalizeHost(u.Hostname())
	if host == "" {
		return "", false
	}
	query := filterQuery(u.RawQuery)
	if query != "" {
		query = "?" + query
	}
	return truncate(host + trailingSlashes.ReplaceAllString(u.EscapedPath(), "") + query), true
}

// NormalizeSitePath is normalize_site_path: the path of a page URL as a
// canonical site-relative path. ok is false for nil.
func NormalizeSitePath(raw string) (string, bool) {
	u, ok := parse(raw)
	if !ok {
		return "", false
	}
	if u.Scheme != "" && ((u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "") {
		return "", false
	}
	path := trailingSlashes.ReplaceAllString(u.EscapedPath(), "")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return truncate(path), true
}

func parse(raw string) (*url.URL, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false
	}
	u, err := url.Parse(raw)
	return u, err == nil
}

func normalizeHost(host string) string {
	if host == "" {
		return ""
	}
	ascii, err := idna.Lookup.ToASCII(strings.ToLower(host))
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(ascii, "www."), ".")
}

// filterQuery keeps the raw query pairs that are not tracking parameters.
func filterQuery(query string) string {
	var kept []string
	for pair := range strings.SplitSeq(query, "&") {
		if key, _, _ := strings.Cut(pair, "="); !trackingParams[key] {
			kept = append(kept, pair)
		}
	}
	return strings.Join(kept, "&")
}

// truncate is byteslice(0, MAX_LENGTH).scrub(""): cut at MAX_LENGTH bytes and
// drop the invalid bytes that leaves.
func truncate(s string) string {
	if len(s) > maxLength {
		s = s[:maxLength]
	}
	return strings.ToValidUTF8(s, "")
}

// Slice is String#slice(0, n): the first n characters.
func Slice(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// languageTag is I18n::Locale::Tag::Rfc4646's pattern, reduced to the language
// and script subtags.
var languageTag = regexp.MustCompile(`(?i)^([a-z]{2,3}(?:-[a-z]{3}){0,3}|[a-z]{4}|[a-z]{5,8})(?:-([a-z]{4}))?(?:-(?:[a-z]{2}|\d{3}))?(?:-(?:[0-9a-z]{5,8}|\d[0-9a-z]{3}))*(?:-[0-9a-wyz](?:-[0-9a-z]{2,8})+)*(?:-x(?:-[0-9a-z]{1,8})+)?$`)

// NormalizeLanguage is BrowserPageviewEventLanguageNormalizer.normalize: the
// primary language plus script ("zh-Hant"), "" when the tag has no language.
func NormalizeLanguage(language string) string {
	m := languageTag.FindStringSubmatch(strings.ReplaceAll(language, "_", "-"))
	if m == nil {
		return ""
	}
	primary, _, _ := strings.Cut(strings.ToLower(m[1]), "-")
	if m[2] == "" {
		return primary
	}
	script := strings.ToUpper(m[2][:1]) + strings.ToLower(m[2][1:])
	return primary + "-" + script
}
