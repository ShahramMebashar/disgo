package guardian_test

import (
	"testing"

	"app/domain/category"
	"app/domain/guardian"
	"app/domain/settings"
)

func anon(t *testing.T, overrides settings.MapValues) *guardian.Guardian {
	t.Helper()
	s := settings.New(settings.Defs, overrides, nil)
	return guardian.New(guardian.Anonymous(s), s)
}

var (
	public     = category.Category{ID: 4, Name: "General"}
	restricted = category.Category{ID: 3, Name: "Staff", ReadRestricted: true}
)

func TestAnonCannotSeeReadRestrictedCategory(t *testing.T) {
	g := anon(t, nil)
	if !g.CanSeeCategory(public) {
		t.Error("anon must see a public category")
	}
	if g.CanSeeCategory(restricted) {
		t.Error("anon must not see a read-restricted category")
	}
	got := g.AllowedCategoryIDs([]category.Category{public, restricted, {ID: 7, ReadRestricted: true, ParentCategoryID: 3}, {ID: 5, ParentCategoryID: 4}})
	if len(got) != 2 || got[0] != 4 || got[1] != 5 {
		t.Errorf("AllowedCategoryIDs = %v, want [4 5]", got)
	}
}

func TestAnonCanSeeUnlistedTopicByDirectLinkButNotInLists(t *testing.T) {
	g := anon(t, nil)
	unlisted := guardian.TopicFacts{ID: 1, Category: &public, Visible: false}
	if !g.CanSeeTopic(unlisted) {
		t.Error("an unlisted topic is readable by direct link")
	}
	if g.CanDiscoverTopic(unlisted) {
		t.Error("an unlisted topic must not be listed for anon")
	}
	listed := guardian.TopicFacts{ID: 2, Category: &public, Visible: true}
	if !g.CanSeeTopic(listed) || !g.CanDiscoverTopic(listed) {
		t.Error("a visible public topic is readable and listable")
	}
	for name, tf := range map[string]guardian.TopicFacts{
		"deleted":         {ID: 3, Category: &public, Visible: true, Deleted: true},
		"private message": {ID: 4, Visible: true, PrivateMessage: true},
		"shared draft":    {ID: 5, Category: &public, Visible: true, SharedDraft: true},
		"restricted":      {ID: 6, Category: &restricted, Visible: true},
	} {
		if g.CanSeeTopic(tf) {
			t.Errorf("anon must not see a %s topic", name)
		}
	}
}

func TestAnonCannotSeeWhisperDeletedOrHiddenPost(t *testing.T) {
	g := anon(t, nil)
	topic := guardian.TopicFacts{ID: 1, Category: &public, Visible: true}
	for name, p := range map[string]guardian.PostFacts{
		"whisper": {Topic: &topic, PostType: guardian.PostTypeWhisper},
		"deleted": {Topic: &topic, PostType: guardian.PostTypeRegular, Deleted: true},
		"hidden":  {Topic: &topic, PostType: guardian.PostTypeRegular, Hidden: true},
		"in a restricted topic": {Topic: &guardian.TopicFacts{ID: 2, Category: &restricted, Visible: true},
			PostType: guardian.PostTypeRegular},
	} {
		if g.CanSeePost(p) {
			t.Errorf("anon must not see a %s post", name)
		}
	}
	for _, pt := range []int{guardian.PostTypeRegular, guardian.PostTypeModeratorAction, guardian.PostTypeSmallAction} {
		if !g.CanSeePost(guardian.PostFacts{Topic: &topic, PostType: pt}) {
			t.Errorf("anon must see a post of type %d", pt)
		}
	}
	granular := anon(t, settings.MapValues{"granular_anonymous_and_logged_in_groups_permissions": "t", "hidden_post_visible_groups": "4"})
	if !granular.CanSeePost(guardian.PostFacts{Topic: &topic, PostType: guardian.PostTypeRegular, Hidden: true}) {
		t.Error("granular permissions with anonymous_users in hidden_post_visible_groups show hidden posts")
	}
}

func TestHideNewUserProfilesHidesTL0WithoutPosts(t *testing.T) {
	g := anon(t, nil)
	cases := []struct {
		name string
		user guardian.UserFacts
		want bool
	}{
		{"tl0 without posts", guardian.UserFacts{ID: 1, TrustLevel: 0}, false},
		{"tl0 with posts", guardian.UserFacts{ID: 2, TrustLevel: 0, PostCount: 3}, false},
		{"tl1 without posts", guardian.UserFacts{ID: 3, TrustLevel: 1}, false},
		{"tl1 with posts", guardian.UserFacts{ID: 4, TrustLevel: 1, PostCount: 1}, true},
		{"tl2 without posts", guardian.UserFacts{ID: 5, TrustLevel: 2}, true},
		{"hidden profile", guardian.UserFacts{ID: 6, TrustLevel: 2, PostCount: 5, HideProfile: true}, false},
		{"staff tl0", guardian.UserFacts{ID: 7, Staff: true}, true},
		{"hidden staff", guardian.UserFacts{ID: 8, Staff: true, HideProfile: true, TrustLevel: 4}, false},
	}
	for _, c := range cases {
		if got := g.CanSeeProfile(c.user); got != c.want {
			t.Errorf("%s: CanSeeProfile = %v, want %v", c.name, got, c.want)
		}
	}
	off := anon(t, settings.MapValues{"hide_new_user_profiles": "f"})
	if !off.CanSeeProfile(guardian.UserFacts{ID: 1}) {
		t.Error("with hide_new_user_profiles off a TL0 user without posts is visible")
	}
	private := anon(t, settings.MapValues{"hide_user_profiles_from_public": "t"})
	if private.PublicCanSeeProfiles() || private.CanSeeProfile(guardian.UserFacts{ID: 4, TrustLevel: 3, PostCount: 9}) {
		t.Error("hide_user_profiles_from_public hides every profile from anon")
	}
}

func TestAnonSiteWideRules(t *testing.T) {
	g := anon(t, nil)
	if !g.CanSearch() || g.LoginRequired() || !g.PublicCanSeeProfiles() || !g.CanSeeUserActions(guardian.UserFacts{ID: 1}, nil) {
		t.Error("defaults: anon can search, see profiles and activity; login not required")
	}
	if g.CanLazyLoadCategories() || g.CanCreateTag() || g.CanTagTopics() || g.CanTagPMs() || g.CanSeeWhispers() || g.IsAdmin() {
		t.Error("anon has no staff, tagging or lazy-load abilities")
	}
	g = anon(t, settings.MapValues{"allow_anonymous_search": "f", "login_required": "t", "hide_user_activity_tab": "t"})
	if g.CanSearch() || !g.LoginRequired() || g.CanSeeUserActions(guardian.UserFacts{ID: 1}, nil) {
		t.Error("allow_anonymous_search, login_required and hide_user_activity_tab apply")
	}
}

// Missing facts deny: a topic without a category (can_see_category?(nil),
// category_guardian.rb:38) and a post without a topic (post_guardian.rb:577).
func TestAnonMissingFactsDeny(t *testing.T) {
	g := anon(t, nil)
	if g.CanSeeTopic(guardian.TopicFacts{ID: 1, Visible: true}) || g.CanDiscoverTopic(guardian.TopicFacts{ID: 1, Visible: true}) {
		t.Error("a topic without a category is invisible")
	}
	if g.CanSeePost(guardian.PostFacts{ID: 1, PostType: guardian.PostTypeRegular}) {
		t.Error("a post without a topic is invisible")
	}
}

// Staged users count as every trust level (User#has_trust_level?, user.rb:1435).
func TestStagedUserCountsAsTrusted(t *testing.T) {
	g := anon(t, nil)
	if !g.CanSeeProfile(guardian.UserFacts{ID: 9, Staged: true}) {
		t.Error("a staged user without posts passes the new-user profile rule")
	}
}

// can_see_user_actions? (user_guardian.rb:312-316): anonymous visitors never
// see the private action types; restrict_user_fields? (:170-172) hides a
// new user's profile details.
func TestAnonUserActionsAndRestrictedFields(t *testing.T) {
	g := anon(t, nil)
	u := guardian.UserFacts{ID: 3, TrustLevel: 1, PostCount: 2}
	if !g.CanSeeUserActions(u, []int{4, 5}) || g.CanSeeUserActions(u, []int{4, 2}) || g.CanSeeUserActions(u, []int{6}) {
		t.Error("public types are visible, any private type (2, 6, 7, 9, 11) is not")
	}
	if g.RestrictUserFields(u) || !g.RestrictUserFields(guardian.UserFacts{ID: 4, TrustLevel: 0, PostCount: 3}) ||
		!g.RestrictUserFields(guardian.UserFacts{ID: 5, TrustLevel: 2, HideProfile: true}) {
		t.Error("restrict_user_fields?: TL0 or a profile anon cannot see")
	}
	if !anon(t, settings.MapValues{"hide_suspension_reasons": "f"}).CanSeeSuspensionReason() ||
		anon(t, settings.MapValues{"hide_suspension_reasons": "t"}).CanSeeSuspensionReason() {
		t.Error("hide_suspension_reasons hides the reason from anon")
	}
}

func TestAnonDeletedTopicVisibleIgnoringDeleted(t *testing.T) {
	g := anon(t, nil)
	deleted := guardian.TopicFacts{ID: 1, Category: &public, Visible: true, Deleted: true}
	if g.CanSeeTopic(deleted) || !g.CanSeeTopicIgnoringDeleted(deleted) {
		t.Error("a deleted public topic is hidden, but visible ignoring the deletion")
	}
	if g.CanSeeTopicIgnoringDeleted(guardian.TopicFacts{ID: 2, Category: &restricted, Deleted: true}) {
		t.Error("a deleted restricted topic stays hidden")
	}
}

func TestAnonAboutAndGroupMembers(t *testing.T) {
	g := anon(t, nil)
	if !g.CanSeeAboutStats() || !g.CanSeeSiteContactDetails() {
		t.Error("anon sees the about stats and contact details")
	}
	if anon(t, settings.MapValues{"login_required": "t"}).CanSeeSiteContactDetails() {
		t.Error("contact details are hidden while login is required")
	}
	if !g.CanSeeGroupMembers(0) || g.CanSeeGroupMembers(1) || g.CanSeeGroupMembers(2) || g.CanSeeGroupMembers(3) {
		t.Error("anon sees only public group members")
	}
}

type adminPrincipal struct{ guardian.Principal }

func (adminPrincipal) Admin() bool { return true }

// A post without its topic is denied even to an admin: nil facts deny.
func TestCanSeePostWithoutTopicDeniesAdmin(t *testing.T) {
	s := settings.New(settings.Defs, nil, nil)
	g := guardian.New(adminPrincipal{guardian.Anonymous(s)}, s)
	if g.CanSeePost(guardian.PostFacts{ID: 1, PostType: guardian.PostTypeRegular}) {
		t.Error("an admin sees a post without topic facts")
	}
}
