package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"

	"app/commands"
)

// seedAbout is the list forum plus the staff the about page lists:
// mod1 (9, seen an hour ago), mod2 (10, hides the profile) and the
// admin-and-moderator boss (11, seen a day ago), and a like by bob.
func seedAbout(t *testing.T, ctx context.Context) {
	t.Helper()
	seedLists(t, ctx)
	mustExec(t, ctx, `insert into users (id, username, username_lower, name, title, trust_level, admin, moderator, active, last_seen_at, created_at, updated_at) values
		(9, 'mod1', 'mod1', 'Mod One', 'Keeper', 2, false, true, true, now() - interval '1 hour', now() - interval '40 days', now()),
		(10, 'mod2', 'mod2', null, null, 2, false, true, true, null, now() - interval '40 days', now()),
		(11, 'Boss', 'boss', null, null, 4, true, true, true, now() - interval '1 day', now() - interval '40 days', now())`)
	mustExec(t, ctx, `insert into user_options (user_id, hide_profile) values (9, false), (10, true), (11, false)`)
	mustExec(t, ctx, `insert into user_actions (action_type, user_id, target_topic_id, target_post_id, acting_user_id, created_at, updated_at) values
		(1, 3, 11, 11, 3, now() - interval '1 hour', now()), (2, 2, 11, 11, 3, now() - interval '1 hour', now())`)
	mustExec(t, ctx, `insert into schema_migration_details (version, name, created_at) values ('20000101000000', 'First', '2026-12-05 17:30:23.886')`)
}

func aboutClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := siteTest(t).WithHeader("Accept", "application/json")
	seedAbout(t, c.Context())
	return c
}

type aboutJSON struct {
	Users []struct {
		ID         int64   `json:"id"`
		Username   string  `json:"username"`
		Name       *string `json:"name"`
		Title      *string `json:"title"`
		LastSeenAt *string `json:"last_seen_at"`
	} `json:"users"`
	About struct {
		Stats              map[string]int    `json:"stats"`
		SiteCreationDate   string            `json:"site_creation_date"`
		Title              string            `json:"title"`
		CanSeeAboutStats   bool              `json:"can_see_about_stats"`
		ModeratorIDs       []int64           `json:"moderator_ids"`
		AdminIDs           []int64           `json:"admin_ids"`
		CategoryModerators []json.RawMessage `json:"category_moderators"`
	} `json:"about"`
}

func decodeAbout(t *testing.T, body string) aboutJSON {
	t.Helper()
	var a aboutJSON
	if err := json.Unmarshal([]byte(body), &a); err != nil {
		t.Fatalf("%v\n%s", err, body)
	}
	return a
}

// Reference curl http://localhost:9292/about.json (anon fixture): the
// moderators and admins by last_seen_at with hidden profiles left out, the
// users side-loaded once each, the cached stats.
//
// parity:route:GET /about
// parity:action:about#index
// parity:serializer:about_serializer
func TestAboutJSON(t *testing.T) {
	c := aboutClient(t)
	r := c.Get("/about.json").AssertOK().
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("X-Discourse-Route", "about/index")
	top := decodeObject(t, r.Body)
	if got := objectKeys(t, json.RawMessage(r.Body)); strings.Join(got, ",") != "users,about" {
		t.Fatalf("top-level keys %v", got)
	}
	want := "stats,description,extended_site_description,banner_image,site_creation_date,title,locale,version,https," +
		"can_see_about_stats,contact_url,contact_email,moderator_ids,admin_ids,category_moderators"
	if got := objectKeys(t, top["about"]); strings.Join(got, ",") != want {
		t.Fatalf("about keys %v", got)
	}
	a := decodeAbout(t, r.Body)
	if got := ids(a.About.ModeratorIDs); got != "9,11" {
		t.Errorf("moderator_ids %s", got)
	}
	if got := ids(a.About.AdminIDs); got != "1,11" {
		t.Errorf("admin_ids %s (admin1 was never seen: NULLs sort first)", got)
	}
	var users []string
	for _, u := range a.Users {
		users = append(users, u.Username)
	}
	if strings.Join(users, ",") != "mod1,Boss,admin1" {
		t.Errorf("users %v", users)
	}
	if u := a.Users[0]; u.Name == nil || *u.Name != "Mod One" || u.Title == nil || *u.Title != "Keeper" || u.LastSeenAt == nil {
		t.Errorf("mod1 %+v", u)
	}
	if a.About.SiteCreationDate != "2026-12-05T17:30:23.886Z" || !a.About.CanSeeAboutStats || len(a.About.CategoryModerators) != 0 {
		t.Errorf("about %+v", a.About)
	}
}

// Stat.api_stats over the list forum: listable undeleted topics, posts,
// valid users, likes and participating users, by window.
func TestAboutStats(t *testing.T) {
	c := aboutClient(t)
	r := c.Get("/about.json").AssertOK()
	top := decodeObject(t, r.Body)
	a := decodeAbout(t, r.Body)
	statKeys := objectKeys(t, mustField(t, top["about"], "stats"))
	if strings.Join(statKeys, ",") != "topics_last_day,topics_7_days,topics_30_days,topics_count,posts_last_day,posts_7_days,posts_30_days,posts_count,"+
		"users_last_day,users_7_days,users_30_days,users_count,active_users_last_day,active_users_7_days,active_users_30_days,"+
		"likes_last_day,likes_7_days,likes_30_days,likes_count,participating_users_last_day,participating_users_7_days,participating_users_30_days" {
		t.Errorf("stats keys %v", statKeys)
	}
	s := a.About.Stats
	for k, v := range map[string]int{
		// listable undeleted topics: 2-4 (9 days old), 10-12 and 15-18
		"topics_count": 10, "topics_7_days": 7, "topics_last_day": 0,
		"posts_count": 12, "posts_7_days": 9,
		"users_count": 6, "users_last_day": 3, "users_30_days": 3,
		"active_users_last_day": 1, "active_users_7_days": 2,
		"likes_count": 1, "likes_last_day": 1,
		"participating_users_last_day": 1,
	} {
		if s[k] != v {
			t.Errorf("stats %s = %d, want %d", k, s[k], v)
		}
	}
}

func mustField(t *testing.T, raw json.RawMessage, key string) json.RawMessage {
	t.Helper()
	return decodeObject(t, string(raw))[key]
}

func ids(v []int64) string {
	s := make([]string, len(v))
	for i, id := range v {
		s[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(s, ",")
}

// About.fetch_cached_stats: the stats are cached for 35 minutes under
// "about-stats", so a new topic does not show until they expire.
func TestAboutStatsAreCached(t *testing.T) {
	c := aboutClient(t)
	before := decodeAbout(t, c.Get("/about.json").AssertOK().Body).About.Stats["topics_count"]
	mustExec(t, c.Context(), `insert into topics (id, title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (40, 'A new topic', 'a-new-topic', 2, 4, 'regular', now(), now(), 2, now())`)
	if got := decodeAbout(t, c.Get("/about.json").AssertOK().Body).About.Stats["topics_count"]; got != before {
		t.Errorf("topics_count %d after a new topic, want the cached %d", got, before)
	}
	if _, ok, err := cache.Get[string](c.Context(), "about-stats"); err != nil || !ok {
		t.Fatalf("about-stats not cached: %v %v", ok, err)
	}
	if err := cache.Forget(c.Context(), "about-stats"); err != nil {
		t.Fatal(err)
	}
	if got := decodeAbout(t, c.Get("/about.json").AssertOK().Body).About.Stats["topics_count"]; got != before+1 {
		t.Errorf("topics_count %d after the cache expired, want %d", got, before+1)
	}
}

// display_eu_visitor_stats adds the visitor estimates; without GeoIP data
// no logged-in visitor is in the EU.
func TestAboutVisitorStats(t *testing.T) {
	c := aboutClient(t)
	setSetting(t, c, "display_eu_visitor_stats", "t")
	mustExec(t, c.Context(), `insert into application_requests (date, req_type, count) values
		(current_date, 17, 30), (current_date, 19, 10), (current_date - 10, 17, 5)`)
	mustExec(t, c.Context(), `insert into user_visits (user_id, visited_at, posts_read) values (2, current_date, 1), (3, current_date, 1)`)
	s := decodeAbout(t, c.Get("/about.json").AssertOK().Body).About.Stats
	// 30 anonymous page views at 5 page views per logged-in visitor: 6 + 2;
	// 35 over 30 days: 7 + 2.
	for k, v := range map[string]int{"visitors_last_day": 8, "visitors_7_days": 8, "visitors_30_days": 9, "eu_visitors_30_days": 0} {
		if got, ok := s[k]; !ok || got != v {
			t.Errorf("%s = %d (%v), want %d", k, got, ok, v)
		}
	}
}

// about_page_hidden_groups hides its members from the lists, except that
// the admins list ignores the moderators group and vice versa.
func TestAboutHiddenGroups(t *testing.T) {
	c := aboutClient(t)
	mustExec(t, c.Context(), `insert into groups (id, name, created_at, updated_at) values (41, 'quiet', now(), now())`)
	mustExec(t, c.Context(), `insert into group_users (group_id, user_id, created_at, updated_at) values (41, 9, now(), now()), (2, 11, now(), now())`)
	setSetting(t, c, "about_page_hidden_groups", "41|2")
	a := decodeAbout(t, c.Get("/about.json").AssertOK().Body)
	if got := ids(a.About.ModeratorIDs); got != "" {
		t.Errorf("moderator_ids %s", got)
	}
	if got := ids(a.About.AdminIDs); got != "1,11" {
		t.Errorf("admin_ids %s (the moderators group does not hide admins)", got)
	}
}

// Group moderators of visible categories, side-loaded with their
// categories; a restricted category's moderators are not listed.
func TestAboutCategoryModerators(t *testing.T) {
	c := aboutClient(t)
	mustExec(t, c.Context(), `insert into groups (id, name, visibility_level, members_visibility_level, created_at, updated_at) values
		(42, 'helpers', 0, 0, now(), now()), (43, 'secret', 2, 0, now(), now())`)
	mustExec(t, c.Context(), `insert into group_users (group_id, user_id, created_at, updated_at) values (42, 2, now(), now()), (42, 10, now(), now()), (43, 3, now(), now())`)
	mustExec(t, c.Context(), `insert into category_moderation_groups (category_id, group_id, created_at, updated_at) values
		(5, 42, now(), now()), (3, 42, now(), now()), (4, 43, now(), now())`)
	r := c.Get("/about.json").AssertOK()
	if got := objectKeys(t, json.RawMessage(r.Body)); strings.Join(got, ",") != "users,categories,about" {
		t.Fatalf("top-level keys %v", got)
	}
	var body struct {
		Users      []struct{ ID int64 } `json:"users"`
		Categories []struct {
			ID               int64  `json:"id"`
			Slug             string `json:"slug"`
			ParentCategoryID *int64 `json:"parent_category_id"`
		} `json:"categories"`
		About struct {
			CategoryModerators []struct {
				CategoryID   int64   `json:"category_id"`
				ModeratorIDs []int64 `json:"moderator_ids"`
			} `json:"category_moderators"`
		} `json:"about"`
	}
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatal(err)
	}
	mods := body.About.CategoryModerators
	if len(mods) != 1 || mods[0].CategoryID != 5 || ids(mods[0].ModeratorIDs) != "2" {
		t.Fatalf("category_moderators %s", r.Body)
	}
	if len(body.Categories) != 2 || body.Categories[0].ID != 4 || body.Categories[1].ID != 5 ||
		body.Categories[1].ParentCategoryID == nil || *body.Categories[1].ParentCategoryID != 4 {
		t.Errorf("categories (the parent first) %s", r.Body)
	}
	if last := body.Users[len(body.Users)-1]; last.ID != 2 {
		t.Errorf("users end with %d, want alice", last.ID)
	}
}

// redirect_to_login_if_required runs before AboutController#index: a JSON
// or XHR request gets 403 not_logged_in, a browser the login redirect with
// the destination_url cookie.
//
// parity:action:about#index
func TestAboutLoginRequired(t *testing.T) {
	c := aboutClient(t).WithoutRedirects()
	setSetting(t, c, "login_required", "t")
	r := c.Get("/about.json")
	r.AssertStatus(http.StatusForbidden).AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("X-Discourse-Route", "about/index").AssertHeader("Discourse-No-Onebox", "1")
	if r.Body != `{"errors":["You need to be logged in to do that."],"error_type":"not_logged_in"}` {
		t.Errorf("JSON %s", r.Body)
	}
	c.WithHeader("X-Requested-With", "XMLHttpRequest").WithHeader("Accept", "text/html").Get("/about").
		AssertStatus(http.StatusForbidden)
	r = c.WithHeader("Accept", "text/html").Get("/about")
	r.AssertStatus(http.StatusFound).AssertHeader("Cache-Control", "no-cache, no-store")
	if loc := r.Header.Get("Location"); !strings.HasSuffix(loc, "/login") {
		t.Errorf("Location %q", loc)
	}
	if !strings.Contains(r.Header.Get("Set-Cookie"), "destination_url=http%3A%2F%2Flocalhost%2Fabout") {
		t.Errorf("Set-Cookie %q", r.Header.Get("Set-Cookie"))
	}
}

// Reference curl -A Googlebot http://localhost:9292/about (anon fixture):
// about/index.html.erb's crawler content. The stats table reads
// stats["topic_count"], a key the stats never have, so the all-time cells
// are empty.
//
// parity:action:about#index
func TestAboutCrawlerView(t *testing.T) {
	c := siteTest(t)
	seedAbout(t, c.Context())
	setSetting(t, c, "site_description", "A <b>site</b>")
	r := crawlerGet(c, googlebot, "/about").AssertOK().AssertHeader("X-Discourse-Crawler-View", "true")
	assertCrawlerLayout(t, r)
	for _, want := range []string{
		`<section itemscope itemtype="https://schema.org/AboutPage">`,
		"<div itemprop=\"text\">\n    A &lt;b&gt;site&lt;/b&gt;\n  </div>",
		"<meta itemprop='url' content='/u/boss'>",
		`<img width="45" height="45" class="avatar" src="//localhost/letter_avatar_proxy/v4/letter/m/`,
		"              mod1\n                - Mod One\n            </span>",
		"<h2>Our Moderators</h2>",
		"<td class='title'>Topics</td>\n        <td></td>\n        <td>0</td>\n        <td>7</td>\n        <td>10</td>",
		"<td>Active users</td>\n        <td>&mdash;</td>",
	} {
		if !strings.Contains(r.Body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(r.Body, "mod2") {
		t.Error("a hidden profile is listed")
	}
	browser := c.WithHeader("Accept", "text/html").Get("/about").AssertOK()
	if strings.Contains(browser.Body, "AboutPage") {
		t.Error("a browser gets the crawler content")
	}
}

// Jobs::AboutStats refreshes the cached stats every 30 minutes.
func TestAboutStatsJobRefreshesTheCache(t *testing.T) {
	c := aboutClient(t)
	if err := cache.Put(c.Context(), "about-stats", `{"topics_count":99}`, time.Hour); err != nil {
		t.Fatal(err)
	}
	if got := decodeAbout(t, c.Get("/about.json").AssertOK().Body).About.Stats["topics_count"]; got != 99 {
		t.Fatalf("topics_count %d, want the cached 99", got)
	}
	if err := commands.RefreshAboutStats(c.Context()); err != nil {
		t.Fatal(err)
	}
	if got := decodeAbout(t, c.Get("/about.json").AssertOK().Body).About.Stats["topics_count"]; got != 10 {
		t.Errorf("topics_count %d after the job, want 10", got)
	}
}

// respond_to: an XHR's Accept header is trusted even when it looks like a
// browser's, so jQuery's JSON-first Accept gets the JSON; an HTML Accept
// gets the page (index skips check_xhr).
func TestAboutXHRFormat(t *testing.T) {
	c := siteTest(t)
	seedAbout(t, c.Context())
	xhr := c.WithHeader("X-Requested-With", "XMLHttpRequest")
	r := xhr.WithHeader("Accept", "application/json, text/javascript, */*; q=0.01").Get("/about").AssertOK()
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		t.Errorf("XHR JSON Accept: %q", r.Header.Get("Content-Type"))
	}
	r = xhr.WithHeader("Accept", "text/html").Get("/about").AssertOK()
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") {
		t.Errorf("XHR HTML Accept: %q", r.Header.Get("Content-Type"))
	}
}
