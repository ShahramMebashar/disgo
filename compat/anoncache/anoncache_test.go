package anoncache_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/redis"
	"go.laravel.com/web"

	"app/bootstrap"
	"app/compat/anoncache"
	"app/domain/settings"
)

const chrome = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

// get is an anonymous browser GET of target (a path, or a full URL for
// another scheme), changed by edit.
func get(target string, edit func(*http.Request)) *web.Request {
	if strings.HasPrefix(target, "/") {
		target = "http://localhost" + target
	}
	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.RequestURI = r.URL.RequestURI()
	r.Header.Set("User-Agent", chrome)
	if edit != nil {
		edit(r)
	}
	return web.NewRequest(r)
}

func cookie(name, value string) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: name, Value: value}) }
}

func header(name, value string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set(name, value) }
}

// Every segment of Helper#cache_key splits the cache by what it describes.
func TestCacheKeySegments(t *testing.T) {
	def := settings.New(settings.Defs, settings.MapValues{}, nil)
	const base = "default:ANON_CACHE_f__http_localhost/latest.json|m=false|c=false|o=false|d=true|b=false|t=|ca=false|l=en|lat=true|cm=|cs=|ds=|cl=false|cr=false"
	if got := anoncache.KeyFor(get("/latest.json", nil), def); got != base {
		t.Fatalf("base key\n got %s\nwant %s", got, base)
	}
	referer := sha256.Sum256([]byte("https://blog.example/post"))
	localeCookie := settings.MapValues{"allowed_user_locales": "fr|de", "set_locale_from_cookie": "t"}
	for _, c := range []struct {
		name   string
		target string
		edit   func(*http.Request)
		s      settings.MapValues
		want   []string
	}{
		{"mobile", "/latest.json", header("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Mobile/15E148"), nil,
			[]string{"|m=true|", "|d=true|"}},
		{"crawler", "/latest.json", header("User-Agent", "Mozilla/5.0 (compatible; Googlebot/2.1)"), nil, []string{"|c=true|"}},
		{"crawler render", "/latest.json", header("Discourse-Render", "crawler"), nil, []string{"|c=true|"}},
		{"old browser", "/latest.json", header("User-Agent", "Mozilla/4.0 (compatible; MSIE 8.0; Windows NT 6.1)"), nil,
			[]string{"|o=true|", "|d=false|"}},
		{"no user agent", "/latest.json", func(r *http.Request) { r.Header.Del("User-Agent") }, nil,
			[]string{"|m=false|c=true|o=false|d=false|"}}, // ensure_utf8(nil) is ""
		{"brotli", "/latest.json", header("Accept-Encoding", "gzip, br"), nil, []string{"|b=true|"}},
		{"theme cookie", "/latest.json", cookie("theme_ids", "7,8|2"), nil, []string{"|t=7|"}},
		{"bad theme cookie", "/latest.json", cookie("theme_ids", "x"), nil, []string{"|t=|"}},
		{"color scheme", "/latest.json", cookie("color_scheme_id", "3"), nil, []string{"|cs=3|"}},
		{"bad color scheme", "/latest.json", cookie("color_scheme_id", "3x"), nil, []string{"|cs=|"}},
		{"dark scheme", "/latest.json", cookie("dark_scheme_id", "4"), nil, []string{"|ds=4|"}},
		// Disgo's layout segment: is_crawler? alone lets a crawler and the
		// "discourse" app or a Discourse-Render: desktop request share a page.
		{"crawler layout", "/latest", header("User-Agent", "Mozilla/5.0 (compatible; Googlebot/2.1)"), nil, []string{"|c=true|", "|cl=true"}},
		{"discourse app", "/latest", header("User-Agent", "Mozilla/5.0 Discourse Hub"), nil, []string{"|c=true|", "|cl=false|cr=false"}},
		// The same layout for a crawler (request.Crawler) and the app: the
		// crawler flag itself is a segment too.
		{"desktop render", "/latest", func(r *http.Request) {
			r.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Googlebot/2.1)")
			r.Header.Set("Discourse-Render", "desktop")
		}, nil, []string{"|c=true|", "|cl=false|cr=true"}},
		{"print", "/latest?print=true", nil, nil, []string{"|cl=true"}},
		{"print route", "/t/some-topic/8/print", nil, nil, []string{"|cl=true"}},
		{"print route rendered desktop", "/t/some-topic/8/print", header("Discourse-Render", "desktop"), nil, []string{"|cl=false"}},
		{"forced color mode", "/latest.json", cookie("forced_color_mode", "dark"), nil, []string{"|cm=dark|"}},
		{"translate off", "/latest.json", cookie("automatically_translate", "false"), nil, []string{"|lat=false|"}},
		{"locale cookie honoured", "/latest.json", cookie("locale", "fr"), localeCookie, []string{"|l=fr|"}},
		{"locale cookie ignored", "/latest.json", cookie("locale", "fr"), settings.MapValues{"allowed_user_locales": "fr|de"},
			[]string{"|l=en|"}},
		{"xhr", "/latest.json", header("X-Requested-With", "xmlhttprequest"), nil, []string{"ANON_CACHE_t__http_"}},
		{"accept", "/latest.json", header("Accept", "application/json"), nil, []string{"ANON_CACHE_f_application/json_http_"}},
		{"scheme", "https://localhost/latest.json", nil, nil, []string{"_https_localhost/latest.json|"}},
		{"query", "/latest.json?page=2", nil, nil, []string{"_http_localhost/latest.json?page=2|m="}},
		{"embed referer", "/embed/comments?embed_url=x", header("Referer", "https://blog.example/post"), nil,
			[]string{"/embed/comments?embed_url=x|er=" + hex.EncodeToString(referer[:]) + "|m="}},
	} {
		s := def
		if c.s != nil {
			s = settings.New(settings.Defs, c.s, nil)
		}
		got := anoncache.KeyFor(get(c.target, c.edit), s)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: key %s\nlacks %s", c.name, got, w)
			}
		}
		// An invalid or ignored value keeps the base key.
		same := c.name == "bad theme cookie" || c.name == "bad color scheme" || c.name == "locale cookie ignored"
		if (got == base) != same {
			t.Errorf("%s: key %s, want base %v", c.name, got, same)
		}
	}
}

// Helper#cacheable?: an anonymous GET without a bypass.
func TestCacheable(t *testing.T) {
	if !anoncache.IsCacheable(get("/latest.json", nil)) {
		t.Fatal("an anonymous GET is cacheable")
	}
	for name, r := range map[string]*web.Request{
		"auth cookie":    get("/latest.json", cookie("_t", "token")),
		"bypass cookie":  get("/latest.json", cookie("_bypass_cache", "")),
		"api_key param":  get("/latest.json?api_key=k", nil),
		"Api-Key header": get("/latest.json", header("Api-Key", "k")),
		"User-Api-Key":   get("/latest.json", header("User-Api-Key", "k")),
		"srv status":     get("/srv/status", nil),
		"POST":           get("/latest.json", func(r *http.Request) { r.Method = http.MethodPost }),
		"HEAD":           get("/latest.json", func(r *http.Request) { r.Method = http.MethodHead }),
	} {
		if anoncache.IsCacheable(r) {
			t.Errorf("%s: cacheable", name)
		}
	}
}

func appRequest(ctx context.Context, path string) *web.Request {
	r := httptest.NewRequest(http.MethodGet, "http://localhost"+path, nil)
	r.RequestURI = path
	r.Header.Set("User-Agent", chrome)
	wr := web.NewRequest(r)
	*wr.Request = *wr.Request.WithContext(ctx) // the app's context, for Redis
	return wr
}

func ok200() *web.Response {
	res := web.Text("listed").WithHeader("Content-Type", "application/json; charset=utf-8").
		WithHeader("Set-Cookie", "session=secret").WithHeader("X-MiniProfiler-Ids", "abc")
	res.Header.Add("Vary", "Accept")
	res.Header.Add("Vary", "X-Requested-With")
	return res
}

// appContext is a test app's context with its Redis database emptied. The
// app has no test database (tests.New would prepare one): these tests only
// touch Redis, in a database of their own (feature tests use 15) since
// they flush it.
func appContext(t *testing.T) context.Context {
	t.Helper()
	ctx := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV": "testing", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync", "SESSION_DRIVER": "memory",
		"OTEL_SDK_DISABLED": "true", "INERTIA_SSR": "false", "REDIS_DB": "13", "REDIS_CACHE_DB": "12",
	})).Context()
	if err := redis.From(ctx).FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	return ctx
}

var defaults = settings.New(settings.Defs, settings.MapValues{}, nil)

// Helper#cache: a response the action did not mark, or that is not a 200,
// is neither counted nor stored.
func TestStoreSkipsUncacheable(t *testing.T) {
	ctx := appContext(t)
	for name, s := range map[string]struct {
		res *web.Response
		d   time.Duration
	}{
		"no ExpiresIn": {ok200(), 0},
		"not a 200":    {web.Text("missing").WithStatus(http.StatusNotFound), time.Minute},
	} {
		r := appRequest(ctx, "/"+strings.ReplaceAll(name, " ", "-"))
		for range 3 {
			if err := anoncache.Store(r, defaults, s.res, s.d); err != nil {
				t.Fatal(err)
			}
		}
		if h := s.res.Header.Get("X-Discourse-Cached"); h != "" {
			t.Errorf("%s: X-Discourse-Cached %q", name, h)
		}
	}
	if n, _ := redis.From(ctx).DBSize(ctx).Result(); n != 0 {
		t.Fatalf("uncacheable responses left %d keys", n)
	}
}

// The stored [status, headers] lose Set-Cookie and X-MiniProfiler-Ids and
// keep repeated headers joined with "\n", as Rack 2 does; both entries live
// for the duration.
func TestStoreFormat(t *testing.T) {
	ctx := appContext(t)
	r := appRequest(ctx, "/latest.json")
	for range 2 {
		if err := anoncache.Store(r, defaults, ok200(), time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	key := anoncache.KeyFor(r, defaults)
	vals, err := redis.From(ctx).MGet(ctx, key+"_body", key+"_other").Result()
	if err != nil || vals[0] != "listed" || vals[1] == nil {
		t.Fatalf("stored %v (%v)", vals, err)
	}
	var other []json.RawMessage
	var headers map[string]string
	if err := json.Unmarshal([]byte(vals[1].(string)), &other); err != nil || len(other) != 2 || string(other[0]) != "200" ||
		json.Unmarshal(other[1], &headers) != nil {
		t.Fatalf("_other %v (%v)", vals[1], err)
	}
	want := map[string]string{"Content-Type": "application/json; charset=utf-8", "Vary": "Accept\nX-Requested-With", "X-Discourse-Cached": "true"}
	if !maps.Equal(headers, want) {
		t.Fatalf("stored headers %v, want %v", headers, want)
	}
	if ttl, _ := redis.From(ctx).TTL(ctx, key+"_other").Result(); ttl <= 0 || ttl > time.Minute {
		t.Fatalf("TTL %v", ttl)
	}
}

// skip, store, then served from Redis with the stored headers back
// (repeated values split again) and never a cookie.
func TestThresholdSkipStoreThenServe(t *testing.T) {
	ctx := appContext(t)
	r := appRequest(ctx, "/top.json")
	if res, err := anoncache.Cached(r, defaults); err != nil || res != nil {
		t.Fatalf("before any store: %v, %v", res, err)
	}
	for i, want := range []string{"skip", "store"} {
		res := ok200()
		if err := anoncache.Store(r, defaults, res, time.Minute); err != nil {
			t.Fatal(err)
		}
		if got := res.Header.Get("X-Discourse-Cached"); got != want {
			t.Fatalf("miss %d: X-Discourse-Cached %q, want %q", i+1, got, want)
		}
	}
	res, err := anoncache.Cached(r, defaults)
	if err != nil || res == nil {
		t.Fatalf("after the store: %v, %v", res, err)
	}
	if res.Status != http.StatusOK || string(res.Body) != "listed" || res.Header.Get("X-Discourse-Cached") != "true" ||
		len(res.Header.Values("Vary")) != 2 || res.Header.Get("Set-Cookie") != "" || len(res.Cookies()) != 0 {
		t.Fatalf("cached %d %q %v", res.Status, res.Body, res.Header)
	}
	if other, _ := anoncache.Cached(appRequest(ctx, "/top.json?page=1"), defaults); other != nil {
		t.Fatal("another URL hit the entry")
	}
}
