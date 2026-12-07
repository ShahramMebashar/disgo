package feature_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// detailed_404: a deleted topic anonymous visitors could otherwise see is
// 410 with the deleted_topic message; a restricted one is 403 (InvalidAccess,
// the application layout for HTML); a message asks for a login.
//
// parity:action:topics#show
// parity:action:exceptions#not_found_body
func TestDetailed404Topics(t *testing.T) {
	c := topicClient(t)
	setSetting(t, c, "detailed_404", "t")
	r := c.Get("/t/13.json")
	r.AssertStatus(http.StatusGone)
	var body struct {
		Errors    []string `json:"errors"`
		ErrorType string   `json:"error_type"`
		Extras    struct {
			Title string `json:"title"`
			HTML  string `json:"html"`
		} `json:"extras"`
	}
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatal(err)
	}
	deleted := "Oops! This topic has been deleted and is no longer available."
	if body.ErrorType != "not_found" || len(body.Errors) != 1 || body.Errors[0] != deleted ||
		body.Extras.Title != "Page Not Found" || !strings.Contains(body.Extras.HTML, `<h1 class="title">`+deleted+`</h1>`) {
		t.Errorf("410 JSON %s", r.Body)
	}

	html := c.WithHeader("Accept", "text/html").Get("/t/deleted/13")
	html.AssertStatus(http.StatusGone)
	if !strings.Contains(html.Body, `<h1 class="title">`+deleted) || strings.Contains(html.Body, "data-preloaded") {
		t.Errorf("410 page (no_ember layout) %s", html.Body)
	}

	r = c.Get("/t/15.json")
	r.AssertStatus(http.StatusForbidden)
	if !strings.Contains(r.Body, `"error_type":"invalid_access"`) || !strings.Contains(r.Body, `"title":"Access denied"`) {
		t.Errorf("403 JSON %s", r.Body)
	}
	html = c.WithHeader("Accept", "text/html").Get("/t/staff-only/15")
	html.AssertStatus(http.StatusForbidden)
	for _, want := range []string{`<title>Access denied - `, `id="data-preloaded"`, `<meta id="discourse-error" data-discourse-error="true">`,
		`<h1 class="title">Oops! That page is private.</h1>`} {
		if !strings.Contains(html.Body, want) {
			t.Errorf("403 page missing %q", want)
		}
	}

	r = c.Get("/t/14.json")
	r.AssertStatus(http.StatusForbidden)
	if !strings.Contains(r.Body, `"error_type":"not_logged_in"`) || !strings.Contains(r.Body, `"extras"`) {
		t.Errorf("message JSON %s", r.Body)
	}
	c.WithHeader("Accept", "text/html").Get("/t/pm/14").AssertStatus(http.StatusNotFound)
	c.Get("/t/13/posts.json").AssertStatus(http.StatusForbidden)
	c.Get("/t/15/post_ids.json").AssertStatus(http.StatusForbidden)
	c.Get("/t/staff-only.json").AssertStatus(http.StatusForbidden) // redirect_to_correct_topic
	c.Get("/t/99999.json").AssertStatus(http.StatusNotFound)
}

// detailed_404 with a restricted category a group admits members to: 403
// with the not_in_group message, the group and its request button.
func TestDetailed404NotInGroup(t *testing.T) {
	c := topicClient(t)
	setSetting(t, c, "detailed_404", "t")
	mustExec(t, c.Context(), `insert into groups (id, name, allow_membership_requests, visibility_level, members_visibility_level, created_at, updated_at)
		values (44, 'insiders', true, 0, 2, now(), now())`)
	mustExec(t, c.Context(), `insert into category_groups (category_id, group_id, permission_type, created_at, updated_at) values (3, 44, 1, now(), now())`)
	r := c.Get("/t/15.json")
	r.AssertStatus(http.StatusForbidden)
	var body struct {
		Errors []string `json:"errors"`
		Extras struct {
			HTML  string         `json:"html"`
			Group map[string]any `json:"group"`
		} `json:"extras"`
	}
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatal(err)
	}
	msg := "You need to request membership to the 'insiders' group to see this topic."
	if len(body.Errors) != 1 || body.Errors[0] != msg {
		t.Errorf("errors %v", body.Errors)
	}
	if !strings.Contains(body.Extras.HTML, `<h1 class="title">`+msg+`</h1>`) ||
		!strings.Contains(body.Extras.HTML, `    <a href="/groups/insiders" class='btn btn-primary'><svg class="fa d-icon svg-icon svg-node" aria-hidden="true"><svg id="user-plus"`) ||
		!strings.Contains(body.Extras.HTML, "</svg>\n Request Membership</a>\n</div>") {
		t.Errorf("html %s", body.Extras.HTML)
	}
	if body.Extras.Group["name"] != "insiders" || body.Extras.Group["can_see_members"] != false {
		t.Errorf("group %v", body.Extras.Group)
	}
	if _, ok := body.Extras.Group["user_count"]; ok {
		t.Error("user_count of a group whose members are hidden")
	}
}

// set_layout picks the crawler layout for a crawler's InvalidAccess page.
func TestDetailed404CrawlerLayout(t *testing.T) {
	c := listClient(t)
	setSetting(t, c, "detailed_404", "t")
	r := crawlerGet(c, googlebot, "/c/staff/3")
	r.AssertStatus(http.StatusForbidden).AssertHeader("X-Discourse-Crawler-View", "true")
	assertCrawlerLayout(t, r)
	if !strings.Contains(r.Body, `<h1 class="title">Oops! That page is private.</h1>`) {
		t.Error("no forbidden page")
	}
}
