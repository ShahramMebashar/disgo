// Derived from Discourse app/models/about.rb (moderators, admins, category_moderators, apply_hidden_profile, apply_excluded_groups) and app/models/group.rb (visible_groups, members_visible_groups) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package users

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
)

// Automatic group ids (Group::AUTO_GROUPS).
const (
	GroupAdmins     = 1
	GroupModerators = 2
)

// AboutUser is a users row as UserAboutSerializer reads it.
type AboutUser struct {
	ID               int64
	Username         string
	Name             *string
	UploadedAvatarID *int64     `db:"uploaded_avatar_id"`
	Title            *string    `db:"title"`
	LastSeenAt       *time.Time `db:"last_seen_at"`
}

const aboutUserColumns = `users.id, users.username, users.name, users.uploaded_avatar_id, users.title, users.last_seen_at`

// StaffFilter is what About applies to its staff lists for a visitor.
type StaffFilter struct {
	// HideProfiles is apply_hidden_profile: the visitor is not staff and
	// allow_users_to_hide_profile is on.
	HideProfiles bool
	// HiddenGroups is about_page_hidden_groups_map; Staff drops the list's
	// own automatic group from it.
	HiddenGroups []int
}

// Staff is About#moderators (admins false) or About#admins: human users with
// the flag, most recently seen first, without hidden profiles or members of
// the hidden groups.
func Staff(ctx context.Context, admins bool, f StaffFilter) ([]AboutUser, error) {
	flag, ignore := "moderator", GroupAdmins
	if admins {
		flag, ignore = "admin", GroupModerators
	}
	var joins, where []string
	var args []any
	groups := slices.DeleteFunc(slices.Clone(f.HiddenGroups), func(id int) bool { return id == ignore })
	if len(groups) > 0 {
		joins = append(joins, `LEFT JOIN group_users ON group_users.group_id IN (?) AND group_users.user_id = users.id`)
		args = append(args, db.In(groups))
		where = append(where, `group_users.id IS NULL`)
	}
	if f.HideProfiles {
		joins = append([]string{`LEFT OUTER JOIN user_options ON user_options.user_id = users.id`}, joins...)
		where = append(where, `(user_options.hide_profile IS NOT TRUE)`)
	}
	q := fmt.Sprintf(`SELECT %s FROM users %s WHERE users.%s = TRUE AND (users.id > 0)`, aboutUserColumns, strings.Join(joins, " "), flag)
	for _, w := range where {
		q += " AND " + w
	}
	return db.Select[AboutUser](ctx, q+` ORDER BY users.last_seen_at DESC`, args...)
}

// CategoryMods is one row of About#category_moderators.
type CategoryMods struct {
	CategoryID int64
	UserIDs    []int64
}

// ModerationGroupIDs is the category moderation groups an anonymous
// visitor may see with their members (visible_groups(nil) and
// members_visible_groups(nil)), and the categories each moderates.
func ModerationGroupIDs(ctx context.Context) (groupIDs, categoryIDs []int64, err error) {
	if groupIDs, err = db.Select[int64](ctx, `SELECT groups.id FROM groups
		WHERE groups.id IN (SELECT category_moderation_groups.group_id FROM category_moderation_groups)
		AND (groups.id > 0) AND (groups.id NOT IN (4, 5)) AND (groups.visibility_level = 0)
		AND (groups.members_visibility_level = 0)`); err != nil || len(groupIDs) == 0 {
		return nil, nil, err
	}
	categoryIDs, err = db.Select[int64](ctx, `SELECT DISTINCT category_moderation_groups.category_id FROM category_moderation_groups
		WHERE category_moderation_groups.group_id IN (?)`, db.In(groupIDs))
	return groupIDs, categoryIDs, err
}

// CategoryModerators is About#category_moderators' query: each category's
// moderation group members, most recently seen first and at most limit,
// categories by position.
func CategoryModerators(ctx context.Context, categoryIDs, groupIDs []int64, limit int, hideProfiles bool) ([]CategoryMods, error) {
	join, filter := "", ""
	if hideProfiles {
		join, filter = "LEFT JOIN user_options uo ON uo.user_id = u.id", "AND uo.hide_profile IS NOT TRUE"
	}
	rows, err := db.Select[struct {
		CategoryID int64  `db:"category_id"`
		UserIDs    string `db:"user_ids"`
	}](ctx, fmt.Sprintf(`WITH moderator_users AS (
		SELECT
			cmg.category_id AS category_id,
			u.id AS user_id,
			u.last_seen_at,
			ROW_NUMBER() OVER (PARTITION BY cmg.category_id, u.id ORDER BY u.last_seen_at DESC) as rn
		FROM category_moderation_groups cmg
		INNER JOIN group_users gu
			ON cmg.group_id = gu.group_id
		INNER JOIN users u
			ON gu.user_id = u.id
		%s
		WHERE cmg.category_id IN (?)
			AND cmg.group_id IN (?)
		%s
	)
	SELECT id AS category_id, array_to_json(user_ids)::text AS user_ids
	FROM categories
	INNER JOIN (
		SELECT
			category_id,
			(ARRAY_AGG(user_id ORDER BY last_seen_at DESC))[:%d] AS user_ids
		FROM moderator_users
		WHERE rn = 1
		GROUP BY category_id
	) X
	ON X.category_id = id
	ORDER BY position`, join, filter, limit), db.In(categoryIDs), db.In(groupIDs))
	if err != nil {
		return nil, err
	}
	out := make([]CategoryMods, len(rows))
	for i, r := range rows {
		out[i].CategoryID = r.CategoryID
		if err := json.Unmarshal([]byte(r.UserIDs), &out[i].UserIDs); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// AboutUsers is User.where(id:) for the category moderators.
func AboutUsers(ctx context.Context, ids []int64) (map[int64]AboutUser, error) {
	out := map[int64]AboutUser{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := db.Select[AboutUser](ctx, `SELECT `+aboutUserColumns+` FROM users WHERE users.id IN (?)`, db.In(ids))
	for _, u := range rows {
		out[u.ID] = u
	}
	return out, err
}
