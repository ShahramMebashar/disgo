package users

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/domain/guardian"
)

// UserBadge is a row of user_badges.grouped_with_count: one per badge with
// the grant count.
type UserBadge struct {
	ID          int64
	GrantedAt   time.Time `db:"granted_at"`
	CreatedAt   time.Time `db:"created_at"`
	Count       int
	BadgeID     int64  `db:"badge_id"`
	UserID      int64  `db:"user_id"`
	GrantedByID *int64 `db:"granted_by_id"`
	PostID      *int64 `db:"post_id"`
}

// FeaturedBadges is User#featured_user_badges: grouped_with_count with
// featured_rank <= maxRank, for_enabled_badges when enabledOnly (the
// default_featured_user_badges association).
func FeaturedBadges(ctx context.Context, userID int64, maxRank int, enabledOnly bool) ([]UserBadge, error) {
	enabled := ""
	if enabledOnly {
		enabled = " AND (user_badges.badge_id IN (SELECT id FROM badges WHERE enabled))"
	}
	return db.Select[UserBadge](ctx, `SELECT MAX(user_badges.id) AS id, MAX(user_badges.granted_at) AS granted_at,
			MAX(user_badges.created_at) AS created_at, COUNT(*) AS "count", MAX(user_badges.badge_id) AS badge_id,
			MAX(user_badges.user_id) AS user_id, MAX(user_badges.granted_by_id) AS granted_by_id,
			MAX(user_badges.post_id) AS post_id
		FROM user_badges
		WHERE user_badges.user_id = ?`+enabled+` AND (featured_rank <= ?)
		GROUP BY user_badges.badge_id, user_badges.user_id
		ORDER BY MAX(featured_rank) ASC`, userID, maxRank)
}

// Badge is a badges row as BadgeSerializer reads it.
type Badge struct {
	ID               int64
	Name             string
	Description      *string
	GrantCount       int  `db:"grant_count"`
	AllowTitle       bool `db:"allow_title"`
	MultipleGrant    bool `db:"multiple_grant"`
	Icon             *string
	ImageURL         *string `db:"image_url"`
	Listable         *bool
	Enabled          bool
	BadgeGroupingID  *int64 `db:"badge_grouping_id"`
	System           bool
	ShowInPostHeader bool   `db:"show_in_post_header"`
	BadgeTypeID      int64  `db:"badge_type_id"`
	BadgeTypeName    string `db:"badge_type_name"`
}

// Badges are the badges with their type's name, by id.
func Badges(ctx context.Context, ids []int64) (map[int64]Badge, error) {
	out := map[int64]Badge{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := db.Select[Badge](ctx, `select b.id, b.name, b.description, b.grant_count, b.allow_title, b.multiple_grant,
			b.icon, u.url as image_url, b.listable, b.enabled, b.badge_grouping_id, b.system, b.show_in_post_header,
			b.badge_type_id, t.name as badge_type_name
		from badges b join badge_types t on t.id = b.badge_type_id left join uploads u on u.id = b.image_upload_id
		where b.id in (?)`, db.In(ids))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, err
}

// UserField is a user_fields row an anonymous visitor may see
// (show_on_profile or show_on_user_card) with the user's value.
type UserField struct {
	ID        int64
	FieldType int      `db:"field_type_enum"`
	Values    []string `db:"-"`
}

// PublicUserFields is User#user_fields(allowed_user_field_ids) for an
// anonymous visitor: the public fields in table order, each with the
// user's user_field_<id> values.
func PublicUserFields(ctx context.Context, userID int64) ([]UserField, error) {
	fields, err := db.Select[UserField](ctx, `select id, field_type_enum from user_fields where id in
		(select id from user_fields where show_on_profile or show_on_user_card)`)
	if err != nil || len(fields) == 0 {
		return nil, err
	}
	type value struct {
		Name  string
		Value *string
	}
	values, err := db.Select[value](ctx, `select name, value from user_custom_fields where user_id = ? and name like 'user\_field\_%'
		order by id`, userID)
	if err != nil {
		return nil, err
	}
	byName := map[string][]string{}
	for _, v := range values {
		s := ""
		if v.Value != nil {
			s = *v.Value
		}
		byName[v.Name] = append(byName[v.Name], s)
	}
	for i := range fields {
		fields[i].Values = byName["user_field_"+itoa(int(fields[i].ID))]
	}
	return fields, nil
}

// TopicByID is a topic as BasicTopicSerializer reads it with its
// visibility facts; nil when there is none.
func TopicByID(ctx context.Context, id int64) (*SummaryTopic, error) {
	rows, err := db.Select[SummaryTopic](ctx, `select `+summaryTopicColumns+`, `+factsSQL("t", "")+` as facts
		from topics t where t.id = ?`, id)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// Discoverable is the guardian's can_discover_topic? for the topic.
func (t *SummaryTopic) Discoverable(g *guardian.Guardian) bool {
	f, err := decodeFacts(t.Facts)
	return err == nil && f.discoverable(g)
}
