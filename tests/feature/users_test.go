package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// seedProfiles is the list forum (admin1, alice, bob; the Staff, General
// and General Sub categories) plus:
//   - hank (4): TL2 with posts, hide_profile;
//   - newbie (5): TL0 without posts (hide_new_user_profiles);
//   - ivy (6): inactive;
//   - sue (7): TL2 whose every post is in the Staff category or a message;
//   - zoe (8): TL1, a hostile name and bio.
//
// Activity (user_actions): alice's new topics 11 (public), 12 (unlisted),
// 14 (message) and 16 (public); sue's topic 15 (staff) and a reply in the
// message 14; bob liked alice's topic 11 (was_liked for alice).
func seedProfiles(t *testing.T, ctx context.Context) {
	t.Helper()
	seedLists(t, ctx)
	mustExec(t, ctx, `insert into users (id, username, username_lower, name, trust_level, admin, moderator, active, created_at, updated_at) values
		(4, 'hank', 'hank', null, 2, false, false, true, now(), now()),
		(5, 'newbie', 'newbie', null, 0, false, false, true, now(), now()),
		(6, 'ivy', 'ivy', null, 1, false, false, false, now(), now()),
		(7, 'sue', 'sue', null, 2, false, false, true, now(), now()),
		(8, 'zoe', 'zoe', 'Zoë "<b>Bold</b>" & <script>alert(1)</script>', 1, false, false, true, now(), now())`)
	mustExec(t, ctx, `insert into user_stats (user_id, new_since, post_count, topic_count, likes_received)
		select id, now(), case id when 5 then 0 when 6 then 0 else 3 end, 1, case id when 2 then 1 else 0 end from users where id > 0`)
	mustExec(t, ctx, `insert into user_options (user_id, hide_profile) select id, id = 4 from users where id > 0`)
	mustExec(t, ctx, `insert into user_profiles (user_id, views) select id, 0 from users where id > 0 and id <> 8`)
	mustExec(t, ctx, `insert into user_profiles (user_id, bio_raw, bio_cooked, location, website, views) values
		(8, 'Hi <script>', '<p>Hi &lt;script&gt; <a href="https://example.com">site</a></p>', '<i>Zürich</i>', 'https://www.example.com/zoe', 0)`)
	mustExec(t, ctx, `update topics set user_id = 7 where id = 15`)
	mustExec(t, ctx, `update posts set user_id = 7 where id = 15`)
	mustExec(t, ctx, `insert into posts (id, user_id, topic_id, post_number, raw, cooked, created_at, updated_at, sort_order, last_version_at)
		values (140, 7, 14, 2, 'raw', '<p>a private reply</p>', now(), now(), 2, now())`)
	mustExec(t, ctx, `insert into user_actions (action_type, user_id, target_topic_id, target_post_id, acting_user_id, created_at, updated_at) values
		(4, 2, 11, null, 2, now() - interval '4 days', now()),
		(4, 2, 12, null, 2, now() - interval '3 days', now()),
		(12, 2, 14, null, 2, now() - interval '3 days', now()),
		(4, 2, 16, null, 2, now() - interval '2 days', now()),
		(4, 7, 15, null, 7, now() - interval '3 days', now()),
		(5, 7, 14, 140, 7, now() - interval '1 day', now()),
		(1, 3, 11, 11, 3, now() - interval '1 hour', now()),
		(2, 2, 11, 11, 3, now() - interval '1 hour', now())`)
}

func profileClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := siteTest(t).WithHeader("Accept", "application/json")
	seedProfiles(t, c.Context())
	return c
}

func decodeObject(t *testing.T, body string) map[string]json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("%v\n%s", err, body)
	}
	return m
}

func objectKeys(t *testing.T, raw json.RawMessage) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// profileViews are the user's user_profile_views rows and user_profiles.views
// (user_profiles is keyed by user_id).
func profileViews(t *testing.T, ctx context.Context, profileID int64) (rows, views int) {
	t.Helper()
	n, err := db.Select[int](ctx, `select count(*) from user_profile_views where user_profile_id = ?`, profileID)
	if err != nil {
		t.Fatal(err)
	}
	v, err := db.Select[int](ctx, `select views from user_profiles where user_id = ?`, profileID)
	if err != nil {
		t.Fatal(err)
	}
	return n[0], v[0]
}

// users#show as JSON: the UserSerializer's anonymous attributes, no email
// or staff fields, and one profile view per visitor and day.
//
// parity:action:users#show
// parity:route:GET /u/:username.json
// parity:serializer:user_serializer
// parity:serializer:user_card_serializer
// parity:serializer:basic_user_serializer
// parity:model:user_profile_view
func TestUserShowJSON(t *testing.T) {
	c := profileClient(t)
	r := c.WithHeader("X-Forwarded-For", "203.0.113.7").Get("/u/alice.json").AssertOK().
		AssertHeader("X-Discourse-Route", "users/show").AssertHeader("X-Robots-Tag", "noindex")
	m := decodeObject(t, r.Body)
	if string(m["user_badges"]) != "[]" {
		t.Errorf("user_badges = %s", m["user_badges"])
	}
	keys := objectKeys(t, m["user"])
	for _, want := range []string{"id", "username", "avatar_template", "trust_level", "custom_fields", "can_edit", "profile_view_count", "groups", "invited_by"} {
		if !slices.Contains(keys, want) {
			t.Errorf("user lacks %s: %v", want, keys)
		}
	}
	for _, unwanted := range []string{"email", "secondary_emails", "post_count", "staged", "user_option", "can_be_deleted", "locale", "muted_category_ids"} {
		if slices.Contains(keys, unwanted) {
			t.Errorf("anonymous user JSON has %s", unwanted)
		}
	}
	if !strings.Contains(r.Body, `"profile_view_count":0`) {
		t.Errorf("the view counts after serializing: %s", r.Body)
	}
	if rows, views := profileViews(t, c.Context(), 2); rows != 1 || views != 1 {
		t.Errorf("profile views = %d rows, %d views; want 1, 1", rows, views)
	}
	c.WithHeader("X-Forwarded-For", "203.0.113.7").Get("/u/ALICE.json").AssertOK()
	if rows, views := profileViews(t, c.Context(), 2); rows != 1 || views != 1 {
		t.Errorf("a second view the same day counts again: %d rows, %d views", rows, views)
	}
	c.Get("/u/nobody.json").AssertStatus(http.StatusNotFound)
	// skip_track_visit (any value) records nothing.
	for _, q := range []string{"1", "false", ""} {
		c.WithHeader("X-Forwarded-For", "203.0.113.8").Get("/u/bob.json?skip_track_visit=" + q).AssertOK()
		c.WithHeader("X-Forwarded-For", "203.0.113.8").Get("/u/bob/card.json?skip_track_visit=" + q).AssertOK()
	}
	if rows, views := profileViews(t, c.Context(), 3); rows != 0 || views != 0 {
		t.Errorf("skip_track_visit: %d rows, %d views; want none", rows, views)
	}
	// The Ember app's XHR names JSON first in a browser-like Accept.
	xhr := c.WithHeader("X-Requested-With", "XMLHttpRequest").WithHeader("Accept", "application/json, text/javascript, */*; q=0.01")
	if r := xhr.Get("/u/alice").AssertOK(); !strings.HasPrefix(r.Body, `{"user_badges":`) {
		t.Errorf("XHR show = %.80s", r.Body)
	}
}

// HiddenProfileSerializer for hide_profile and for a new user without
// posts; InactiveUserSerializer only for the card (show 404s unless
// show_inactive_accounts).
//
// parity:serializer:hidden_profile_serializer
// parity:serializer:inactive_user_serializer
// parity:action:users#show_card
// parity:route:GET /u/:username/card.json
func TestUserHiddenAndInactive(t *testing.T) {
	c := profileClient(t)
	for _, u := range []string{"hank", "newbie"} {
		r := c.Get("/u/" + u + ".json").AssertOK()
		m := decodeObject(t, r.Body)
		if _, ok := m["user_badges"]; ok {
			t.Errorf("%s: hidden profile has user_badges", u)
		}
		want := []string{"id", "username", "name", "avatar_template", "profile_hidden", "title", "primary_group_name", "can_send_private_message_to_user"}
		if got := objectKeys(t, m["user"]); !slices.Equal(got, want) {
			t.Errorf("%s: keys = %v, want %v", u, got, want)
		}
	}
	c.Get("/u/ivy.json").AssertStatus(http.StatusNotFound)
	r := c.Get("/u/ivy/card.json?include_post_count_for=11").AssertOK()
	if want := []string{"id", "username", "name", "avatar_template", "inactive", "topic_post_count"}; !slices.Equal(objectKeys(t, decodeObject(t, r.Body)["user"]), want) {
		t.Errorf("inactive card = %s", r.Body)
	}
	setSetting(t, c, "show_inactive_accounts", "t")
	if r := c.Get("/u/ivy.json").AssertOK(); !strings.Contains(r.Body, `"inactive":true`) {
		t.Errorf("show_inactive_accounts: %s", r.Body)
	}
}

// The card: UserCardSerializer, the topic post count for a visible topic
// only, the hostile bio excerpt and location kept as data.
func TestUserCard(t *testing.T) {
	c := profileClient(t)
	r := c.Get("/u/alice/card.json?include_post_count_for=11").AssertOK().AssertHeader("X-Discourse-Route", "users/show_card")
	m := decodeObject(t, r.Body)
	keys := objectKeys(t, m["user"])
	if slices.Contains(keys, "bio_raw") || slices.Contains(keys, "can_edit") || !slices.Contains(keys, "featured_user_badge_ids") {
		t.Errorf("card keys = %v", keys)
	}
	if !strings.Contains(r.Body, `"topic_post_count":{"11":1}`) {
		t.Errorf("topic_post_count: %s", r.Body)
	}
	if r := c.Get("/u/alice/card.json?include_post_count_for=15").AssertOK(); strings.Contains(r.Body, "topic_post_count") {
		t.Errorf("a staff topic's post count leaks: %s", r.Body)
	}
	// topics.id is an integer column: a larger id finds no topic (no count, no 500).
	for _, u := range []string{"/u/alice/card.json?include_post_count_for=99999999999", "/u/alice.json?include_post_count_for=99999999999"} {
		if r := c.Get(u).AssertOK(); strings.Contains(r.Body, "topic_post_count") {
			t.Errorf("%s: out-of-range topic id counted: %s", u, r.Body)
		}
	}
	r = c.Get("/u/zoe/card.json").AssertOK()
	for _, want := range []string{`"website_name":"example.com/zoe"`, `"location":"\u003ci\u003eZürich\u003c/i\u003e"`, `\u003ca href=\"https://example.com\"\u003esite\u003c/a\u003e`} {
		if !strings.Contains(r.Body, want) {
			t.Errorf("zoe's card lacks %s: %s", want, r.Body)
		}
	}
	if strings.Contains(r.Body, "<script>") {
		t.Errorf("unescaped markup in JSON: %s", r.Body)
	}
}

// users#summary as JSON: only listable topics of visible categories, the
// one-hour cache, and 404 for a hidden profile.
//
// parity:action:users#summary
// parity:serializer:user_summary_serializer
// parity:model:user_summary
func TestUserSummaryJSON(t *testing.T) {
	c := profileClient(t)
	r := c.Get("/u/alice/summary.json").AssertOK().AssertHeader("X-Discourse-Route", "users/summary")
	var s struct {
		Topics []struct {
			ID int64 `json:"id"`
		} `json:"topics"`
		UserSummary struct {
			TopicIDs         []int64 `json:"topic_ids"`
			MostLikedByUsers []struct {
				Username string `json:"username"`
				Count    int    `json:"count"`
			} `json:"most_liked_by_users"`
			CanSeeUserActions bool `json:"can_see_user_actions"`
		} `json:"user_summary"`
	}
	if err := json.Unmarshal([]byte(r.Body), &s); err != nil {
		t.Fatal(err)
	}
	// alice: 11 (pinned), 16 (script title), 12 unlisted, 14 a message.
	if !slices.Equal(s.UserSummary.TopicIDs, []int64{16, 11}) && !slices.Equal(s.UserSummary.TopicIDs, []int64{11, 16}) {
		t.Errorf("topic_ids = %v", s.UserSummary.TopicIDs)
	}
	if len(s.UserSummary.MostLikedByUsers) != 1 || s.UserSummary.MostLikedByUsers[0].Username != "bob" {
		t.Errorf("most_liked_by_users = %+v", s.UserSummary.MostLikedByUsers)
	}
	r = c.Get("/u/sue/summary.json").AssertOK()
	if strings.Contains(r.Body, `"id":15`) || strings.Contains(r.Body, `"id":14`) {
		t.Errorf("sue's summary shows a staff topic or a message: %s", r.Body)
	}
	mustExec(t, c.Context(), `update topics set title = 'Changed' where id = 11`)
	if r2 := c.Get("/u/alice/summary.json").AssertOK(); strings.Contains(r2.Body, "Changed") {
		t.Error("the summary is cached for an hour")
	}
	c.Get("/u/hank/summary.json").AssertStatus(http.StatusNotFound)
	c.Get("/u/newbie/summary.json").AssertStatus(http.StatusNotFound)
}

type actionsJSON struct {
	UserActions []struct {
		ActionType int    `json:"action_type"`
		TopicID    int64  `json:"topic_id"`
		Username   string `json:"username"`
		Excerpt    string `json:"excerpt"`
	} `json:"user_actions"`
}

func getActions(t *testing.T, c *laraveltest.Client, query string) actionsJSON {
	t.Helper()
	r := c.Get("/user_actions.json?" + query).AssertOK()
	var a actionsJSON
	if err := json.Unmarshal([]byte(r.Body), &a); err != nil {
		t.Fatalf("%v\n%s", err, r.Body)
	}
	return a
}

// user_actions#index: restricted categories, messages and unlisted topics
// never show; private types 404; the activity tab setting hides it all.
//
// parity:action:user_actions#index
// parity:route:GET /user_actions
// parity:serializer:user_action_serializer
func TestUserActions(t *testing.T) {
	c := profileClient(t)
	a := getActions(t, c, "username=alice&filter=4,5")
	var topics []int64
	for _, ua := range a.UserActions {
		topics = append(topics, ua.TopicID)
	}
	if !slices.Equal(topics, []int64{16, 11}) {
		t.Errorf("alice's topics = %v, want [16 11]", topics)
	}
	if a := getActions(t, c, "username=sue&filter=4,5"); len(a.UserActions) != 0 {
		t.Errorf("sue's restricted activity leaks: %+v", a.UserActions)
	}
	if a := getActions(t, c, "username=sue"); len(a.UserActions) != 0 {
		t.Errorf("sue's message reply leaks: %+v", a.UserActions)
	}
	if a := getActions(t, c, "username=alice&filter=12,13"); len(a.UserActions) != 0 {
		t.Errorf("messages leak: %+v", a.UserActions)
	}
	if a := getActions(t, c, "username=alice&filter=4&offset=1&limit=1"); len(a.UserActions) != 1 || a.UserActions[0].TopicID != 11 {
		t.Errorf("paging = %+v", a.UserActions)
	}
	if a := getActions(t, c, "username=alice"); len(a.UserActions) != 2 { // was_liked (2) is private
		t.Errorf("all public types = %+v", a.UserActions)
	}
	c.Get("/user_actions.json?username=alice&filter=2").AssertStatus(http.StatusNotFound)
	c.Get("/user_actions.json?username=hank&filter=4,5").AssertStatus(http.StatusNotFound)
	c.Get("/user_actions.json?username=nobody").AssertStatus(http.StatusNotFound)
	c.Get("/user_actions.json").AssertStatus(http.StatusBadRequest)
	setSetting(t, c, "hide_user_activity_tab", "t")
	c.Get("/user_actions.json?username=alice&filter=4,5").AssertStatus(http.StatusNotFound)
}

// hide_user_profiles_from_public: every profile endpoint answers 403.
func TestUserProfilesHiddenFromPublic(t *testing.T) {
	c := profileClient(t)
	setSetting(t, c, "hide_user_profiles_from_public", "t")
	for _, p := range []string{"/u/alice.json", "/u/alice/card.json", "/u/alice/summary.json"} {
		r := c.Get(p).AssertStatus(http.StatusForbidden)
		if !strings.Contains(r.Body, `"error_type":"invalid_access"`) {
			t.Errorf("%s: %s", p, r.Body)
		}
	}
}

// users#show in HTML: the profile page with the user_<username> preload,
// also for the activity tab; the hostile name stays escaped.
//
// parity:route:GET /u/:username
// parity:route:GET /u/:username/activity
// parity:route:GET /u/:username/activity/:filter
func TestUserShowHTML(t *testing.T) {
	c := browser(t)
	mustExec(t, c.Context(), `delete from site_settings where name = 'uncategorized_category_id'`)
	seedProfiles(t, c.Context())
	for _, p := range []string{"/u/zoe", "/u/zoe/activity", "/u/zoe/activity/replies"} {
		r := c.Get(p).AssertOK().AssertHeader("X-Discourse-Route", "users/show").AssertHeader("X-Robots-Tag", "noindex")
		for _, want := range []string{`id="data-preloaded"`, `user_zoe`, `<h2 class='username'>zoe</h2>`, `Profile - zoe - `} {
			if !strings.Contains(r.Body, want) {
				t.Errorf("%s lacks %s", p, want)
			}
		}
		if strings.Contains(r.Body, "<script>alert(1)") {
			t.Errorf("%s: unescaped name", p)
		}
	}
	// A hidden profile renders the page with the hidden serializer and no bio.
	r := c.Get("/u/hank").AssertOK()
	if !strings.Contains(r.Body, `profile_hidden`) {
		t.Error("the hidden profile's preload lacks profile_hidden")
	}
	c.Get("/u/ivy").AssertStatus(http.StatusNotFound)
	// The card is an XHR endpoint: a browser gets the empty shell.
	c.Get("/u/zoe/card.json").AssertOK().AssertHeader("X-Discourse-Route", "users/show_card")
}

// Every activity and summary row the SQL filters keep is checked again with
// the guardian: a shared draft (which the reference's SQL lets through)
// never reaches an anonymous visitor.
func TestUserActivityRecheckedWithGuardian(t *testing.T) {
	c := profileClient(t)
	mustExec(t, c.Context(), `insert into shared_drafts (topic_id, category_id, created_at, updated_at) values (16, 4, now(), now())`)
	a := getActions(t, c, "username=alice&filter=4,5")
	if len(a.UserActions) != 1 || a.UserActions[0].TopicID != 11 {
		t.Errorf("activity = %+v, want topic 11 only", a.UserActions)
	}
	r := c.Get("/u/alice/summary.json").AssertOK()
	if strings.Contains(r.Body, `"id":16`) {
		t.Errorf("the shared draft reaches the summary: %s", r.Body)
	}
}

// add_noindex_header sends noindex_header_value: "noindex, nofollow" while
// the site is kept out of search engines.
//
// parity:action:users#show
// parity:action:users#summary
func TestProfileNoindexFollowsTheSiteSetting(t *testing.T) {
	c := profileClient(t)
	c.Get("/u/alice.json").AssertOK().AssertHeader("X-Robots-Tag", "noindex")
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('allow_index_in_robots_txt', 5, 'f', now(), now())`)
	c.Get("/u/alice.json").AssertOK().AssertHeader("X-Robots-Tag", "noindex, nofollow")
	c.Get("/u/alice/summary.json").AssertOK().AssertHeader("X-Robots-Tag", "noindex, nofollow")
}

// add_noindex_header checks request.get?, which is false for a HEAD.
//
// parity:action:users#show
// parity:action:users#summary
func TestProfileNoindexSkipsHead(t *testing.T) {
	c := profileClient(t)
	for _, p := range []string{"/u/alice", "/u/alice.json", "/u/alice/summary.json"} {
		if got := c.Head(p).AssertOK().Header.Get("X-Robots-Tag"); got != "" {
			t.Errorf("HEAD %s: X-Robots-Tag %q, want none", p, got)
		}
	}
}
