// Derived from Discourse lib/middleware/anonymous_cache.rb (Helper), lib/discourse.rb (anonymous_locale, locale_from_cookie), app/models/site_setting.rb (allowed_user_locale_values, content_localization_locales) and lib/content_localization.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package anoncache

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
	"app/domain/crawler"
	"app/domain/i18n"
	"app/domain/rbconv"
	"app/domain/settings"
)

// helper is Middleware::AnonymousCache::Helper for one request.
type helper struct {
	r   *web.Request
	key string
}

// isBlockedCrawler is CrawlerDetection.is_blocked_crawler?.
func isBlockedCrawler(s *settings.Settings, userAgent string) bool {
	return crawler.Blocked(s, userAgent)
}

// cacheKey is Helper#cache_key, namespaced as Discourse.redis stores it:
// the XHR flag, Accept, scheme, host and request URI, then the
// cache_key_segments in their order.
func (h *helper) cacheKey() (string, error) {
	if h.key != "" {
		return h.key, nil
	}
	s, err := request.Settings(h.r.Context())
	if err != nil {
		return "", err
	}
	h.key = h.keyFor(s)
	return h.key, nil
}

// keyFor is cacheKey with the site's settings.
func (h *helper) keyFor(s *settings.Settings) string {
	r := h.r
	isXHR := "f"
	if strings.EqualFold(r.Header.Get("X-Requested-With"), "XMLHttpRequest") {
		isXHR = "t"
	}
	scheme := "http"
	if r.IsSecure() { // trusted-proxy aware, like rack.url_scheme behind the reference's front
		scheme = "https"
	}
	var b strings.Builder
	b.WriteString(namespace + "ANON_CACHE_" + isXHR + "_" + r.Header.Get("Accept") + "_" + scheme + "_" + r.Host + r.RequestURI)
	if strings.HasPrefix(r.URL.Path, "/embed/") {
		sum := sha256.Sum256([]byte(r.Referer()))
		b.WriteString("|er=" + hex.EncodeToString(sum[:]))
	}
	ua := r.UserAgent()
	crawl := request.Crawler(r, s)
	for _, seg := range [][2]string{
		{"m", strconv.FormatBool(crawler.MobileDevice(ua))},
		{"c", strconv.FormatBool(r.Header.Get("Discourse-Render") == "crawler" || crawler.Is(s, ua, r.Header.Get("Via")))},
		{"o", strconv.FormatBool(crawler.ShowBrowserUpdate(s, ua))},
		{"d", strconv.FormatBool(crawler.ModernMobileDevice(ua))},
		{"b", strconv.FormatBool(strings.Contains(r.Header.Get("Accept-Encoding"), "br"))},
		{"t", h.themeIDs()},
		{"ca", "false"}, // GlobalSetting.compress_anon_cache
		{"l", h.locale(s)},
		{"lat", strconv.FormatBool(h.automaticallyTranslate())},
		{"cm", h.forcedColorMode()},
		{"cs", validID(r.CookieValue("color_scheme_id"))},
		{"ds", validID(r.CookieValue("dark_scheme_id"))},
		// Not in the reference's key: is_crawler? is not the layout choice
		// (a "discourse" user agent, Discourse-Render: desktop), and a
		// crawler page must never reach a browser or the reverse; the
		// crawler flag itself also shapes the page within one layout.
		{"cl", strconv.FormatBool(request.CrawlerLayout(r, crawl))},
		{"cr", strconv.FormatBool(crawl)},
	} {
		b.WriteString("|" + seg[0] + "=" + seg[1])
	}
	return b.String()
}

// themeIDs is key_cache_theme_ids: the theme_ids cookie's first id. The
// reference also checks Guardian#allow_themes? and adds the theme's
// components; Disgo renders the default theme whatever the cookie says, so
// the raw id only splits the cache, never mixes two themes.
func (h *helper) themeIDs() string {
	ids, _, _ := strings.Cut(h.r.CookieValue("theme_ids"), "|")
	first, _, _ := strings.Cut(ids, ",")
	if id := rbconv.ToI(first); id > 0 {
		return itoa(id)
	}
	return ""
}

// validID is ColorScheme.valid_id without the table lookup: an integer
// cookie, else "". As with themeIDs, an unknown id only splits the cache.
func validID(cookie string) string {
	if id, err := strconv.ParseInt(strings.TrimSpace(cookie), 10, 64); err == nil {
		return itoa(id)
	}
	return ""
}

// forcedColorMode is key_forced_color_mode.
func (h *helper) forcedColorMode() string {
	if v := h.r.CookieValue("forced_color_mode"); v == "light" || v == "dark" {
		return v
	}
	return ""
}

// automaticallyTranslate is ContentLocalization.automatically_translate_anonymously?.
func (h *helper) automaticallyTranslate() bool { return AutomaticallyTranslate(h.r) }

// AutomaticallyTranslate is ContentLocalization.automatically_translate_anonymously?:
// true unless the visitor's automatically_translate cookie says false.
func AutomaticallyTranslate(r *web.Request) bool {
	if len(r.Cookies()) == 0 {
		return true
	}
	return r.CookieValue("automatically_translate") != "false"
}

// localeParam is Discourse::LOCALE_PARAM.
const localeParam = "tl"

// locale is key_locale: Discourse.anonymous_locale, and with the crawler
// locale param the locale the plain URL serves too.
func (h *helper) locale(s *settings.Settings) string {
	locale := h.anonymousLocale(s, true)
	if crawlerLocaleParam(s) && h.r.URL.Query().Has(localeParam) {
		locale += "|" + h.anonymousLocale(s, false)
	}
	return locale
}

// anonymousLocale is Discourse.anonymous_locale.
func (h *helper) anonymousLocale(s *settings.Settings, includeParam bool) string {
	// Ruby's ||= keeps a present but blank param, so track presence.
	locale, set := "", false
	if q := h.r.URL.Query(); includeParam && s.Bool("set_locale_from_param") && q.Has(localeParam) {
		locale, set = q.Get(localeParam), true
	}
	available := allowedUserLocales(s)
	if strings.TrimSpace(locale) != "" && crawlerLocaleParam(s) {
		for _, l := range contentLocalizationLocales(s) {
			if !slices.Contains(available, l) {
				available = append(available, l)
			}
		}
	}
	if !set {
		locale, set = h.localeFromCookie(s)
	}
	if !set && s.Bool("set_locale_from_accept_language_header") {
		locale = h.r.Header.Get("Accept-Language")
	}
	return i18n.ParseAcceptLanguage(locale, available, s.String("default_locale"))
}

// localeFromCookie is Discourse.locale_from_cookie; ok is false for nil.
func (h *helper) localeFromCookie(s *settings.Settings) (locale string, ok bool) {
	c := h.r.CookieValue("locale")
	switch {
	case strings.TrimSpace(c) == "":
		return "", false
	case s.Bool("set_locale_from_cookie"):
		return c, true
	case languageSwitcher(s) && slices.Contains(contentLocalizationLocales(s), c):
		return c, true
	}
	return "", false
}

// allowedUserLocales is SiteSetting.allowed_user_locale_values.
func allowedUserLocales(s *settings.Settings) []string {
	def := s.String("default_locale")
	v := s.String("allowed_user_locales")
	switch {
	case strings.TrimSpace(v) == "":
		return []string{def}
	case v == "all":
		return i18n.Locales()
	}
	out := s.List("allowed_user_locales")
	if !slices.Contains(out, def) {
		out = append(out, def)
	}
	return out
}

// contentLocalizationLocales is SiteSetting.content_localization_locales.
func contentLocalizationLocales(s *settings.Settings) []string {
	out := s.List("content_localization_supported_locales")
	if def := s.String("default_locale"); def != "" && !slices.Contains(out, def) {
		out = append(out, def)
	}
	return out
}

// crawlerLocaleParam is ContentLocalization.crawler_locale_param_enabled?.
func crawlerLocaleParam(s *settings.Settings) bool {
	return s.Bool("content_localization_enabled") && s.Bool("content_localization_crawler_param") &&
		s.Bool("set_locale_from_param")
}

// languageSwitcher is ContentLocalization.language_switcher_enabled?.
func languageSwitcher(s *settings.Settings) bool {
	return s.Bool("content_localization_enabled") && strings.TrimSpace(s.String("allowed_user_locales")) != "" &&
		s.String("content_localization_language_switcher") != "none" &&
		strings.TrimSpace(s.String("content_localization_supported_locales")) != ""
}
