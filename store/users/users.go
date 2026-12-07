// Package users reads users with what profile pages need: the guardian
// facts, the avatar, the profile and the activity an anonymous visitor may
// see.
//
// Derived from Discourse (GPLv2): app/controllers/application_controller.rb
// (fetch_user_from_params), app/models/user.rb, app/models/user_profile.rb,
// app/models/group.rb (visible_groups, members_visible_groups) and
// app/models/invite.rb.
package users

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/domain/user"
)

// recentTimeReadWindow is User::RECENT_TIME_READ_THRESHOLD.
const recentTimeReadWindow = 60 * 24 * time.Hour

// Profile is a users row with its user_stats, user_options and
// user_profiles columns.
type Profile struct {
	ID               int64
	Username         string
	Name             *string
	UploadedAvatarID *int64 `db:"uploaded_avatar_id"`
	Active           bool
	Admin            bool
	Moderator        bool
	Staged           bool
	TrustLevel       int        `db:"trust_level"`
	Title            *string    `db:"title"`
	CreatedAt        time.Time  `db:"created_at"`
	LastPostedAt     *time.Time `db:"last_posted_at"`
	LastSeenAt       *time.Time `db:"last_seen_at"`
	SuspendedTill    *time.Time `db:"suspended_till"`
	SilencedTill     *time.Time `db:"silenced_till"`
	PrimaryGroupID   *int64     `db:"primary_group_id"`
	FlairGroupID     *int64     `db:"flair_group_id"`
	// user_stats; nil without a row (user_stat&.time_read).
	HasStats           bool `db:"has_stats"`
	PostCount          int  `db:"post_count"`
	TopicCount         int  `db:"topic_count"`
	TimeRead           int  `db:"time_read"`
	DistinctBadgeCount int  `db:"distinct_badge_count"`
	LikesGiven         int  `db:"likes_given"`
	LikesReceived      int  `db:"likes_received"`
	DaysVisited        int  `db:"days_visited"`
	TopicsEntered      int  `db:"topics_entered"`
	PostsReadCount     int  `db:"posts_read_count"`
	// user_options
	HideProfile bool    `db:"hide_profile"`
	Timezone    *string `db:"timezone"`
	// user_profiles
	ProfileID               *int64  `db:"profile_id"`
	BioRaw                  *string `db:"bio_raw"`
	BioCooked               *string `db:"bio_cooked"`
	Location                *string `db:"location"`
	Website                 *string `db:"website"`
	Views                   int     `db:"views"`
	FeaturedTopicID         *int64  `db:"featured_topic_id"`
	CardBackgroundURL       *string `db:"card_background_url"`
	ProfileBackgroundURL    *string `db:"profile_background_url"`
	RecentTimeRead          int     `db:"recent_time_read"`
	AnonymousUserMasterUser bool    `db:"anonymous_user_master"`
}

// Facts are the profile visibility facts (guardian.UserFacts).
func (p *Profile) Facts() guardian.UserFacts {
	return guardian.UserFacts{ID: p.ID, Staff: p.Admin || p.Moderator, Staged: p.Staged,
		TrustLevel: p.TrustLevel, PostCount: p.PostCount, HideProfile: p.HideProfile}
}

// Avatar is what the avatar template reads.
func (p *Profile) Avatar() user.Avatar {
	return user.Avatar{ID: p.ID, Username: p.Username, UploadedAvatarID: p.UploadedAvatarID}
}

// Suspended is User#suspended?.
func (p *Profile) Suspended(now time.Time) bool {
	return p.SuspendedTill != nil && p.SuspendedTill.After(now)
}

// Silenced is User#silenced?.
func (p *Profile) Silenced(now time.Time) bool {
	return p.SilencedTill != nil && p.SilencedTill.After(now)
}

// ByUsername is fetch_user_from_params for an anonymous visitor:
// User.find_by(username_lower:, active: true unless includeInactive);
// nil when there is no such user.
func ByUsername(ctx context.Context, username string, includeInactive bool) (*Profile, error) {
	rows, err := db.Select[Profile](ctx, `select u.id, u.username, u.name, u.uploaded_avatar_id, u.active, u.admin,
			u.moderator, u.staged, u.trust_level, u.title, u.created_at, u.last_posted_at, u.last_seen_at,
			u.suspended_till, u.silenced_till, u.primary_group_id, u.flair_group_id,
			s.user_id is not null as has_stats, coalesce(s.post_count, 0) as post_count,
			coalesce(s.topic_count, 0) as topic_count, coalesce(s.time_read, 0) as time_read,
			coalesce(s.distinct_badge_count, 0) as distinct_badge_count, coalesce(s.likes_given, 0) as likes_given,
			coalesce(s.likes_received, 0) as likes_received, coalesce(s.days_visited, 0) as days_visited,
			coalesce(s.topics_entered, 0) as topics_entered, coalesce(s.posts_read_count, 0) as posts_read_count,
			coalesce(o.hide_profile, false) as hide_profile, o.timezone,
			p.user_id as profile_id, p.bio_raw, p.bio_cooked, p.location, p.website, coalesce(p.views, 0) as views,
			p.featured_topic_id, cb.url as card_background_url, pb.url as profile_background_url,
			coalesce((select sum(v.time_read) from user_visits v where v.user_id = u.id and v.visited_at >= ?), 0) as recent_time_read,
			exists (select 1 from anonymous_users a where a.user_id = u.id) as anonymous_user_master
		from users u
		left join user_stats s on s.user_id = u.id
		left join user_options o on o.user_id = u.id
		left join user_profiles p on p.user_id = u.id
		left join uploads cb on cb.id = p.card_background_upload_id
		left join uploads pb on pb.id = p.profile_background_upload_id
		where u.username_lower = ? and (? or u.active)`,
		time.Now().Add(-recentTimeReadWindow).UTC(), strings.TrimSuffix(strings.ToLower(username), ".json"), includeInactive)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// SuspendReason is the details of the user's latest suspend_user log entry
// (User#suspend_record); nil without one.
func SuspendReason(ctx context.Context, userID int64) (*string, error) {
	return penaltyDetails(ctx, userID, 10) // UserHistory.actions[:suspend_user]
}

// SilenceReason is the details of the latest silence_user log entry.
func SilenceReason(ctx context.Context, userID int64) (*string, error) {
	return penaltyDetails(ctx, userID, 30) // UserHistory.actions[:silence_user]
}

func penaltyDetails(ctx context.Context, userID int64, action int) (*string, error) {
	rows, err := db.Select[*string](ctx, `select details from user_histories where target_user_id = ? and action = ?
		order by id desc limit 1`, userID, action)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// InvitedBy is User#invited_by: the inviter of the first invite the user
// redeemed (deleted invites included); nil without one.
func InvitedBy(ctx context.Context, userID int64) (*BasicUser, error) {
	rows, err := db.Select[BasicUser](ctx, `select u.id, u.username, u.name, u.uploaded_avatar_id from invites i
		join invited_users iu on iu.invite_id = i.id
		join users u on u.id = i.invited_by_id
		where iu.user_id = ? order by i.id limit 1`, userID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// BasicUser is what BasicUserSerializer reads.
type BasicUser struct {
	ID               int64
	Username         string
	Name             *string
	UploadedAvatarID *int64 `db:"uploaded_avatar_id"`
}

// Group is a groups row as BasicGroupSerializer reads it.
type Group struct {
	ID                        int64
	Automatic                 bool
	Name                      string
	UserCount                 int  `db:"user_count"`
	MentionableLevel          *int `db:"mentionable_level"`
	MessageableLevel          *int `db:"messageable_level"`
	VisibilityLevel           int  `db:"visibility_level"`
	PrimaryGroup              bool `db:"primary_group"`
	Title                     *string
	GrantTrustLevel           *int    `db:"grant_trust_level"`
	FlairIcon                 *string `db:"flair_icon"`
	FlairUploadURL            *string `db:"flair_upload_url"`
	FlairBgColor              *string `db:"flair_bg_color"`
	FlairColor                *string `db:"flair_color"`
	BioCooked                 *string `db:"bio_cooked"`
	PublicAdmission           bool    `db:"public_admission"`
	PublicExit                bool    `db:"public_exit"`
	AllowMembershipRequests   bool    `db:"allow_membership_requests"`
	FullName                  *string `db:"full_name"`
	DefaultNotificationLevel  int     `db:"default_notification_level"`
	MembershipRequestTemplate *string `db:"membership_request_template"`
	MembersVisibilityLevel    int     `db:"members_visibility_level"`
	PublishReadState          bool    `db:"publish_read_state"`
}

// PublicGroups is UserSerializer#groups for an anonymous visitor:
// user.groups.order(:id).visible_groups(nil).members_visible_groups(nil),
// the real groups whose visibility and membership are public.
func PublicGroups(ctx context.Context, userID int64) ([]Group, error) {
	return db.Select[Group](ctx, `select `+groupColumns+`
		from groups g
		join group_users gu on gu.group_id = g.id and gu.user_id = ?
		left join uploads fu on fu.id = g.flair_upload_id
		where g.id > 0 and g.id not in (4, 5) and g.visibility_level = 0 and g.members_visibility_level = 0
		order by g.id, g.name asc`, userID)
}

// groupColumns are Group's columns for groups g (flair upload fu).
const groupColumns = `g.id, g.automatic, g.name, g.user_count, g.mentionable_level, g.messageable_level,
	g.visibility_level, g.primary_group, g.title, g.grant_trust_level, g.flair_icon, fu.url as flair_upload_url,
	g.flair_bg_color, g.flair_color, g.bio_cooked, g.public_admission, g.public_exit, g.allow_membership_requests,
	g.full_name, g.default_notification_level, g.membership_request_template, g.members_visibility_level,
	g.publish_read_state`

// AccessGroup is Category#access_category_via_group (and
// Topic#access_topic_via_group for the topic's category): a group with
// access to the category that admits members or takes requests, nil when
// none does.
func AccessGroup(ctx context.Context, categoryID int64) (*Group, error) {
	rows, err := db.Select[Group](ctx, `select `+groupColumns+`
		from groups g
		inner join category_groups on category_groups.group_id = g.id
		left join uploads fu on fu.id = g.flair_upload_id
		where (category_groups.category_id = ?) and (g.public_admission or g.allow_membership_requests)
		order by g.allow_membership_requests
		limit 1`, categoryID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// TopicPostCount is Post.secured(guardian).where(topic_id:, user_id:).count:
// the user's undeleted posts of the visible types in the topic.
func TopicPostCount(ctx context.Context, topicID, userID int64, postTypes []int) (int, error) {
	n, err := db.Select[int](ctx, `select count(*) from posts where deleted_at is null and topic_id = ? and user_id = ?
		and post_type in (?)`, topicID, userID, db.In(postTypes))
	if err != nil || len(n) == 0 {
		return 0, err
	}
	return n[0], nil
}
