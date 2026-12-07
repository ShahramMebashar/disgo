// Derived from Discourse app/serializers/user_badge_serializer.rb, app/serializers/badge_serializer.rb, app/serializers/badge_type_serializer.rb, app/serializers/concerns/user_primary_group_mixin.rb, app/serializers/concerns/user_flair_mixin.rb, app/serializers/concerns/user_badge_post_and_topic_attributes_mixin.rb, app/models/badge.rb (display_name, description, slug) and app/models/user.rb (default_featured_user_badges) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package users

import (
	"strings"

	compatposts "app/compat/posts"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/slug"
	storeposts "app/store/posts"
	"app/store/topics"
	"app/store/users"
)

// defaultFeaturedBadgeCount is User::DEFAULT_FEATURED_BADGE_COUNT.
const defaultFeaturedBadgeCount = 3

// badgeSet is a user's featured badges with what their serializers read.
type badgeSet struct {
	list   []users.UserBadge
	badges map[int64]users.Badge
	users  map[int64]storeposts.User
	groups map[int64]topics.Group
}

// loadBadges reads User#default_featured_user_badges with their badges,
// badge types and users (the holder and who granted each).
func (h *handler) loadBadges(p *users.Profile) (*badgeSet, error) {
	maxRank := defaultFeaturedBadgeCount
	if n := int(h.s.Int("max_favorite_badges")); n > 0 {
		maxRank = n + 1
	}
	return h.loadBadgeSet(p.ID, maxRank, true)
}

// loadBadgeSet reads the user's grouped badges up to maxRank (enabled
// badges only when enabledOnly) with what their serializers read.
func (h *handler) loadBadgeSet(userID int64, maxRank int, enabledOnly bool) (*badgeSet, error) {
	ctx := h.r.Context()
	b := &badgeSet{}
	var err error
	if b.list, err = users.FeaturedBadges(ctx, userID, maxRank, enabledOnly); err != nil || len(b.list) == 0 {
		return b, err
	}
	var badgeIDs, userIDs []int64
	for _, ub := range b.list {
		badgeIDs = append(badgeIDs, ub.BadgeID)
		userIDs = append(userIDs, ub.UserID)
		if ub.GrantedByID != nil {
			userIDs = append(userIDs, *ub.GrantedByID)
		}
	}
	if b.badges, err = users.Badges(ctx, badgeIDs); err != nil {
		return nil, err
	}
	if b.users, err = storeposts.Users(ctx, userIDs); err != nil {
		return nil, err
	}
	var groupIDs []int64
	for _, u := range b.users {
		for _, id := range []*int64{u.PrimaryGroupID, u.FlairGroupID} {
			if id != nil {
				groupIDs = append(groupIDs, *id)
			}
		}
	}
	b.groups, err = topics.Groups(ctx, groupIDs)
	return b, err
}

func (b *badgeSet) ids() []int64 {
	ids := make([]int64, len(b.list))
	for i, ub := range b.list {
		ids[i] = ub.ID
	}
	return ids
}

// sideload is the user badges as UserBadgeSerializer writes them and what
// each sideloads into the root in turn: badges, badge_types and users (post
// and topic attributes need allowed_user_badge_topic_ids, which neither
// users#show nor users#summary pass).
func (h *handler) sideload(b *badgeSet) (userBadges []rbjson.Object, roots rbjson.Object) {
	userBadges = []rbjson.Object{}
	var badges, types, people []rbjson.Object
	seenBadge, seenType, seenUser := map[int64]bool{}, map[int64]bool{}, map[int64]bool{}
	addUser := func(id int64) {
		if u, ok := b.users[id]; ok && !seenUser[id] {
			seenUser[id] = true
			people = append(people, h.badgeUser(b, u))
		}
	}
	for _, ub := range b.list {
		o := rbjson.Object{{Key: "id", Val: ub.ID}, {Key: "granted_at", Val: rbjson.Time(ub.GrantedAt)},
			{Key: "created_at", Val: rbjson.Time(ub.CreatedAt)}, {Key: "count", Val: ub.Count}, {Key: "badge_id", Val: ub.BadgeID}}
		if badge, ok := b.badges[ub.BadgeID]; ok && !seenBadge[badge.ID] {
			seenBadge[badge.ID] = true
			badges = append(badges, h.badgeJSON(badge))
			if !seenType[badge.BadgeTypeID] {
				seenType[badge.BadgeTypeID] = true
				types = append(types, rbjson.Object{{Key: "id", Val: badge.BadgeTypeID}, {Key: "name", Val: badge.BadgeTypeName},
					{Key: "sort_order", Val: 10 - badge.BadgeTypeID}})
			}
		}
		o = append(o, rbjson.Member{Key: "user_id", Val: ub.UserID})
		addUser(ub.UserID)
		o = append(o, rbjson.Member{Key: "granted_by_id", Val: nullable(ub.GrantedByID)})
		if ub.GrantedByID != nil {
			addUser(*ub.GrantedByID)
		}
		userBadges = append(userBadges, o)
	}
	if len(badges) > 0 {
		roots = append(roots, rbjson.Member{Key: "badges", Val: badges})
	}
	if len(types) > 0 {
		roots = append(roots, rbjson.Member{Key: "badge_types", Val: types})
	}
	if len(people) > 0 {
		roots = append(roots, rbjson.Member{Key: "users", Val: people})
	}
	return userBadges, roots
}

// badgeJSON is BadgeSerializer with the translated name and description.
func (h *handler) badgeJSON(b users.Badge) rbjson.Object {
	locale := h.s.String("default_locale")
	key := "badges." + strings.ReplaceAll(strings.ToLower(b.Name), " ", "_")
	name := i18n.TOr(locale, key+".name", b.Name, nil)
	fallback := ""
	if b.Description != nil {
		fallback = *b.Description
	}
	description := i18n.TOr(locale, key+".description", fallback,
		map[string]any{"base_uri": "", "max_likes_per_day": h.s.Int("max_likes_per_day")})
	return rbjson.Object{{Key: "id", Val: b.ID}, {Key: "name", Val: name}, {Key: "description", Val: description},
		{Key: "grant_count", Val: b.GrantCount}, {Key: "allow_title", Val: b.AllowTitle},
		{Key: "multiple_grant", Val: b.MultipleGrant}, {Key: "icon", Val: nullable(b.Icon)},
		{Key: "image_url", Val: nullable(b.ImageURL)}, {Key: "listable", Val: nullable(b.Listable)},
		{Key: "enabled", Val: b.Enabled}, {Key: "badge_grouping_id", Val: nullable(b.BadgeGroupingID)},
		{Key: "system", Val: b.System}, {Key: "slug", Val: slug.For(name, "-")},
		{Key: "manually_grantable", Val: !b.System}, {Key: "show_in_post_header", Val: b.ShowInPostHeader},
		{Key: "badge_type_id", Val: b.BadgeTypeID}}
}

// badgeUser is UserBadgeSerializer::UserSerializer: BasicUserSerializer
// with UserPrimaryGroupMixin (flair, primary group, staff flags).
func (h *handler) badgeUser(b *badgeSet, u storeposts.User) rbjson.Object {
	o := h.basicUser(u.ID, u.Username, u.Name, u.UploadedAvatarID)
	if u.FlairGroupID != nil {
		if g, ok := b.groups[*u.FlairGroupID]; ok {
			o = append(o, rbjson.Member{Key: "flair_name", Val: g.Name})
			if f := compatposts.FlairURL(&g); present(&f) {
				o = append(o, rbjson.Member{Key: "flair_url", Val: f})
			}
			if present(g.FlairBgColor) {
				o = append(o, rbjson.Member{Key: "flair_bg_color", Val: *g.FlairBgColor})
			}
			if present(g.FlairColor) {
				o = append(o, rbjson.Member{Key: "flair_color", Val: *g.FlairColor})
			}
		}
		o = append(o, rbjson.Member{Key: "flair_group_id", Val: *u.FlairGroupID})
	}
	if u.PrimaryGroupID != nil {
		if g, ok := b.groups[*u.PrimaryGroupID]; ok {
			o = append(o, rbjson.Member{Key: "primary_group_name", Val: g.Name})
		}
	}
	if u.Admin {
		o = append(o, rbjson.Member{Key: "admin", Val: true})
	}
	if u.Moderator {
		o = append(o, rbjson.Member{Key: "moderator", Val: true})
	}
	return append(o, rbjson.Member{Key: "trust_level", Val: u.TrustLevel})
}
