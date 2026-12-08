// Package guardian is Discourse's Guardian: what a principal may see. M1
// ports the anonymous principal only (research §7).
//
// Derived from Discourse (GPLv2): lib/guardian.rb,
// lib/guardian/{category,topic,post,user,tag}_guardian.rb.
package guardian

import (
	"slices"

	"app/domain/category"
	"app/domain/settings"
)

// Group::AUTO_GROUPS ids the anonymous rules read.
const (
	GroupEveryone       = 0
	GroupAnonymousUsers = 4
)

// Post.types (app/models/post.rb:192-194).
const (
	PostTypeRegular         = 1
	PostTypeModeratorAction = 2
	PostTypeSmallAction     = 3
	PostTypeWhisper         = 4
)

// TrustLevel ids (TrustLevel.levels).
const (
	TrustLevelBasic  = 1
	TrustLevelMember = 2
)

// Principal is the user a Guardian answers for (Guardian#@user).
type Principal interface {
	Anonymous() bool
	Admin() bool
	Staff() bool
	Moderator() bool
	Whisperer() bool
	// HasTrustLevel is User#has_trust_level?.
	HasTrustLevel(level int) bool
	// SecureCategoryIDs is User#secure_category_ids.
	SecureCategoryIDs() []int64
	// InAnyGroups is User#in_any_groups?.
	InAnyGroups(groupIDs []int) bool
}

// TopicFacts is what topic visibility reads from a topics row. A nil
// Category (no or unknown category) denies, as can_see_category?(nil) does.
type TopicFacts struct {
	ID             int64
	UserID         int64
	Category       *category.Category
	Visible        bool
	Deleted        bool
	PrivateMessage bool
	SharedDraft    bool
}

// PostFacts is what post visibility reads from a posts row and its topic
// (including a deleted topic). A nil Topic denies (post_guardian.rb:577).
type PostFacts struct {
	ID       int64
	UserID   int64
	Topic    *TopicFacts
	PostType int
	Deleted  bool
	Hidden   bool
}

// UserFacts is what profile visibility reads from users, user_stats and user_options.
type UserFacts struct {
	ID          int64
	Staff       bool
	Staged      bool
	TrustLevel  int
	PostCount   int // user_stats.post_count; 0 without a user_stats row
	HideProfile bool
}

// Guardian answers visibility questions for one principal.
type Guardian struct {
	user Principal
	s    *settings.Settings
}

// New is Guardian.new(user).
func New(user Principal, s *settings.Settings) *Guardian { return &Guardian{user: user, s: s} }

// IsAdmin is Guardian#is_admin?.
func (g *Guardian) IsAdmin() bool { return g.user.Admin() }

// CurrentUserID is current_user&.id.to_i: 0 for an anonymous visitor.
func (g *Guardian) CurrentUserID() int64 { return 0 }

// IsStaff is Guardian#is_staff?.
func (g *Guardian) IsStaff() bool { return g.user.Staff() }

// Anonymous is Guardian#anonymous?.
func (g *Guardian) Anonymous() bool { return g.user.Anonymous() }

// LoginRequired is SiteSetting.login_required for an anonymous principal:
// redirect_to_login_if_required (application_controller.rb:908-951).
func (g *Guardian) LoginRequired() bool { return g.user.Anonymous() && g.s.Bool("login_required") }

// CanSearch is guardian.rb:218-220.
func (g *Guardian) CanSearch() bool { return !g.user.Anonymous() || g.s.Bool("allow_anonymous_search") }

// CanLazyLoadCategories is guardian.rb:703-705.
func (g *Guardian) CanLazyLoadCategories() bool {
	return g.user.InAnyGroups(g.s.GroupListMap("lazy_load_categories_groups"))
}

// SecureCategoryIDs is Guardian#secure_category_ids.
func (g *Guardian) SecureCategoryIDs() []int64 { return g.user.SecureCategoryIDs() }

func (g *Guardian) secureCategory(id int64) bool {
	return slices.Contains(g.user.SecureCategoryIDs(), id)
}

// CanSeeCategory is category_guardian.rb:37-43 (staged email-in categories are not modelled).
func (g *Guardian) CanSeeCategory(c category.Category) bool {
	if g.user.Admin() && !g.s.Bool("suppress_secured_categories_from_admin") {
		return true
	}
	return !c.ReadRestricted || g.secureCategory(c.ID)
}

// CanSeeSerializedCategory is category_guardian.rb:29-35.
func (g *Guardian) CanSeeSerializedCategory(id int64, readRestricted bool) bool {
	return !readRestricted || g.secureCategory(id)
}

// CanEditSerializedCategory is category_guardian.rb:16-22.
func (g *Guardian) CanEditSerializedCategory(id int64, readRestricted bool) bool {
	return g.user.Admin() || (g.s.Bool("moderators_manage_categories") && g.user.Moderator() &&
		g.CanSeeSerializedCategory(id, readRestricted))
}

// AllowedCategoryIDs is category_guardian.rb:61-67: unrestricted categories
// (in the given order), then the principal's secure category ids.
func (g *Guardian) AllowedCategoryIDs(all []category.Category) []int64 {
	var ids []int64
	for _, c := range all {
		if !c.ReadRestricted {
			ids = append(ids, c.ID)
		}
	}
	return append(ids, g.user.SecureCategoryIDs()...)
}

// CanSeeSharedDraft is topic_guardian.rb:30-32.
func (g *Guardian) CanSeeSharedDraft() bool {
	return g.user.InAnyGroups(g.s.GroupListMap("shared_drafts_allowed_groups"))
}

// CanSeeWhispers is topic_guardian.rb:38-40.
func (g *Guardian) CanSeeWhispers() bool { return g.user.Whisperer() }

// CanSeeUnlistedTopics is topic_guardian.rb:273-275.
func (g *Guardian) CanSeeUnlistedTopics() bool {
	return g.user.Staff() || g.user.HasTrustLevel(4)
}

// CanSeeTopic is topic_guardian.rb:254-271 with hide_deleted. Deleted topics
// stay hidden: category group moderation and delete-all rights are staff-only
// and not modelled for the anonymous principal.
func (g *Guardian) CanSeeTopic(t TopicFacts) bool {
	if g.user.Admin() && !g.s.Bool("suppress_secured_categories_from_admin") {
		return true
	}
	if t.Deleted {
		return false
	}
	if t.PrivateMessage {
		return false // M1: no authenticated principal, so no allowed users
	}
	if t.SharedDraft && !g.CanSeeSharedDraft() {
		return false
	}
	if t.Category == nil {
		return false
	}
	return g.CanSeeCategory(*t.Category)
}

// CanSeeTopicIgnoringDeleted is can_see_topic?(topic, false): whether the
// topic would be visible were it not deleted.
func (g *Guardian) CanSeeTopicIgnoringDeleted(t TopicFacts) bool {
	t.Deleted = false
	return g.CanSeeTopic(t)
}

// CanDiscoverTopic is topic_guardian.rb:280-283: unlisted topics are
// readable by link but never offered in lists.
func (g *Guardian) CanDiscoverTopic(t TopicFacts) bool {
	if !g.CanSeeTopic(t) {
		return false
	}
	return t.Visible || g.CanSeeUnlistedTopics() // is_my_own? needs an authenticated principal
}

// VisiblePostTypes is Topic.visible_post_types (topic.rb:585-591).
func (g *Guardian) VisiblePostTypes() []int { return g.visiblePostTypes() }

func (g *Guardian) visiblePostTypes() []int {
	types := []int{PostTypeRegular, PostTypeModeratorAction, PostTypeSmallAction}
	if g.user.Whisperer() {
		types = append(types, PostTypeWhisper)
	}
	return types
}

// CanSeePost is post_guardian.rb:331-342.
func (g *Guardian) CanSeePost(p PostFacts) bool {
	if p.Topic == nil { // nil facts deny, admins included
		return false
	}
	if g.user.Admin() {
		return true
	}
	if !g.CanSeeTopic(*p.Topic) || !slices.Contains(g.visiblePostTypes(), p.PostType) {
		return false
	}
	if g.user.Moderator() {
		return true
	}
	return (!p.Deleted || g.canSeeDeletedPost()) && (!p.Hidden || g.canSeeHiddenPost())
}

// CanSeeStreamPost is whether TopicView lists the post: CanSeePost without
// the hidden clause. TopicView keeps hidden posts in the stream and the
// serializer replaces their cooked (BasicPostSerializer#cooked_hidden).
func (g *Guardian) CanSeeStreamPost(p PostFacts) bool {
	p.Hidden = false
	return g.CanSeePost(p)
}

// CanSeeHiddenPost is post_guardian.rb:431-437 (is_my_own? needs an
// authenticated principal).
func (g *Guardian) CanSeeHiddenPost() bool { return g.canSeeHiddenPost() }

// CanSeeDeletedPosts is post_guardian.rb can_see_deleted_posts?.
func (g *Guardian) CanSeeDeletedPosts() bool { return g.canSeeDeletedPost() }

// canSeeDeletedPost is post_guardian.rb:400-405 for the anonymous principal.
func (g *Guardian) canSeeDeletedPost() bool { return !g.user.Anonymous() && g.user.Staff() }

// canSeeHiddenPost is post_guardian.rb:431-437 via can_see_all_hidden_posts? (:422-429).
func (g *Guardian) canSeeHiddenPost() bool {
	granular := g.s.Bool("granular_anonymous_and_logged_in_groups_permissions")
	if g.user.Anonymous() && !granular {
		return false
	}
	return g.user.InAnyGroups(g.s.GroupListMap("hidden_post_visible_groups"))
}

// CanSeeAboutStats is guardian.rb:665-667.
func (g *Guardian) CanSeeAboutStats() bool { return true }

// CanSeeSiteContactDetails is guardian.rb:669-671.
func (g *Guardian) CanSeeSiteContactDetails() bool {
	return !g.s.Bool("login_required") || !g.user.Anonymous()
}

// Group visibility levels (Group.visibility_levels).
const (
	groupVisibilityPublic        = 0
	groupVisibilityLoggedOnUsers = 1
	groupVisibilityMembers       = 2
	groupVisibilityStaff         = 3
)

// CanSeeGroupMembers is guardian.rb:315-330 for a principal in no group
// (group membership needs an authenticated principal).
func (g *Guardian) CanSeeGroupMembers(membersVisibilityLevel int) bool {
	switch {
	case g.user.Admin() || membersVisibilityLevel == groupVisibilityPublic:
		return true
	case g.user.Staff() && (membersVisibilityLevel == groupVisibilityStaff || membersVisibilityLevel == groupVisibilityMembers):
		return true
	}
	return !g.user.Anonymous() && membersVisibilityLevel == groupVisibilityLoggedOnUsers
}

// PublicCanSeeProfiles is user_guardian.rb:211-213.
func (g *Guardian) PublicCanSeeProfiles() bool {
	return !g.s.Bool("hide_user_profiles_from_public") || !g.user.Anonymous()
}

// CanSeeProfile is user_guardian.rb:242-266 (is_me? needs an authenticated principal).
func (g *Guardian) CanSeeProfile(u UserFacts) bool {
	if !g.PublicCanSeeProfiles() {
		return false
	}
	if g.user.Staff() {
		return true
	}
	hidden := g.s.Bool("allow_users_to_hide_profile") && u.HideProfile
	if u.Staff && !hidden {
		return true
	}
	if g.s.Bool("hide_new_user_profiles") && !g.s.Bool("invite_only") && !g.s.Bool("must_approve_users") {
		if visible, decided := g.newUserProfileVisible(u, hidden); decided {
			return visible
		}
	}
	return !hidden
}

// newUserProfileVisible is the hide_new_user_profiles branch of can_see_profile?.
func (g *Guardian) newUserProfileVisible(u UserFacts, hidden bool) (visible, decided bool) {
	if u.PostCount == 0 && !hasTrustLevel(u, TrustLevelMember) &&
		(g.user.Anonymous() || !g.user.HasTrustLevel(TrustLevelMember)) {
		return false, true
	}
	if g.user.Anonymous() || !g.user.HasTrustLevel(TrustLevelBasic) {
		return hasTrustLevel(u, TrustLevelBasic) && !hidden, true
	}
	return false, false
}

// hasTrustLevel is User#has_trust_level? (user.rb:1432-1436): staff and
// staged users count as every level.
func hasTrustLevel(u UserFacts, level int) bool { return u.Staff || u.Staged || u.TrustLevel >= level }

// privateActionTypes is UserAction.private_types: was_liked, response,
// mention, quote and edit.
var privateActionTypes = []int{2, 6, 7, 9, 11}

// PrivateActionTypes is UserAction.private_types.
func PrivateActionTypes() []int { return slices.Clone(privateActionTypes) }

// CanSeeUserActions is user_guardian.rb:312-316 (is_me? needs an
// authenticated principal): no private action type among actionTypes.
func (g *Guardian) CanSeeUserActions(_ UserFacts, actionTypes []int) bool {
	if !g.user.Anonymous() && g.user.Admin() {
		return true
	}
	if g.s.Bool("hide_user_activity_tab") {
		return false
	}
	for _, t := range actionTypes {
		if slices.Contains(privateActionTypes, t) {
			return false
		}
	}
	return true
}

// RestrictUserFields is restrict_user_fields? (user_guardian.rb:170-172).
func (g *Guardian) RestrictUserFields(u UserFacts) bool {
	return (u.TrustLevel == 0 && g.user.Anonymous()) || !g.CanSeeProfile(u)
}

// CanSeeSuspensionReason is can_see_suspension_reason? (is_me? needs an
// authenticated principal).
func (g *Guardian) CanSeeSuspensionReason() bool {
	return !g.s.Bool("hide_suspension_reasons") || g.user.Staff()
}

// CanSeeSilencingReason is can_see_silencing_reason?.
func (g *Guardian) CanSeeSilencingReason() bool {
	return !g.s.Bool("hide_silencing_reasons") || g.user.Staff()
}

// CanCreateTag is tag_guardian.rb:11-13.
func (g *Guardian) CanCreateTag() bool {
	return g.s.Bool("tagging_enabled") && g.user.InAnyGroups(g.s.GroupListMap("create_tag_allowed_groups"))
}

// CanTagTopics is tag_guardian.rb:23-25.
func (g *Guardian) CanTagTopics() bool {
	return g.s.Bool("tagging_enabled") && g.user.InAnyGroups(g.s.GroupListMap("tag_topic_allowed_groups"))
}

// CanTagPMs is tag_guardian.rb:27-33 (system user not modelled).
func (g *Guardian) CanTagPMs() bool {
	if !g.s.Bool("tagging_enabled") || g.user.Anonymous() {
		return false
	}
	return g.user.InAnyGroups(g.s.GroupListMap("pm_tags_allowed_for_groups"))
}
