package feature_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/redis"

	"app/compat/site"
	"app/domain/guardian"
	"app/domain/settings"
	"app/tests"
)

// siteJSONAnonKeys is the reference's anonymous /site.json key set on the
// basic fixture (research §2.5), in order.
var siteJSONAnonKeys = []string{
	"default_archetype", "notification_types", "post_types", "trust_levels", "groups", "filters",
	"anonymous_list_filters", "homepage_choices", "homepage_options", "periods", "top_menu_items",
	"anonymous_top_menu_items", "uncategorized_category_id", "user_field_max_length", "post_action_types",
	"topic_flag_types", "can_create_tag", "can_search", "can_tag_topics", "can_tag_pms", "tags_filter_regexp",
	"top_tags", "navigation_menu_site_top_tags", "topic_featured_link_allowed_category_ids", "user_themes",
	"user_color_schemes", "default_light_color_scheme", "default_dark_color_scheme", "censored_regexp",
	"custom_emoji_translation", "watched_words_replace", "watched_words_link", "categories",
	"markdown_additional_options", "hashtag_configurations", "hashtag_icons", "anonymous_sidebar_sections",
	"full_name_required_for_signup", "full_name_visible_in_signup", "email_configured",
	"upcoming_changes_with_css", "access_control", "archetypes", "user_fields", "auth_providers",
}

// siteTest starts with an empty test Redis database (tests.New selects
// REDIS_DB 15), where the anon site JSON cache lives.
func siteTest(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := tests.New(t)
	if err := redis.From(c.Context()).FlushDB(c.Context()).Err(); err != nil {
		t.Fatalf("redis: %v", err)
	}
	return c
}

// seedSiteCategories stores the snapshot's three seeded categories: the
// uncategorized category, a public one and a staff-only one.
func seedSiteCategories(t *testing.T, ctx context.Context) {
	t.Helper()
	mustExec(t, ctx, `insert into categories (id, name, name_lower, slug, user_id, position, style_type, emoji, description, topic_id, created_at, updated_at, read_restricted)
		values (1, 'Uncategorized', 'uncategorized', 'uncategorized', -1, 0, 2, 'card_file_box', null, null, now(), now(), false),
		       (3, 'Staff', 'staff', 'staff', -1, 2, 2, 'closed_lock_with_key', '<p>Private staff category.</p>', 2, now(), now(), true),
		       (4, 'General', 'general', 'general', -1, 3, 2, 'blue_book', '<p>Create topics here that don’t fit.</p>', 3, now(), now(), false)`)
	mustExec(t, ctx, `insert into topics (id, title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (2, 'About the Staff category', 'about-the-staff-category', -1, 3, 'regular', now(), now(), -1, now()),
		       (3, 'About the General category', 'about-the-general-category', -1, 4, 'regular', now(), now(), -1, now())`)
	mustExec(t, ctx, `insert into category_groups (category_id, group_id, permission_type, created_at, updated_at) values (3, 3, 1, now(), now())`)
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('uncategorized_category_id', 3, '1', now(), now())`)
}

func siteJSON(t *testing.T, body string) (map[string]json.RawMessage, []string) {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("site.json: %v\n%s", err, body)
	}
	dec := json.NewDecoder(strings.NewReader(body))
	var keys []string
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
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
	return m, keys
}

type siteCategory struct {
	ID                int64           `json:"id"`
	Name              string          `json:"name"`
	Permission        *int            `json:"permission"`
	NotificationLevel int             `json:"notification_level"`
	CanEdit           *bool           `json:"can_edit"`
	TopicURL          string          `json:"topic_url"`
	DescriptionText   *string         `json:"description_text"`
	HasChildren       bool            `json:"has_children"`
	CustomFields      json.RawMessage `json:"custom_fields"`
}

// assertSiteCategories checks Site#categories for anon on seedSiteCategories.
func assertSiteCategories(t *testing.T, raw json.RawMessage) {
	t.Helper()
	var cats []siteCategory
	if err := json.Unmarshal(raw, &cats); err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 || cats[0].ID != 1 || cats[1].ID != 4 {
		t.Fatalf("categories = %+v, want ids [1 4] (Staff is read-restricted)", cats)
	}
	general := cats[1]
	wantText := "Create topics here that don’t fit."
	if general.Permission != nil || general.NotificationLevel != 1 || general.CanEdit == nil || *general.CanEdit {
		t.Errorf("General permission/notification_level/can_edit = %+v", general)
	}
	if general.TopicURL != "/t/about-the-general-category/3" || general.DescriptionText == nil || *general.DescriptionText != wantText {
		t.Errorf("General topic_url/description_text = %+v", general)
	}
	if cats[0].Name != "Uncategorized" || cats[0].TopicURL != "/t/" {
		t.Errorf("Uncategorized = %+v", cats[0])
	}
}

// parity:route:GET /site
// parity:action:site#site
// parity:serializer:site_serializer
func TestSiteJSONAnonymousKeys(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	seedSiteCategories(t, ctx)

	r := c.Get("/site.json").AssertOK().
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("Cache-Control", "no-cache, no-store")
	if len(r.Header.Values("Set-Cookie")) != 0 {
		t.Errorf("anonymous /site.json sets cookies: %v", r.Header.Values("Set-Cookie"))
	}
	m, keys := siteJSON(t, r.Body)
	if !slices.Equal(keys, siteJSONAnonKeys) {
		t.Errorf("keys\n got %v\nwant %v", keys, siteJSONAnonKeys)
	}
	assertSiteCategories(t, m["categories"])
	if string(m["can_search"]) != "true" || string(m["uncategorized_category_id"]) != "1" || string(m["groups"]) != "[]" {
		t.Errorf("can_search %s, uncategorized_category_id %s, groups %s", m["can_search"], m["uncategorized_category_id"], m["groups"])
	}
}

// Site.json_for caches anonymous JSON in Redis under site_json, validated by
// the /site_json MessageBus last id (app/models/site.rb:272-304) and, in
// Disgo, by the source tables' fingerprint.
//
// parity:action:site#site
func TestSiteJSONAnonymousCacheFollowsMessageBusSeq(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	seedSiteCategories(t, ctx)
	rdb := redis.From(ctx)

	first := c.Get("/site.json").AssertOK().Body
	cached, err := rdb.Get(ctx, "default:site_json").Result()
	if err != nil || cached != first {
		t.Fatalf("default:site_json = %q, %v", cached, err)
	}
	if seq, _ := rdb.Get(ctx, "default:site_json_seq").Result(); seq != "0" {
		t.Errorf("default:site_json_seq = %q, want 0", seq)
	}
	if ttl := rdb.TTL(ctx, "default:site_json").Val(); ttl <= 0 || ttl.Seconds() > 1800 {
		t.Errorf("site_json TTL %v, want <= 1800s", ttl)
	}

	const marker = `{"cached":true}`
	if err := rdb.Set(ctx, "default:site_json", marker, 0).Err(); err != nil {
		t.Fatal(err)
	}
	if got := c.Get("/site.json").AssertOK().Body; got != marker {
		t.Fatalf("a valid cache entry must be served, got %.80s", got)
	}
	if err := rdb.Incr(ctx, "__mb_backlog_id_n_/site_json$|$default").Err(); err != nil {
		t.Fatal(err)
	}
	if got := c.Get("/site.json").AssertOK().Body; got != first {
		t.Fatalf("after the seq moved the JSON is recomputed, got %.80s", got)
	}
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('allow_anonymous_search', 5, 'f', now(), now())`)
	m, _ := siteJSON(t, c.Get("/site.json").AssertOK().Body)
	if string(m["can_search"]) != "false" {
		t.Errorf("after a settings write can_search = %s, want false", m["can_search"])
	}
	if seq, _ := rdb.Get(ctx, "default:site_json_seq").Result(); seq != "1" {
		t.Errorf("default:site_json_seq = %q, want 1", seq)
	}
}

// Reference with login_required: /site.json is not exempt from
// redirect_to_login_if_required, so a JSON request is NotLoggedIn.
//
// parity:action:site#site
func TestSiteJSONLoginRequiredIsNotLoggedIn(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('login_required', 5, 't', now(), now())`)
	r := c.Get("/site.json").AssertStatus(403).
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("Discourse-No-Onebox", "1")
	if r.Body != `{"errors":["You need to be logged in to do that."],"error_type":"not_logged_in"}` {
		t.Errorf("body %s", r.Body)
	}
	if n, err := redis.From(ctx).Exists(ctx, "default:site_json").Result(); err != nil || n != 0 {
		t.Errorf("login_required must not populate the anon cache (%d, %v)", n, err)
	}
}

// basicInfoBasic is the reference's /site/basic-info.json on the basic fixture.
const basicInfoBasic = `{"logo_url":"http://localhost/images/discourse-logo-sketch.png","logo_small_url":"http://localhost/images/discourse-logo-sketch-small.png","apple_touch_icon_url":"http://localhost/uploads/default/optimized/1X/_b68166f4bb46bfd2d40d915426ff6a39607e4ea_2_180x180.png","favicon_url":"http://localhost/uploads/default/optimized/1X/_b68166f4bb46bfd2d40d915426ff6a39607e4ea_2_32x32.png","title":"Disgo Test Forum","description":"","header_primary_color":"333","header_background_color":"fff","login_required":false,"locale":"en","include_in_discourse_discover":false,"mobile_logo_url":"http://localhost/images/discourse-logo-sketch.png"}`

// parity:route:GET /site/basic-info
// parity:action:site#basic_info
func TestSiteBasicInfo(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	seedBasicSettings(t, ctx)
	r := c.Get("/site/basic-info.json").AssertOK().
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("Cache-Control", "no-cache, no-store")
	if r.Body != basicInfoBasic {
		t.Errorf("body\n got %s\nwant %s", r.Body, basicInfoBasic)
	}
	if r.Header.Get("Discourse-No-Onebox") != "" {
		t.Error("Discourse-No-Onebox is only sent with login_required")
	}

	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('login_required', 5, 't', now(), now())`)
	r = c.Get("/site/basic-info.json").AssertOK().AssertHeader("Discourse-No-Onebox", "1")
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Body), &m); err != nil || m["login_required"] != true {
		t.Errorf("login_required basic-info: %v %v", m["login_required"], err)
	}
}

// Writes made outside Disgo invalidate both the anon site JSON and the
// categories cache on the next request (no FLUSHDB): the caches are keyed by
// a fingerprint of the source tables.
//
// parity:action:site#site
func TestSiteJSONRestrictingCategoryInvalidatesCaches(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	seedSiteCategories(t, ctx)
	ids := func() []int64 {
		m, _ := siteJSON(t, c.Get("/site.json").AssertOK().Body)
		var cats []struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(m["categories"], &cats); err != nil {
			t.Fatal(err)
		}
		var out []int64
		for _, x := range cats {
			out = append(out, x.ID)
		}
		return out
	}
	if got := ids(); !slices.Equal(got, []int64{1, 4}) {
		t.Fatalf("before: %v", got)
	}
	mustExec(t, ctx, `update categories set read_restricted = true where id = 4`)
	mustExec(t, ctx, `insert into category_groups (category_id, group_id, permission_type, created_at, updated_at) values (4, 3, 1, now(), now())`)
	if got := ids(); !slices.Equal(got, []int64{1}) {
		t.Fatalf("after restricting General: %v, want [1]", got)
	}
}

// Site.json_for's login_required hash (app/models/site.rb:246-270), which
// the HTML preload serves; enabled login providers and user fields included.
//
// parity:action:site#site
func TestSiteJSONForLoginRequiredHash(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	s := settings.New(settings.Defs, settings.MapValues{"login_required": "t", "tos_url": "https://example.com/tos",
		"full_name_requirement": "required_at_signup", "enable_github_logins": "t", "github_client_id": "id",
		"github_client_secret": "secret"}, nil)
	got, err := site.JSONFor(ctx, s, guardian.New(guardian.Anonymous(s), s))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"periods":["all","yearly","quarterly","monthly","weekly","daily"],` +
		`"filters":["latest","unread","new","unseen","top","read","posted","bookmarks","hot","votes"],` +
		`"anonymous_list_filters":["latest","top","hot","votes"],"user_fields":[],` +
		`"auth_providers":[{"can_connect":true,"can_revoke":true,"custom_url":null,"frame_height":null,"frame_width":null,` +
		`"icon_override":"fab-github","name":"github","pretty_name_override":null,"provider_url":"https://github.com","title_override":null}],` +
		`"full_name_required_for_signup":true,"full_name_visible_in_signup":true,` +
		`"tos_url":"https://example.com/tos","privacy_policy_url":null,` +
		`"upcoming_changes_with_css":["enable_composer_redesign","enable_main_outlet_grid_layout_change",` +
		`"enable_new_checkbox_style","floating_dismiss_topics_on_mobile","modernize_foundation_theme"]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// Reference: GET /site (HTML format) with login_required redirects to
// /login and remembers the URL; /site.json is NotLoggedIn instead.
//
// parity:action:site#site
func TestSiteHTMLLoginRequiredRedirectsToLogin(t *testing.T) {
	c := siteTest(t)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('login_required', 5, 't', now(), now())`)
	r := c.WithoutRedirects().Get("/site").AssertStatus(302).
		AssertHeader("Location", "http://localhost/login").
		AssertHeader("Discourse-No-Onebox", "1")
	if got := r.Header.Get("Set-Cookie"); got != "destination_url=http%3A%2F%2Flocalhost%2Fsite; path=/; SameSite=Lax" {
		t.Errorf("Set-Cookie %q", got)
	}
	c.WithHeader("X-Requested-With", "XMLHttpRequest").Get("/site").AssertStatus(403)
}
