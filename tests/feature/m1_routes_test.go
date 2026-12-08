package feature_test

import (
	"strings"
	"testing"
)

// The M1 routes that redirect or answer without a list or topic of their
// own: the top periods, a category's top list, the post-number topic
// routes and the exceptions endpoints.

// /top/<period>(.json) is a Rails redirect to /top?period=<period>,
// keeping the format (config/routes.rb).
//
// parity:route:GET /top/all
// parity:route:GET /top/all.json
// parity:route:GET /top/daily
// parity:route:GET /top/daily.json
// parity:route:GET /top/weekly
// parity:route:GET /top/weekly.json
// parity:route:GET /top/monthly
// parity:route:GET /top/monthly.json
// parity:route:GET /top/quarterly
// parity:route:GET /top/quarterly.json
// parity:route:GET /top/yearly
// parity:route:GET /top/yearly.json
func TestTopPeriodRoutesRedirect(t *testing.T) {
	c := listClient(t)
	for _, p := range []string{"all", "daily", "weekly", "monthly", "quarterly", "yearly"} {
		c.Get("/top/"+p).AssertStatus(301).AssertHeader("Location", "http://localhost/top?period="+p)
		c.Get("/top/"+p+".json").AssertStatus(301).AssertHeader("Location", "http://localhost/top.json?period="+p)
	}
}

// /top in a browser: the list page with the top filter.
//
// parity:route:GET /top
func TestTopHTML(t *testing.T) {
	c := listClient(t)
	body := c.WithHeader("User-Agent", browserUA).Get("/top").AssertOK().AssertHeader("X-Discourse-Route", "list/top").Body
	if !strings.Contains(body, `data-preloaded`) {
		t.Fatal("no preload")
	}
}

// A category's top list (list#category_top) and its period redirects,
// which, like the reference's redirect routes, point at /l/top from the
// site root.
//
// parity:action:list#category_top
// parity:route:GET /c/*category_slug_path_with_id/l/top
// parity:route:GET /c/*category_slug_path_with_id/l/top/all
// parity:route:GET /c/*category_slug_path_with_id/l/top/daily
// parity:route:GET /c/*category_slug_path_with_id/l/top/weekly
// parity:route:GET /c/*category_slug_path_with_id/l/top/monthly
// parity:route:GET /c/*category_slug_path_with_id/l/top/quarterly
// parity:route:GET /c/*category_slug_path_with_id/l/top/yearly
func TestCategoryTop(t *testing.T) {
	c := listClient(t)
	l := getList(t, c, "/c/general/4/l/top.json")
	if l.TopicList.Filter != "top" {
		t.Fatalf("filter %q, want top", l.TopicList.Filter)
	}
	c.Get("/c/general/4/l/top").AssertOK().AssertHeader("X-Discourse-Route", "list/category_top")
	for _, p := range []string{"all", "daily", "weekly", "monthly", "quarterly", "yearly"} {
		c.Get("/c/general/4/l/top/"+p).AssertStatus(301).AssertHeader("Location", "http://localhost/l/top?period="+p)
	}
}

// The post-number topic routes: a browser at /t/:slug/:topic_id/:post_number
// gets the page; /t/:topic_id/:post_number redirects to the slugged URL;
// its JSON is the topic view near the post.
//
// parity:route:GET /t/:slug/:topic_id/:post_number
// parity:route:GET /t/:topic_id/:post_number
// parity:route:GET /t/:topic_id/:post_number.:format
func TestTopicPostNumberRoutes(t *testing.T) {
	c := topicClient(t)
	c.WithHeader("User-Agent", browserUA).Get("/t/long-topic/20/22").AssertOK().AssertHeader("X-Discourse-Route", "topics/show")
	c.WithHeader("User-Agent", browserUA).Get("/t/20/22").AssertStatus(301).AssertHeader("Location", "http://localhost/t/long-topic/20/22")
	v, _ := getView(t, c, "/t/20/22.json")
	if v.ID != 20 {
		t.Fatalf("topic %d, want 20", v.ID)
	}
}

// ExceptionsController#not_found at /404 (raised in a controller, so
// with its headers) and #not_found_body at /404-body (the page body, 200).
//
// parity:route:GET /404
// parity:route:GET /404-body
// parity:action:exceptions#not_found
// parity:action:exceptions#not_found_body
func TestExceptionsRoutes(t *testing.T) {
	c := listClient(t)
	c.WithHeader("User-Agent", browserUA).Get("/404").AssertStatus(404).AssertHeader("X-Discourse-Route", "exceptions/not_found")
	r := c.Get("/404-body").AssertOK().AssertHeader("X-Discourse-Route", "exceptions/not_found_body")
	if !strings.Contains(r.Body, `class="page-not-found"`) || strings.Contains(r.Body, "<html") {
		t.Fatalf("body is not the bare not-found page: %.200s", r.Body)
	}
}

// Without the settings the homepage cannot pick its list: a 500, not a
// guess.
func TestHomepageWithoutSettingsFails(t *testing.T) {
	c := siteTest(t)
	mustExec(t, c.Context(), `drop table site_settings`)
	if r := c.Get("/"); r.Status != 500 {
		t.Fatalf("status %d, want 500", r.Status)
	}
}
