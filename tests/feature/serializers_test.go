package feature_test

import (
	"encoding/json"
	"slices"
	"testing"
)

// Serializer shapes the anonymous pages share, checked field by field
// against the reference's attribute lists (the oracle cases named in each
// marker compare the values).

func keysOf(t *testing.T, raw json.RawMessage) []string {
	t.Helper()
	_, keys := siteJSON(t, string(raw))
	return keys
}

func wantKeys(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	for _, k := range want {
		if !slices.Contains(got, k) {
			t.Errorf("%s lacks %q (has %v)", what, k, got)
		}
	}
}

// ArchetypeSerializer, PostActionTypeSerializer and TopicFlagTypeSerializer
// as /site.json embeds them.
//
// parity:serializer:archetype_serializer
// parity:serializer:post_action_type_serializer
// parity:serializer:topic_flag_type_serializer
// parity:serializer:application_serializer
func TestSiteJSONTypeSerializers(t *testing.T) {
	c := siteTest(t)
	seedSiteCategories(t, c.Context())
	mustExec(t, c.Context(), `insert into flags (id, name, name_key, description, applies_to, position, enabled, score_type, require_message, created_at, updated_at)
		values (7, 'Something Else', 'notify_moderators', 'needs attention', '{Post,Topic}', 7, true, false, true, now(), now())`)
	m, _ := siteJSON(t, c.Get("/site.json").AssertOK().Body)
	var arch []json.RawMessage
	if err := json.Unmarshal(m["archetypes"], &arch); err != nil || len(arch) == 0 {
		t.Fatalf("archetypes %s: %v", m["archetypes"], err)
	}
	wantKeys(t, "archetype", keysOf(t, arch[0]), "id", "name", "options")
	for _, key := range []string{"post_action_types", "topic_flag_types"} {
		var types []json.RawMessage
		if err := json.Unmarshal(m[key], &types); err != nil || len(types) == 0 {
			t.Fatalf("%s %s: %v", key, m[key], err)
		}
		wantKeys(t, key, keysOf(t, types[0]), "id", "name_key", "name", "description", "short_description", "is_flag",
			"require_message", "enabled", "applies_to", "is_used", "system")
	}
}

// SiteCategorySerializer < BasicCategorySerializer (BasicCategoryAttributes)
// as /site.json lists the categories.
//
// parity:serializer:site_category_serializer
// parity:serializer:basic_category_serializer
// parity:serializer:concerns/basic_category_attributes
func TestSiteJSONCategorySerializers(t *testing.T) {
	c := siteTest(t)
	seedSiteCategories(t, c.Context())
	m, _ := siteJSON(t, c.Get("/site.json").AssertOK().Body)
	var cats []json.RawMessage
	if err := json.Unmarshal(m["categories"], &cats); err != nil || len(cats) == 0 {
		t.Fatalf("categories %s: %v", m["categories"], err)
	}
	keys := keysOf(t, cats[0])
	wantKeys(t, "BasicCategoryAttributes", keys, "id", "name", "color", "text_color", "style_type", "icon", "emoji", "slug",
		"topic_count", "post_count", "position", "description", "description_text", "description_excerpt", "topic_url",
		"read_restricted", "permission", "notification_level")
	wantKeys(t, "BasicCategorySerializer", keys, "has_children", "subcategory_count", "sort_order", "sort_ascending",
		"show_subcategory_list", "num_featured_topics", "default_view", "subcategory_list_style", "default_top_period",
		"default_list_filter", "minimum_required_tags", "navigate_to_first_post_after_read", "uploaded_logo", "uploaded_background")
	wantKeys(t, "SiteCategorySerializer", keys, "allow_global_tags", "read_only_banner", "form_template_ids", "required_tag_groups", "category_types")
}

// TopicListSerializer's primary_groups and flair_groups (PrimaryGroupSerializer,
// FlairGroupSerializer) and the posters' UserPrimaryGroupMixin and
// UserFlairMixin, for a poster with both groups.
//
// parity:serializer:primary_group_serializer
// parity:serializer:flair_group_serializer
// parity:serializer:concerns/user_primary_group_mixin
// parity:serializer:concerns/user_flair_mixin
// parity:serializer:concerns/topic_tags_mixin
// parity:serializer:concerns/localized_fancy_topic_title_mixin
func TestTopicListGroupSerializers(t *testing.T) {
	c := listClient(t)
	ctx := c.Context()
	mustExec(t, ctx, `insert into groups (id, name, flair_icon, flair_bg_color, flair_color, created_at, updated_at) values (900, 'flairers', 'icon', '111111', '999999', now(), now())`)
	mustExec(t, ctx, `insert into group_users (group_id, user_id, created_at, updated_at) values (900, 2, now(), now())`)
	mustExec(t, ctx, `update users set primary_group_id = 900, flair_group_id = 900 where id = 2`)
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('tagging_enabled', 5, 't', now(), now())`)
	var l struct {
		Primary []json.RawMessage `json:"primary_groups"`
		Flair   []json.RawMessage `json:"flair_groups"`
		Users   []json.RawMessage `json:"users"`
		List    struct {
			Topics []json.RawMessage `json:"topics"`
		} `json:"topic_list"`
	}
	if err := json.Unmarshal([]byte(c.Get("/latest.json").AssertOK().Body), &l); err != nil {
		t.Fatal(err)
	}
	if len(l.Primary) != 1 || len(l.Flair) != 1 {
		t.Fatalf("primary_groups %d, flair_groups %d, want 1 each", len(l.Primary), len(l.Flair))
	}
	wantKeys(t, "PrimaryGroupSerializer", keysOf(t, l.Primary[0]), "id", "name")
	wantKeys(t, "FlairGroupSerializer", keysOf(t, l.Flair[0]), "id", "name", "flair_url", "flair_bg_color", "flair_color")
	var alice json.RawMessage
	for _, u := range l.Users {
		var x struct{ ID int64 }
		_ = json.Unmarshal(u, &x)
		if x.ID == 2 {
			alice = u
		}
	}
	if alice == nil {
		t.Fatal("alice not in users")
	}
	wantKeys(t, "a poster", keysOf(t, alice), "primary_group_name", "flair_name", "flair_url", "flair_bg_color", "flair_color", "flair_group_id")
	wantKeys(t, "a topic", keysOf(t, l.List.Topics[0]), "fancy_title", "tags", "tags_descriptions")
}

// The profile's featured badges: BadgeSerializer, BadgeTypeSerializer and
// UserBadgeSerializer sideloaded into /u/:username.json.
//
// parity:serializer:badge_serializer
// parity:serializer:badge_type_serializer
// parity:serializer:user_badge_serializer
func TestProfileBadgeSerializers(t *testing.T) {
	c := profileClient(t)
	ctx := c.Context()
	mustExec(t, ctx, `insert into badge_types (id, name, created_at, updated_at) values (900, 'Gold', now(), now()) on conflict do nothing`)
	mustExec(t, ctx, `insert into badges (id, name, description, badge_type_id, grant_count, enabled, allow_title, multiple_grant, listable, auto_revoke, show_posts, created_at, updated_at)
		values (900, 'Test badge', 'A badge for the test', 900, 1, true, false, false, true, true, false, now(), now())`)
	mustExec(t, ctx, `insert into user_badges (badge_id, user_id, granted_at, granted_by_id, featured_rank, created_at) values (900, 2, now(), -1, 1, now())`)
	var p struct {
		Badges     []json.RawMessage `json:"badges"`
		BadgeTypes []json.RawMessage `json:"badge_types"`
		UserBadges []json.RawMessage `json:"user_badges"`
	}
	if err := json.Unmarshal([]byte(c.Get("/u/alice.json").AssertOK().Body), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Badges) == 0 || len(p.BadgeTypes) == 0 || len(p.UserBadges) == 0 {
		t.Fatalf("badges %d, badge_types %d, user_badges %d", len(p.Badges), len(p.BadgeTypes), len(p.UserBadges))
	}
	wantKeys(t, "BadgeSerializer", keysOf(t, p.Badges[0]), "id", "name", "description", "grant_count", "allow_title",
		"multiple_grant", "icon", "image_url", "listable", "enabled", "badge_grouping_id", "system", "slug", "manually_grantable", "show_in_post_header", "badge_type_id")
	wantKeys(t, "BadgeTypeSerializer", keysOf(t, p.BadgeTypes[0]), "id", "name", "sort_order")
	wantKeys(t, "UserBadgeSerializer", keysOf(t, p.UserBadges[0]), "id", "granted_at", "created_at", "count", "badge_id", "granted_by_id")
}
