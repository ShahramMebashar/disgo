// Derived from Discourse app/controllers/application_controller.rb (rate_limit_search!, rescue_from RateLimiter::LimitExceeded), lib/topic_query_params.rb (build_topic_query), lib/rate_limiter/limit_exceeded.rb and app/models/topic/keyword_search.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"errors"
	"net/http"
	"path"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/request"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/store/ratelimit"
	"app/store/topics"
)

// rateLimitSearch is rate_limit_search! for an anonymous visitor, which
// TopicQuery runs before its first keyword search: per IP per second and
// minute, then site-wide per second and minute.
func (h *handler) rateLimitSearch() error {
	ip := h.r.IP()
	for _, l := range []ratelimit.Limiter{
		{Type: "search-min-" + ip + "-per-sec", Max: int(h.s.Int("rate_limit_search_anon_user_per_second")), Secs: 1},
		{Type: "search-min-" + ip + "-per-min", Max: int(h.s.Int("rate_limit_search_anon_user_per_minute")), Secs: 60},
		{Type: "search-min-anon-global-per-sec", Max: int(h.s.Int("rate_limit_search_anon_global_per_second")), Secs: 1},
		{Type: "search-min-anon-global-per-min", Max: int(h.s.Int("rate_limit_search_anon_global_per_minute")), Secs: 60},
	} {
		if err := l.Performed(h.r.Context(), nowFunc()); err != nil {
			return err
		}
	}
	return nil
}

// listError answers the errors a list query raises that the action
// rescues: a full rate limit window, or a keyword search past its timeout.
func (h *handler) listError(err error) (*web.Response, bool) {
	var exceeded *ratelimit.Exceeded
	switch {
	case errors.As(err, &exceeded):
		return h.rateLimited(exceeded), true
	case errors.Is(err, topics.ErrKeywordSearchTimeout):
		return h.fail(exceptions.Options{InvalidParameters: i18n.T(h.s.String("default_locale"), "search.keyword_search_timeout", nil)}), true
	}
	return nil, false
}

// rateLimited is rescue_from RateLimiter::LimitExceeded: render_json_error
// with the wait in Retry-After and the extras.
func (h *handler) rateLimited(e *ratelimit.Exceeded) *web.Response {
	locale := h.s.String("default_locale")
	left := timeLeft(locale, e.AvailableIn)
	msg := i18n.TOr(locale, "rate_limiter.by_type."+strings.ReplaceAll(e.Type, "-", "_"), "", map[string]any{"time_left": left})
	if msg == "" {
		msg = i18n.T(locale, "rate_limiter.too_many_requests", map[string]any{"time_left": left})
	}
	body, _ := rbjson.Encode(rbjson.Object{ // a static shape always encodes
		{Key: "errors", Val: []string{msg}}, {Key: "error_type", Val: "rate_limit"},
		{Key: "extras", Val: rbjson.Object{{Key: "wait_seconds", Val: e.AvailableIn}, {Key: "time_left", Val: left}}},
	}, false)
	res := web.Text(string(body)).WithStatus(http.StatusTooManyRequests)
	for _, hd := range layout.DefaultHeaders(h.a.route()) {
		res = res.WithHeader(hd[0], hd[1])
	}
	res = res.WithHeader("Retry-After", strconv.FormatInt(e.AvailableIn, 10)).
		WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	if path.Ext(h.r.URL.Path) == "" { // the format came from Accept
		res = res.WithHeader("Vary", request.Vary)
	}
	return request.Finish(res, h.s)
}

// timeLeft is RateLimiter.time_left.
func timeLeft(locale string, secs int64) string {
	switch {
	case secs <= 3:
		return i18n.T(locale, "rate_limiter.short_time", nil)
	case secs < 60:
		return i18n.T(locale, "rate_limiter.seconds", map[string]any{"count": secs})
	case secs < 3600:
		return i18n.T(locale, "rate_limiter.minutes", map[string]any{"count": secs / 60})
	}
	return i18n.T(locale, "rate_limiter.hours", map[string]any{"count": secs / 3600})
}
