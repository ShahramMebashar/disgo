package feature_test

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/compat/layout"
	"app/tests"
)

// browserUA is a desktop browser: crawlers get another layout.
const browserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

func browser(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := siteTest(t).WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html")
	seedBasicSettings(t, c.Context())
	seedFoundationTheme(t, c.Context())
	return c
}

// seedFoundationTheme stores the basic fixture's default theme: Foundation
// (-1) with the seeded Dark palette (13) as its dark scheme.
func seedFoundationTheme(t *testing.T, ctx context.Context) {
	t.Helper()
	mustExec(t, ctx, `insert into color_schemes (id, name, base_scheme_id, user_selectable, created_at, updated_at)
		values (13, 'Dark', '-2', true, now(), now())`)
	mustExec(t, ctx, `insert into themes (id, name, user_id, dark_color_scheme_id, created_at, updated_at)
		values (-1, 'Foundation', -1, 13, now(), now())`)
}

var preloadRe = regexp.MustCompile(`(?s)<script type="application/json" id="data-preloaded">(.*?)</script>`)

// preloadKeys decodes the data-preloaded script: its keys in order and values.
func preloadKeys(t *testing.T, body string) ([]string, map[string]string) {
	t.Helper()
	m := preloadRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no data-preloaded script")
	}
	dec := json.NewDecoder(strings.NewReader(m[1]))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	values := map[string]string{}
	for dec.More() {
		k, _ := dec.Token()
		var v string
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("preload %v: %v", k, err)
		}
		keys = append(keys, k.(string))
		values[k.(string)] = v
	}
	return keys, values
}

var anonPreloadKeys = []string{"site", "siteSettings", "themeSiteSettingOverrides", "customHTML", "banner",
	"customEmoji", "isReadOnly", "isStaffWritesOnly", "activatedThemes", "upcomingChanges"}

// The controller's preloaded keys come first: store_preloaded runs in the
// action, before the layout adds the anonymous data
// (lib/application_layout_preloader.rb:25-41,128-148).
func TestPreloadOrderControllerKeyFirst(t *testing.T) {
	got := layout.PreloadedJSON(
		[]layout.PreloadEntry{{Key: "topic_list", JSON: `{"a":1}`}},
		[]layout.PreloadEntry{{Key: "site", JSON: `{}`}, {Key: "isReadOnly", JSON: `false`}})
	want := `{"topic_list":"{\"a\":1}","site":"{}","isReadOnly":"false"}`
	if got != want {
		t.Fatalf("preload = %s, want %s", got, want)
	}
}

// preloaded_json (application_helper.rb:1189-1199): every value goes through
// escape_unicode (U+2028 becomes the text "&#x2028;", "</" the text
// "\u003C/"), the controller's after store_preloaded's "</" -> "<\/"; then
// Hash#to_json escapes <, >, &, U+2028 and U+2029. Checked against the
// reference with short_site_description "a</script>b\u2028c\u2029d&e>f"
// (the setter strips the tag; the rest encodes as here).
func TestPreloadEscaping(t *testing.T) {
	value := "{\"d\":\"a</script>b\u2028c\u2029d&e\"}"
	got := layout.PreloadedJSON(
		[]layout.PreloadEntry{{Key: "topic_list", JSON: value}},
		[]layout.PreloadEntry{{Key: "siteSettings", JSON: value}})
	want := `{"topic_list":"{\"d\":\"a\u003c\\/script\u003eb\u0026#x2028;c\u2029d\u0026e\"}",` +
		`"siteSettings":"{\"d\":\"a\\u003C/script\u003eb\u0026#x2028;c\u2029d\u0026e\"}"}`
	if got != want {
		t.Fatalf("preload =\n%s\nwant\n%s", got, want)
	}
}

var nonceRe = regexp.MustCompile(`nonce="([^"]*)"`)
var cspNonceRe = regexp.MustCompile(`'nonce-([^']*)'`)

// The CSP nonce is random per request, and every inline script carries it
// (ContentSecurityPolicy::Middleware replaces the placeholder).
func TestCSPNoncePerRequest(t *testing.T) {
	c := browser(t)
	var seen []string
	for range 2 {
		r := c.Get("/about").AssertOK()
		csp := r.Header.Get("Content-Security-Policy")
		m := cspNonceRe.FindStringSubmatch(csp)
		if m == nil || len(m[1]) < 16 {
			t.Fatalf("CSP = %q", csp)
		}
		want := "base-uri 'self'; object-src 'none'; script-src 'nonce-" + m[1] +
			"' 'strict-dynamic' 'wasm-unsafe-eval'; worker-src 'self' blob:; frame-ancestors 'self'; manifest-src 'self'"
		if csp != want {
			t.Errorf("CSP = %q, want %q", csp, want)
		}
		attrs := nonceRe.FindAllStringSubmatch(r.Body, -1)
		if len(attrs) < 5 {
			t.Fatalf("%d nonce attributes", len(attrs))
		}
		for _, a := range attrs {
			if a[1] != m[1] {
				t.Fatalf("nonce attribute %q, header %q", a[1], m[1])
			}
		}
		seen = append(seen, m[1])
	}
	if seen[0] == seen[1] {
		t.Error("the nonce must change per request")
	}
}

// Reference GET /about as a browser (basic fixture): the Ember shell with the
// anonymous preload, the security headers and the route header. The about
// JSON itself is Task 14.
//
// parity:route:GET /about
// parity:action:about#index
func TestAboutHTMLShellBoots(t *testing.T) {
	r := browser(t).Get("/about").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertHeader("X-Discourse-Route", "about/index").
		AssertHeader("Cache-Control", "no-cache, no-store").
		AssertHeader("Vary", "Accept, X-Requested-With").
		AssertHeader("X-Frame-Options", "SAMEORIGIN").
		AssertHeader("X-XSS-Protection", "0").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("X-Permitted-Cross-Domain-Policies", "none").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeader("Cross-Origin-Opener-Policy", "same-origin-allow-popups").
		AssertHeader("X-Discourse-TrackView", "1")
	keys, values := preloadKeys(t, r.Body)
	if strings.Join(keys, ",") != strings.Join(anonPreloadKeys, ",") {
		t.Fatalf("preload keys %v, want %v", keys, anonPreloadKeys)
	}
	if values["isReadOnly"] != "false" || values["customHTML"] != `{"top":"","footer":""}` {
		t.Errorf("isReadOnly %q customHTML %q", values["isReadOnly"], values["customHTML"])
	}
	for _, want := range []string{
		"<title>About - Disgo Test Forum</title>",
		`<html lang="en" class="text-size-normal anon">`,
		`<meta property="og:title" content="About - Disgo Test Forum" />`,
		`<noscript data-path="/about">`,
		`data-discourse-entrypoint="discourse"`,
		`<script type="importmap"`,
		`<link rel="canonical" href="http://localhost/about" />`,
	} {
		if !strings.Contains(r.Body, want) {
			t.Errorf("body lacks %s", want)
		}
	}
}

// A browser GET /session/csrf (no XHR, no .json) is the Ember shell:
// check_xhr renders the application layout (application_controller.rb).
//
// parity:action:session#csrf
func TestSessionCSRFBrowserShell(t *testing.T) {
	r := browser(t).Get("/session/csrf").AssertOK().
		AssertHeader("Content-Type", "text/html; charset=utf-8").
		AssertHeader("X-Discourse-Route", "session/csrf")
	keys, _ := preloadKeys(t, r.Body)
	if len(keys) != len(anonPreloadKeys) {
		t.Errorf("preload keys %v", keys)
	}
}

// parity:action:exceptions#not_found
func TestNotFoundHTML(t *testing.T) {
	c := browser(t)
	mustExec(t, c.Context(), `insert into categories (id, name, name_lower, slug, user_id, color, text_color, style_type, emoji, topic_id, created_at, updated_at, read_restricted)
		values (3, 'Staff', 'staff', 'staff', -1, 'E45735', 'FFFFFF', 2, 'closed_lock_with_key', 2, now(), now(), true),
		       (4, 'General', 'general', 'general', -1, '0088CC', 'FFFFFF', 2, 'blue_book', 3, now(), now(), false)`)
	mustExec(t, c.Context(), `insert into topics (id, title, fancy_title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (2, 'About the Staff category', null, 'about-the-staff-category', -1, 3, 'regular', now(), now(), -1, now()),
		       (3, 'About the General category', null, 'about-the-general-category', -1, 4, 'regular', now(), now(), -1, now()),
		       (4, 'Guidelines', null, 'guidelines', -1, 3, 'regular', now(), now(), -1, now()),
		       (5, 'Welcome :wave:', 'Welcome &amp; :wave:', 'welcome', -1, 4, 'regular', now() - interval '1 day', now(), -1, now()),
		       (7, 'Welcome to the test forum', null, 'welcome-to-the-test-forum', -1, 4, 'regular', now(), now(), -1, now())`)
	mustExec(t, c.Context(), `insert into top_topics (topic_id, monthly_score) values (7, 0.3), (5, 0)`)
	for _, path := range []string{"/no-such-page", "/srv/pv"} {
		r := c.Get(path).AssertStatus(404).
			AssertHeader("Content-Type", "text/html; charset=utf-8").
			AssertHeader("Cache-Control", "no-cache, no-store")
		for _, want := range []string{
			"<title>Page Not Found - Disgo Test Forum</title>",
			`<body class="no-ember ">`,
			`<div id="main-outlet" class="wrap not-found-container">`,
			`<h1 class="title">Oops! That page doesn’t exist or is private.</h1>`,
			`<link rel="canonical" href="http://localhost/404" />`,
			`<meta id="discourse-error" data-discourse-error="true">`,
			`data-discourse-entrypoint="js/pageview"`,
			`<h2 class="popular-topics-title">Popular topics</h2>`,
			`<a href="/t/welcome-to-the-test-forum/7">Welcome to the test forum</a><a class='badge-category__wrapper ' href='/c/general/4'>` +
				`<span data-category-id='4' style='--category-badge-color: #0088CC; --category-badge-text-color: #FFFFFF;' data-drop-close='true' class='badge-category --style-emoji '>` +
				`<img src="/images/emoji/twitter/blue_book.png?v=16" title="blue_book" class="emoji" alt="blue_book" loading="lazy" width="20" height="20">` +
				`<span class='badge-category__name'>General</span></span></a>`,
			`<a href="/t/welcome/5">Welcome &amp; <img src="/images/emoji/twitter/wave.png?v=16" title="wave" class="emoji" alt="wave" loading="lazy" width="20" height="20"></a>`,
		} {
			if !strings.Contains(r.Body, want) {
				t.Errorf("%s: body lacks %s", path, want)
			}
		}
		// Neither a read-restricted category's topic nor a category definition is listed.
		for _, unwanted := range []string{"/t/guidelines/4", "/t/about-the-general-category/3"} {
			if strings.Contains(r.Body, unwanted) {
				t.Errorf("%s: body lists %s", path, unwanted)
			}
		}
	}
}

// users#summary in HTML: the shell with the profile's meta data, or the 404
// page when the profile is hidden (hide_new_user_profiles: a TL1 user with no
// posts).
//
// parity:route:GET /u/:username/summary
// parity:action:users#summary
func TestUserSummaryHTML(t *testing.T) {
	c := browser(t)
	mustExec(t, c.Context(), `insert into users (id, username, username_lower, trust_level, admin, active, created_at, updated_at)
		values (1, 'admin1', 'admin1', 4, true, true, now(), now()), (2, 'alice', 'alice', 1, false, true, now(), now())`)
	r := c.Get("/u/admin1/summary").AssertOK().
		AssertHeader("X-Discourse-Route", "users/summary").
		AssertHeader("X-Robots-Tag", "noindex")
	for _, want := range []string{
		"Profile - admin1 - Disgo Test Forum",
		`<meta property="og:title" content="admin1" />`,
		`<h2 class='username'>admin1</h2>`,
	} {
		if !strings.Contains(r.Body, want) {
			t.Errorf("body lacks %s", want)
		}
	}
	c.Get("/u/alice/summary").AssertStatus(404).
		AssertHeader("X-Discourse-Route", "users/summary").
		AssertHeader("X-Robots-Tag", "noindex")
	c.Get("/u/nobody/summary").AssertStatus(404)
	setSetting(t, c, "login_required", "t")
	c.WithoutRedirects().Get("/u/admin1/summary").AssertStatus(302).AssertHeader("Location", "http://localhost/login")
	r = c.WithHeader("X-Requested-With", "XMLHttpRequest").Get("/u/admin1/summary").AssertStatus(403)
	if want := `{"errors":["You need to be logged in to do that."],"error_type":"not_logged_in"}`; r.Body != want {
		t.Errorf("login required JSON = %s, want %s", r.Body, want)
	}
}

// The exceptions app answers an unrouted JSON request with the bare error;
// the path's extension does not count (it sees /404).
//
// parity:action:exceptions#not_found
func TestNotFoundJSON(t *testing.T) {
	c := tests.New(t)
	r := c.WithHeader("Accept", "application/json").Get("/no-such-page").AssertStatus(404).
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("Cache-Control", "no-cache, no-store")
	if want := `{"errors":["The requested URL or resource could not be found."],"error_type":"not_found"}`; r.Body != want {
		t.Errorf("body = %s, want %s", r.Body, want)
	}
	c.Get("/no-such.json").AssertStatus(404).AssertHeader("Content-Type", "text/html; charset=utf-8")
}

// Each listed topic passes the guardian's discover check, built from its
// row: a shared draft in a public category passes the SQL but not the guardian.
//
// parity:action:exceptions#not_found
func TestNotFoundTopicsRecheckedByGuardian(t *testing.T) {
	c := browser(t)
	mustExec(t, c.Context(), `insert into categories (id, name, name_lower, slug, user_id, created_at, updated_at)
		values (4, 'General', 'general', 'general', -1, now(), now())`)
	mustExec(t, c.Context(), `insert into topics (id, title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (7, 'Open topic', 'open-topic', -1, 4, 'regular', now(), now(), -1, now()),
		       (8, 'Draft topic', 'draft-topic', -1, 4, 'regular', now(), now(), -1, now())`)
	mustExec(t, c.Context(), `insert into top_topics (topic_id, monthly_score) values (7, 1), (8, 2)`)
	mustExec(t, c.Context(), `insert into shared_drafts (topic_id, category_id, created_at, updated_at) values (8, 4, now(), now())`)
	body := c.Get("/no-such-page").AssertStatus(404).Body
	if !strings.Contains(body, "/t/open-topic/7") {
		t.Error("the open topic is not listed")
	}
	if strings.Contains(body, "/t/draft-topic/8") {
		t.Error("the shared draft is listed")
	}
}

// The topics partial is cached for ten minutes per locale (and data
// version), as build_not_found_page caches it: a new topic shows up later.
func TestNotFoundTopicsCached(t *testing.T) {
	c := browser(t)
	mustExec(t, c.Context(), `insert into categories (id, name, name_lower, slug, user_id, created_at, updated_at)
		values (4, 'General', 'general', 'general', -1, now(), now())`)
	mustExec(t, c.Context(), `insert into topics (id, title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (7, 'First topic', 'first-topic', -1, 4, 'regular', now(), now(), -1, now())`)
	if !strings.Contains(c.Get("/no-such-page").AssertStatus(404).Body, "/t/first-topic/7") {
		t.Fatal("first topic not listed")
	}
	mustExec(t, c.Context(), `insert into topics (id, title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (8, 'Second topic', 'second-topic', -1, 4, 'regular', now(), now(), -1, now())`)
	if strings.Contains(c.Get("/no-such-page").AssertStatus(404).Body, "/t/second-topic/8") {
		t.Error("the cached partial was rendered again")
	}
}
