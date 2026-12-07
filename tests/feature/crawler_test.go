package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

const googlebot = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"

func crawlerGet(c *laraveltest.Client, ua, path string) *webtest.Response {
	return c.WithHeader("User-Agent", ua).WithHeader("Accept", "text/html").Get(path)
}

func assertCrawlerLayout(t *testing.T, r *webtest.Response) {
	t.Helper()
	r.AssertHeader("X-Discourse-Crawler-View", "true")
	if !strings.Contains(r.Body, `<body class="crawler `) || strings.Contains(r.Body, "data-preloaded") ||
		strings.Contains(r.Body, "<noscript") {
		t.Fatalf("not the crawler layout:\n%s", r.Body)
	}
	if strings.Contains(r.Body, "csp_nonce_placeholder") || strings.Contains(r.Body, "track_view_placeholder") {
		t.Fatal("an unreplaced placeholder")
	}
}

// parity:route:GET /latest
// parity:action:list#latest
func TestCrawlerLatestListsOnlyVisibleTopics(t *testing.T) {
	c := listClient(t)
	r := crawlerGet(c, googlebot, "/latest")
	r.AssertOK()
	assertCrawlerLayout(t, r)
	if !strings.Contains(r.Body, "Pinned in General") || !strings.Contains(r.Body, "&lt;script&gt;alert(1)&lt;/script&gt; in a title") {
		t.Fatal("visible topics are listed, titles escaped")
	}
	for _, hidden := range []string{"Staff only discussion", "A deleted topic", "A private message", "An unlisted topic", "<script>alert(1)"} {
		if strings.Contains(r.Body, hidden) {
			t.Errorf("the crawler sees %q", hidden)
		}
	}
	if strings.Contains(r.Body, "<title>Latest topics - ") {
		t.Fatal("the homepage's own list has no crawler title")
	}
	// Away from the homepage the crawler gets list_controller's title.
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at)
		values ('top_menu', 8, 'categories|latest|top', now(), now())`)
	r = crawlerGet(c, googlebot, "/latest")
	if got := between(r.Body, "<title>", "</title>"); !strings.HasPrefix(got, "Latest topics - ") {
		t.Fatalf("crawler title %q", got)
	}
}

// Plain curl is a crawler; desktop Chrome is not.
func TestCrawlerDetectionByUserAgent(t *testing.T) {
	c := listClient(t)
	assertCrawlerLayout(t, crawlerGet(c, "curl/8.7.1", "/latest"))
	r := crawlerGet(c, browserUA, "/latest")
	if r.Header.Get("X-Discourse-Crawler-View") != "" || !strings.Contains(r.Body, "data-preloaded") {
		t.Fatal("a browser gets the application layout")
	}
	assertCrawlerLayout(t, crawlerGet(c, browserUA, "/latest?_escaped_fragment_="))
	crawlerGet(c, googlebot, "/latest.json").AssertHeaderMissing("X-Discourse-Crawler-View")
}

// parity:route:GET /t/:slug/:topic_id
// parity:action:topics#show
func TestCrawlerTopicShowsOnlyVisiblePosts(t *testing.T) {
	c := topicClient(t)
	mustExec(t, c.Context(), `update posts set updated_at = '2026-01-02 03:04:05+00' where topic_id = 20`)
	mustExec(t, c.Context(), `update posts set updated_at = '2026-03-04 05:06:07+00' where id = 207`)
	mustExec(t, c.Context(), `update posts set updated_at = '2026-12-01 00:00:00+00' where id in (203, 206)`) // whisper, deleted
	r := crawlerGet(c, googlebot, "/t/long-topic/20")
	r.AssertOK()
	assertCrawlerLayout(t, r)
	if got, want := r.Header.Get("Last-Modified"), time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC).Format(http.TimeFormat); got != want {
		t.Errorf("Last-Modified %q, want %q", got, want)
	}
	for _, hidden := range []string{"<p>reply 3</p>", "<p>reply 5</p>", "<p>reply 6</p>"} {
		if strings.Contains(r.Body, hidden) {
			t.Errorf("the crawler sees %q", hidden)
		}
	}
	if !strings.Contains(r.Body, "<p>The <strong>first</strong> post</p>") || !strings.Contains(r.Body, "<p>reply 7</p>") {
		t.Fatal("cooked is written as stored")
	}
	if !strings.Contains(r.Body, `<link rel="next" href="/t/long-topic/20?page=2">`) {
		t.Fatal("the next page link")
	}
	r = crawlerGet(c, browserUA, "/t/long-topic/20")
	r.AssertHeaderMissing("Last-Modified")
}

func TestCrawlerTopicPrintAndRestricted(t *testing.T) {
	c := topicClient(t)
	r := crawlerGet(c, browserUA, "/t/long-topic/20?print=true")
	r.AssertOK()
	assertCrawlerLayout(t, r)
	if !strings.Contains(r.Body, "<p>reply 25</p>") || !strings.Contains(r.Body, "print-page") {
		t.Fatal("print: every post and the print script")
	}
	crawlerGet(c, googlebot, "/t/staff-only/15").AssertStatus(http.StatusNotFound).AssertHeader("X-Discourse-Crawler-View", "true")
	if body := crawlerGet(c, googlebot, "/t/staff-only/15").Body; strings.Contains(body, "Staff only discussion") {
		t.Fatal("a restricted topic's title leaks")
	}
}

// parity:route:GET /categories
// parity:action:categories#index
func TestCrawlerCategories(t *testing.T) {
	c := listClient(t)
	r := crawlerGet(c, googlebot, "/categories")
	r.AssertOK()
	assertCrawlerLayout(t, r)
	if !strings.Contains(r.Body, "General") || strings.Contains(r.Body, "Private staff category") {
		t.Fatal("public categories only")
	}
}

// parity:route:GET /c/*category_slug_path_with_id
// parity:action:list#category_default
func TestCrawlerCategoryListsSubcategories(t *testing.T) {
	c := listClient(t)
	r := crawlerGet(c, googlebot, "/c/general/4")
	r.AssertOK()
	assertCrawlerLayout(t, r)
	if !strings.Contains(r.Body, "<span itemprop='name'>General Sub</span>") {
		t.Fatal("the visible subcategory")
	}
}

// parity:route:GET /u/:username
// parity:action:users#show
func TestCrawlerUserProfileIsNoindex(t *testing.T) {
	c := listClient(t)
	r := crawlerGet(c, googlebot, "/u/alice")
	r.AssertOK().AssertHeader("X-Robots-Tag", "noindex")
	assertCrawlerLayout(t, r)
	if !strings.Contains(r.Body, "<h2 class='username'>alice</h2>") {
		t.Fatal("the user crawler view")
	}
}

// A cached crawler page is never served to a browser, nor a browser page
// to a crawler, even when both user agents count as crawlers for the cache
// (the "discourse" user agent).
func TestCrawlerAndBrowserNeverShareACacheEntry(t *testing.T) {
	c := listClient(t)
	for _, ua := range []string{googlebot, googlebot, googlebot, browserUA, browserUA, browserUA} {
		r := crawlerGet(c, ua, "/latest")
		crawl := r.Header.Get("X-Discourse-Crawler-View") == "true"
		if crawl != (ua == googlebot) || strings.Contains(r.Body, `<body class="crawler `) != crawl {
			t.Fatalf("%s got the wrong layout (cached %q)", ua, r.Header.Get("X-Discourse-Cached"))
		}
	}
	const hub = "Mozilla/5.0 Discourse Hub"
	for range 3 {
		crawlerGet(c, hub, "/top")
	}
	r := crawlerGet(c, googlebot, "/top")
	assertCrawlerLayout(t, r)
}

// The crawler homepage's noscript header carries the site description,
// escaped; other pages and browsers do not.
func TestCrawlerHomepageHeaderDescribesTheSite(t *testing.T) {
	c := listClient(t)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at)
		values ('site_description', 1, 'Talk <b>about</b> & more', now(), now())`)
	const p = "<p>Talk &lt;b&gt;about&lt;/b&gt; &amp; more</p>"
	if r := crawlerGet(c, googlebot, "/"); !strings.Contains(r.Body, p) {
		t.Fatalf("the crawler homepage header:\n%s", between(r.Body, "<header>", "</header>"))
	}
	if strings.Contains(crawlerGet(c, googlebot, "/latest").Body, p) || strings.Contains(crawlerGet(c, browserUA, "/").Body, p) {
		t.Fatal("only the crawler homepage describes the site")
	}
}

// The print route is the crawler layout for a browser too; rendered as
// desktop it is the application layout, and the two never share a cached page.
func TestCrawlerPrintRouteNeverSharesACacheEntryWithDesktop(t *testing.T) {
	c := topicClient(t)
	desktop := func() *webtest.Response {
		return c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").
			WithHeader("Discourse-Render", "desktop").Get("/t/long-topic/20/print")
	}
	for range 3 {
		assertCrawlerLayout(t, crawlerGet(c, browserUA, "/t/long-topic/20/print"))
	}
	for range 3 {
		if r := desktop(); strings.Contains(r.Body, `<body class="crawler `) || !strings.Contains(r.Body, "data-preloaded") {
			t.Fatalf("desktop render got the crawler page (cached %q)", r.Header.Get("X-Discourse-Cached"))
		}
	}
}
