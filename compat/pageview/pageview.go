// Derived from Discourse lib/middleware/request_tracker.rb and app/controllers/topics_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package pageview ports the page-view beacon, POST /srv/pv, which Discourse
// answers in RequestTracker middleware.
package pageview

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/compat/request"
	"app/domain/crawler"
	"app/domain/guardian"
	"app/domain/pageview"
	"app/domain/settings"
	"app/services"
	store "app/store/pageview"
)

// Field limits of the beacon (request_tracker.rb:34-37).
const (
	maxURLLength     = 2000
	maxSessionLength = 32
	maxBody          = 64 << 10
	maxLanguage      = 255
)

// Register adds the beacon routes. The beacon is a standard http.Handler so
// the framework does not parse its body: Rails reads it itself and answers
// 204 whatever it holds. GET /srv/pv is a routing error in the reference
// (404; its HTML page arrives with the layout, M1 Task 8).
func Register(rt *routing.Router) {
	rt.Handle("POST /srv/pv", http.HandlerFunc(beacon)).Middleware(stashIP)
	rt.Get("/srv/pv", func(*web.Request) *web.Response {
		return web.HTML("").WithStatus(http.StatusNotFound)
	})
}

type ipKey struct{}

// stashIP hands the client address the framework worked out (trusted proxies
// applied) to the standard handler.
var stashIP = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	*r.Request = *r.Request.WithContext(context.WithValue(r.Context(), ipKey{}, r.IP()))
	return next(r)
})

// beacon ports RequestTracker#call's beacon branch (request_tracker.rb:335-343)
// and the tracking that follows it. Discourse tracks in a deferred job; Disgo
// tracks before it answers, and logs what fails.
func beacon(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "loading settings for a page view failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !sameOrigin(r, services.From(ctx).BaseURL) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	ip, _ := ctx.Value(ipKey{}).(string)
	if err := track(r, s, ip); err != nil {
		slog.ErrorContext(ctx, "tracking a page view failed", "error", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// sameOrigin is RequestTracker.same_origin_request?: only the host of Origin,
// else Referer, is compared with the base URL's host.
func sameOrigin(r *http.Request, base string) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}
	if origin == "" {
		return false
	}
	host := request.HostOf(origin)
	return host != "" && strings.EqualFold(host, request.HostOf(base))
}

// payload is the beacon's JSON body (extract_beacon_view_tracking_data).
type payload struct {
	topicID                  *int64
	url, referrer, sessionID *string
	language                 *string
	embed                    bool
}

func parsePayload(r *http.Request) payload {
	var data map[string]any
	if body, err := io.ReadAll(io.LimitReader(r.Body, maxBody)); err == nil {
		_ = json.Unmarshal(body, &data) // not an object: an empty payload
	}
	str := func(key string, limit int) *string {
		v, ok := data[key].(string)
		if !ok {
			return nil
		}
		v = pageview.Slice(v, limit)
		return &v
	}
	p := payload{url: str("url", maxURLLength), referrer: str("referrer", maxURLLength),
		sessionID: str("session_id", maxSessionLength), language: str("language", maxLanguage), embed: data["embed"] == true}
	switch v := data["topic_id"].(type) {
	case float64:
		id := int64(v)
		p.topicID = &id
	case string:
		id := rubyToI(v)
		p.topicID = &id
	}
	return p
}

// rubyToI is String#to_i: the leading integer, else 0.
func rubyToI(s string) int64 {
	s = strings.TrimLeft(s, " \t\n\r\f\v")
	end := 0
	for i, c := range s {
		if (c == '-' || c == '+') && i == 0 || c >= '0' && c <= '9' {
			end = i + 1
			continue
		}
		break
	}
	n, _ := strconv.ParseInt(s[:end], 10, 64)
	return n
}

// track is RequestTracker.log_later for an accepted beacon: the browser
// page-view event and, for a topic, TopicsController.defer_topic_view.
func track(r *http.Request, s *settings.Settings, ip string) error {
	ua := r.Header.Get("User-Agent")
	// tracks_browser_page_view?: anonymous visitors only count when login is
	// not required, and crawlers never do. Disgo has no ASN data
	// (CrawlerDetection.crawler_ip?) and no logged-in visitors yet.
	if crawler.Is(s, ua, r.Header.Get("Via")) || s.Bool("login_required") {
		return nil
	}
	p := parsePayload(r)
	now := time.Now().UTC()
	if err := insertEvent(r, p, ip, ua, now); err != nil {
		return err
	}
	if p.topicID == nil || p.embed {
		return nil
	}
	return addTopicView(r, s, *p.topicID, ip, now)
}

func blank(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

// insertEvent is BrowserPageviewEvent.create_from_payload!; a payload
// without url, user agent or session id is discarded.
func insertEvent(r *http.Request, p payload, ip, ua string, at time.Time) error {
	if blank(p.url) || blank(p.sessionID) || strings.TrimSpace(ua) == "" || ip == "" {
		return nil
	}
	e := store.Event{
		URL: *p.url, NormalizedURLVersion: pageview.SitePathVersion, IP: ip, Referrer: p.referrer,
		NormalizedReferrerVersion: pageview.ReferrerVersion, UserAgent: pageview.Slice(ua, 1000),
		Language: p.language, Browser: pageview.Browser(pageview.Slice(ua, 1000)), SessionID: *p.sessionID,
		TopicID: p.topicID, OccurredAt: at,
	}
	if path, ok := pageview.NormalizeSitePath(*p.url); ok {
		e.NormalizedURL = &path
	}
	if p.referrer != nil {
		if ref, ok := pageview.NormalizeReferrer(*p.referrer); ok {
			e.NormalizedReferrer = &ref
		}
	}
	if p.language != nil {
		lang := pageview.NormalizeLanguage(*p.language)
		e.NormalizedLanguage = &lang
	}
	return store.InsertEvent(r.Context(), e)
}

// addTopicView is TopicsController.defer_topic_view: only topics the
// anonymous visitor can see (and that are not shared drafts) get a view.
func addTopicView(r *http.Request, s *settings.Settings, id int64, ip string, now time.Time) error {
	ctx := r.Context()
	topic, sharedDraft, found, err := store.Topic(ctx, id)
	if err != nil || !found || sharedDraft {
		return err
	}
	if !guardian.New(guardian.Anonymous(s), s).CanSeeTopic(topic) {
		return nil
	}
	ttl := time.Duration(s.Int("topic_view_duration_hours")) * time.Hour
	return store.AddTopicView(ctx, id, ip, now.Format("2006-01-02"), ttl)
}
