package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/redis"

	"app/tests"
)

const (
	chromeUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
	pvBody   = `{"topic_id":3,"url":"http://localhost/t/x/3","referrer":"https://www.example.com/a/?utm_source=x","session_id":"abcdefabcdefabcdefabcdefabcdefab","language":"en-US","navigation":false}`
)

// pvClient is a browser on the same origin with a clean Redis.
func pvClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := siteTest(t)
	seedSiteCategories(t, c.Context())
	return c.WithHeader("Origin", "http://localhost").WithHeader("User-Agent", chromeUA).WithIP("203.0.113.9")
}

func count(t *testing.T, c *laraveltest.Client, query string) int {
	t.Helper()
	n, err := db.SelectOne[int](c.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Reference request_tracker.rb:336-343, 613-625: only the host of Origin (else
// Referer) is compared with the base URL's host.
//
// parity:model:browser_pageview_event
func TestSrvPVSameOriginDecidesStatus(t *testing.T) {
	c := tests.New(t)
	cases := []struct {
		name    string
		headers map[string]string
		status  int
	}{
		{"origin", map[string]string{"Origin": "http://localhost"}, 204},
		{"https origin, host only", map[string]string{"Origin": "https://LOCALHOST"}, 204},
		{"origin with port", map[string]string{"Origin": "http://localhost:3000"}, 204},
		{"referer fallback", map[string]string{"Referer": "http://localhost/t/x/3"}, 204},
		{"origin wins over referer", map[string]string{"Origin": "http://evil.example", "Referer": "http://localhost/"}, 403},
		{"cross origin", map[string]string{"Origin": "http://evil.example"}, 403},
		{"no origin", nil, 403},
		{"unparsable origin", map[string]string{"Origin": "http://[::1"}, 403},
		{"origin without host", map[string]string{"Origin": "null"}, 403},
	}
	for _, tc := range cases {
		cl := c
		for k, v := range tc.headers {
			cl = cl.WithHeader(k, v)
		}
		if got := cl.PostBody("/srv/pv", "application/json", []byte(`{}`)).Status; got != tc.status {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.status)
		}
	}
}

// Reference (oracle, anonymous, browser UA): one topic_views row (ip, today),
// topics.views + 1, a topic_view_stats row with anonymous_views 1 and a
// browser_pageview_events row; the same ip within the day adds nothing.
//
// parity:model:topic_view_item
// parity:model:topic_view_stat
// parity:model:browser_pageview_event
func TestSrvPVRecordsTopicViewOncePerIPAndDay(t *testing.T) {
	c := pvClient(t)
	for i := 0; i < 2; i++ {
		c.PostBody("/srv/pv", "application/json", []byte(pvBody)).AssertStatus(204)
	}
	if n := count(t, c, `select count(*) from topic_views where topic_id = 3 and ip_address = '203.0.113.9' and user_id is null and viewed_at = current_date`); n != 1 {
		t.Errorf("topic_views rows = %d, want 1", n)
	}
	if n := count(t, c, `select views from topics where id = 3`); n != 1 {
		t.Errorf("topics.views = %d, want 1", n)
	}
	if n := count(t, c, `select count(*) from topic_view_stats where topic_id = 3 and anonymous_views = 1 and logged_in_views = 0 and viewed_at = current_date`); n != 1 {
		t.Errorf("topic_view_stats rows = %d, want 1", n)
	}
	// The key lives topic_view_duration_hours (8h), like the reference's.
	ttl, err := redis.From(c.Context()).TTL(c.Context(), "default:view:3:"+today(t, c)+":ip-203.0.113.9").Result()
	if err != nil || ttl <= 0 || ttl.Hours() > 8 {
		t.Errorf("view key TTL = %v, %v", ttl, err)
	}
}

func today(t *testing.T, c *laraveltest.Client) string {
	t.Helper()
	d, err := db.SelectOne[string](c.Context(), `select to_char(current_date, 'YYYY-MM-DD')`)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// The browser_pageview_events row as the reference stores it (oracle):
// normalized url, referrer, language and browser, version stamps.
//
// parity:model:browser_pageview_event
func TestSrvPVStoresBrowserPageviewEvent(t *testing.T) {
	c := pvClient(t)
	c.PostBody("/srv/pv", "application/json", []byte(pvBody)).AssertStatus(204)
	type row struct {
		URL, NormalizedURL, Referrer, NormalizedReferrer, UserAgent, SessionID, Language, NormalizedLanguage string
		IP                                                                                                   string
		NormalizedURLVersion, NormalizedReferrerVersion, Browser, TopicID                                    int
		UserID                                                                                               *int64
	}
	rows, err := db.Select[row](c.Context(), `select url, normalized_url, referrer, normalized_referrer, user_agent, session_id, language,
		normalized_language, host(ip_address) as ip, normalized_url_version, normalized_referrer_version, browser, topic_id, user_id
		from browser_pageview_events`)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %+v, %v", rows, err)
	}
	want := row{"http://localhost/t/x/3", "/t/x/3", "https://www.example.com/a/?utm_source=x", "example.com/a", chromeUA,
		"abcdefabcdefabcdefabcdefabcdefab", "en-US", "en", "203.0.113.9", 1, 1, 1, 3, nil}
	if rows[0] != want {
		t.Errorf("row\n got %+v\nwant %+v", rows[0], want)
	}
}

// What the reference does not track: crawlers, login_required (anonymous),
// topics the visitor cannot see or that do not exist, a payload without a
// topic. The 204 is the same; only the writes differ.
//
// parity:model:topic_view_item
func TestSrvPVSkipsUntrackedViews(t *testing.T) {
	post := func(c *laraveltest.Client, body string) {
		t.Helper()
		c.PostBody("/srv/pv", "application/json", []byte(body)).AssertStatus(204)
	}
	c := pvClient(t)
	post(c.WithHeader("User-Agent", "Googlebot/2.1"), pvBody)
	post(c, `{"topic_id":2,"session_id":"s","url":"http://localhost/t/x/2"}`) // Staff category
	post(c, `{"topic_id":99,"session_id":"s","url":"http://localhost/t/x/99"}`)
	post(c, `{"session_id":"s","url":"http://localhost/"}`)
	c.PostBody("/srv/pv", "text/plain", []byte(`not json`)).AssertStatus(204) // Rails reads the body whatever its type
	post(c, `{"topic_id":"3","session_id":"s","url":"http://localhost/t/x/3","embed":true}`)
	setSetting(t, c, "login_required", "t")
	post(c, pvBody)
	if n := count(t, c, `select count(*) from topic_views`); n != 0 {
		t.Errorf("topic_views rows = %d, want 0", n)
	}
	if n := count(t, c, `select count(*) from topic_view_stats`); n != 0 {
		t.Errorf("topic_view_stats rows = %d, want 0", n)
	}
	// The one browser_pageview_events row is the topic-less page view: the
	// reference logs it for the same requests (crawlers and login_required
	// excluded) before looking at the topic.
	if n := count(t, c, `select count(*) from browser_pageview_events`); n != 4 {
		t.Errorf("browser_pageview_events rows = %d, want 4", n)
	}
}

// A topic_id past the integer column (or any float that big) names no
// topic: the event is kept without one and no view is counted.
//
// parity:model:topic_view_item
func TestSrvPVOutOfRangeTopicID(t *testing.T) {
	c := pvClient(t)
	for _, id := range []string{`99999999999`, `1e300`, `"99999999999"`, `-1e300`} {
		c.PostBody("/srv/pv", "application/json", []byte(`{"topic_id":`+id+`,"session_id":"s","url":"http://localhost/t/x/3"}`)).AssertStatus(204)
	}
	if n := count(t, c, `select count(*) from browser_pageview_events where topic_id is null`); n != 4 {
		t.Errorf("browser_pageview_events without topic = %d, want 4", n)
	}
	if n := count(t, c, `select count(*) from topic_views`); n != 0 {
		t.Errorf("topic_views rows = %d, want 0", n)
	}
}

// A payload without url or session_id is discarded as an event but still
// counts the topic view (request_tracker.rb:137-145 does not read them).
//
// parity:model:topic_view_item
func TestSrvPVEventNeedsURLAndSession(t *testing.T) {
	c := pvClient(t)
	c.PostBody("/srv/pv", "application/json", []byte(`{"topic_id":3}`)).AssertStatus(204)
	if n := count(t, c, `select count(*) from browser_pageview_events`); n != 0 {
		t.Errorf("browser_pageview_events rows = %d, want 0", n)
	}
	if n := count(t, c, `select count(*) from topic_views`); n != 1 {
		t.Errorf("topic_views rows = %d, want 1", n)
	}
}

// ActionDispatch::RemoteIp: behind a trusted (private) proxy the client is
// the last X-Forwarded-For address that is not itself a trusted proxy.
//
// parity:model:topic_view_item
func TestSrvPVUsesForwardedClientAddress(t *testing.T) {
	c := pvClient(t).WithIP("10.0.0.2").WithHeader("X-Forwarded-For", "198.51.100.1, 203.0.113.9, 10.0.0.7")
	c.PostBody("/srv/pv", "application/json", []byte(pvBody)).AssertStatus(204)
	if n := count(t, c, `select count(*) from topic_views where ip_address = '203.0.113.9'`); n != 1 {
		t.Errorf("topic_views rows for the forwarded client = %d, want 1", n)
	}
}

// Reference curl GET /srv/pv: 404 text/html (the Rails routing error page;
// the HTML body arrives with Task 8).
//
// parity:model:browser_pageview_event
func TestSrvPVGetIsNotFound(t *testing.T) {
	tests.New(t).Get("/srv/pv").AssertStatus(404).AssertHeader("Content-Type", "text/html; charset=utf-8")
}

// Reference: the tracker reads the body itself; a body that is not JSON (or
// not an object) is an empty payload, so the answer is still 204.
//
// parity:model:browser_pageview_event
func TestSrvPVToleratesMalformedJSON(t *testing.T) {
	c := pvClient(t)
	for _, body := range []string{`{"topic_id":`, `[1,2]`, `null`, ``, `"x"`} {
		c.PostBody("/srv/pv", "application/json", []byte(body)).AssertStatus(204)
	}
	if n := count(t, c, `select count(*) from topic_views`); n != 0 {
		t.Errorf("topic_views rows = %d, want 0", n)
	}
}

// TRUSTED_PROXIES replaces the default loopback/private list; "none" trusts
// nobody, so forwarded headers are ignored.
//
// parity:model:topic_view_item
func TestSrvPVTrustedProxiesFromEnv(t *testing.T) {
	for env, want := range map[string]string{"none": "10.0.0.2", "10.0.0.0/8": "203.0.113.9", "192.168.0.0/16": "10.0.0.2"} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("TRUSTED_PROXIES", env)
			c := pvClient(t).WithIP("10.0.0.2").WithHeader("X-Forwarded-For", "203.0.113.9")
			c.PostBody("/srv/pv", "application/json", []byte(pvBody)).AssertStatus(204)
			if n := count(t, c, `select count(*) from topic_views where ip_address = '`+want+`'`); n != 1 {
				t.Errorf("topic_views rows for %s = %d, want 1", want, n)
			}
		})
	}
}
