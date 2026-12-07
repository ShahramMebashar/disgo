// Derived from Discourse lib/middleware/anonymous_cache.rb, app/controllers/application_controller.rb (discourse_expires_in, can_cache_content?) and config/global_settings.yml (anon_cache_store_threshold, compress_anon_cache) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package anoncache ports Middleware::AnonymousCache: anonymous GET
// responses an action marks with ExpiresIn are stored in Redis once a URL
// is requested often enough, and served from there until they expire.
package anoncache

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/redis"
	"go.laravel.com/web"

	"app/compat/request"
)

const (
	// storeThreshold is GlobalSetting.anon_cache_store_threshold: a URL is
	// stored on its second cacheable miss within the duration.
	storeThreshold = 2
	// namespace is Discourse.redis's key namespace for the default site.
	namespace = "default:"
	// header is the response header that reports what the cache did.
	header = "X-Discourse-Cached"
)

// storeScript is Helper::REDIS_STORE_SCRIPT: count a miss and keep the
// counter as long as the cached copy would live.
var storeScript = redis.NewScript(`local current = redis.call("incr", KEYS[1])
redis.call("expire",KEYS[1],ARGV[1])
return current
`)

type stateKey struct{}

// state is the request env the middleware and the action share:
// CACHEABLE_ENV and ANON_CACHE_DURATION.
type state struct {
	cacheable bool
	duration  time.Duration
}

// ExpiresIn is ApplicationController#discourse_expires_in: the response may
// be cached for d, unless the visitor is logged in (Disgo has no logins yet)
// or carries authentication data.
func ExpiresIn(r *web.Request, d time.Duration) {
	if r.CookieValue("authentication_data") != "" {
		return
	}
	if st, ok := r.Context().Value(stateKey{}).(*state); ok {
		st.duration = d
	}
}

// Cacheable is env[CACHEABLE_ENV]: this request may be served from or stored
// in the cache, so what the page embeds per response (the CSP nonce) must be
// a placeholder the Injector fills in.
func Cacheable(ctx context.Context) bool {
	st, ok := ctx.Value(stateKey{}).(*state)
	return ok && st.cacheable
}

// Middleware is Middleware::AnonymousCache#call. The queue-time branches
// (force_anonymous!, the background request 429) need the request queue
// time a front proxy reports; Disgo has none, so they never apply.
var Middleware = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	if static(r.URL.Path) {
		return next(r) // ActionDispatch::Static answers before the cache
	}
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && hasBody(r) {
		return web.HTML("").WithStatus(http.StatusRequestEntityTooLarge).
			WithHeader("Cache-Control", "private, max-age=0, must-revalidate")
	}
	h := &helper{r: r}
	blocked, err := h.blockedCrawler()
	if err != nil {
		return web.Fail(err)
	}
	if blocked {
		return web.Text("Crawler is not allowed!").WithStatus(http.StatusForbidden)
	}
	st := &state{cacheable: h.cacheable()}
	*r.Request = *r.Request.WithContext(context.WithValue(r.Context(), stateKey{}, st))
	if !st.cacheable {
		return next(r)
	}
	if res, err := h.cached(); err != nil || res != nil {
		if err != nil {
			return web.Fail(err)
		}
		return res
	}
	res := next(r)
	if err := h.store(res, st.duration); err != nil {
		return web.Fail(err)
	}
	return res
})

// static is a path ActionDispatch::Static serves from public/ before the
// application's middleware run.
func static(path string) bool {
	for _, p := range []string{"/assets/", "/images/", "/fonts/", "/javascripts/"} {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// hasBody is !env[RACK_INPUT].read(1).nil?.
func hasBody(r *web.Request) bool {
	if r.ContentLength == 0 && len(r.TransferEncoding) == 0 {
		return false
	}
	b, err := r.PeekBody(1)
	return err == nil && len(b) > 0
}

// cached is Helper#cached: the stored body and its [status, headers].
func (h *helper) cached() (*web.Response, error) {
	ctx := h.r.Context()
	key, err := h.cacheKey()
	if err != nil {
		return nil, err
	}
	vals, err := redis.From(ctx).MGet(ctx, key+"_body", key+"_other").Result()
	if err != nil {
		return nil, err
	}
	body, okBody := vals[0].(string)
	other, okOther := vals[1].(string)
	if !okBody || !okOther {
		return nil, nil
	}
	// [status, headers]; an entry that does not parse is a miss.
	var stored [2]json.RawMessage
	var status int
	var headers map[string]string
	if json.Unmarshal([]byte(other), &stored) != nil || json.Unmarshal(stored[0], &status) != nil ||
		json.Unmarshal(stored[1], &headers) != nil {
		return nil, nil
	}
	res := &web.Response{Status: status, Header: http.Header{}, Body: []byte(body)}
	for k, v := range headers {
		for _, line := range strings.Split(v, "\n") { // Rack 2 joins repeated headers with "\n"
			res.Header.Add(k, line)
		}
	}
	return res, nil
}

// store is Helper#cache: a 200 the action marked cacheable is counted, and
// stored (without cookies) from its storeThreshold-th miss on.
func (h *helper) store(res *web.Response, d time.Duration) error {
	if res.Status != 0 && res.Status != http.StatusOK || d <= 0 || res.Body == nil {
		return nil
	}
	ctx := h.r.Context()
	key, err := h.cacheKey()
	if err != nil {
		return err
	}
	secs := int64(d / time.Second)
	count, err := storeScript.Run(ctx, redis.From(ctx), []string{key + "_count"}, secs).Int64()
	if err != nil {
		return err
	}
	if count < storeThreshold {
		res.Header.Set(header, "skip")
		return nil
	}
	// Rack 2's headers hash: one string per name, repeated values joined
	// with "\n". Cookies set with WithCookie never reach res.Header, and a
	// Set-Cookie header is stripped, as is X-MiniProfiler-Ids.
	headers := make(map[string]string, len(res.Header)+1)
	for k, vs := range res.Header {
		if k != "Set-Cookie" && k != "X-Miniprofiler-Ids" {
			headers[k] = strings.Join(vs, "\n")
		}
	}
	headers[header] = "true"
	other, err := json.Marshal([]any{http.StatusOK, headers})
	if err != nil {
		return err
	}
	ttl := time.Duration(secs) * time.Second
	_, err = redis.From(ctx).TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.SetEx(ctx, key+"_body", res.Body, ttl)
		p.SetEx(ctx, key+"_other", other, ttl)
		return nil
	})
	if err != nil {
		return err
	}
	res.Header.Set(header, "store")
	return nil
}

// cacheable is Helper#cacheable?: an anonymous GET without a bypass.
func (h *helper) cacheable() bool {
	r := h.r
	return storeThreshold > 0 && !hasAuthCookie(r) && r.Method == http.MethodGet && noCacheBypass(r)
}

// hasAuthCookie is CurrentUser.has_auth_cookie?: Disgo has no sessions
// yet, so any auth token cookie counts.
func hasAuthCookie(r *web.Request) bool { return r.CookieValue("_t") != "" }

// noCacheBypass is Helper#no_cache_bypass.
func noCacheBypass(r *web.Request) bool {
	if _, err := r.Cookie("_bypass_cache"); err == nil {
		return false
	}
	return r.URL.Path != "/srv/status" && !r.URL.Query().Has("api_key") &&
		len(r.Header.Values("Api-Key")) == 0 && len(r.Header.Values("User-Api-Key")) == 0
}

// blockedCrawler is Helper#blocked_crawler?.
func (h *helper) blockedCrawler() (bool, error) {
	r := h.r
	if r.Method != http.MethodGet || r.Header.Get("X-Requested-With") == "XMLHttpRequest" { // Rack's xhr?
		return false, nil
	}
	for _, suffix := range []string{"robots.txt", "llms.txt", "srv/status"} {
		if strings.HasSuffix(r.URL.Path, suffix) {
			return false, nil
		}
	}
	if r.URL.Query().Has("api_key") || len(r.Header.Values("User-Api-Key")) > 0 || len(r.Header.Values("Api-Key")) > 0 {
		return false, nil
	}
	s, err := request.Settings(r.Context())
	if err != nil {
		return false, err
	}
	return isBlockedCrawler(s, r.UserAgent()), nil
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
