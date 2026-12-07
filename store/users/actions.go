package users

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/domain/guardian"
)

// Action is a row of UserAction.stream.
type Action struct {
	ID                     int64
	Title                  *string
	ActionType             int       `db:"action_type"`
	CreatedAt              time.Time `db:"created_at"`
	TopicID                int64     `db:"topic_id"`
	TopicClosed            bool      `db:"topic_closed"`
	TopicArchived          bool      `db:"topic_archived"`
	TargetUserID           int64     `db:"target_user_id"`
	TargetName             *string   `db:"target_name"`
	TargetUsername         string    `db:"target_username"`
	PostNumber             int       `db:"post_number"`
	PostID                 *int64    `db:"post_id"`
	ReplyToPostNumber      *int      `db:"reply_to_post_number"`
	Username               string
	Name                   *string
	UserID                 int64   `db:"user_id"`
	UploadedAvatarID       *int64  `db:"uploaded_avatar_id"`
	ActingUserID           int64   `db:"acting_user_id"`
	ActingName             *string `db:"acting_name"`
	ActingUsername         *string `db:"acting_username"`
	ActingUploadedAvatarID *int64  `db:"acting_uploaded_avatar_id"`
	Cooked                 *string
	Deleted                bool
	Hidden                 *bool
	PostType               *int    `db:"post_type"`
	ActionCode             *string `db:"action_code"`
	ActionCodeWho          *string `db:"action_code_who"`
	ActionCodePath         *string `db:"action_code_path"`
	EditReason             *string `db:"edit_reason"`
	CategoryID             *int64  `db:"category_id"`
	Facts                  string  `db:"facts"`
}

// StreamOptions are UserAction.stream's options for one user.
type StreamOptions struct {
	UserID         int64
	ActionTypes    []int
	ActingUsername string
	Offset, Limit  int
	EnableMentions bool
}

// streamFacts are rowFacts of the action's post, else the topic's first
// post (the COALESCE the stream's filters apply).
const streamFacts = `json_build_object('t', t.id, 'tu', t.user_id, 'c', t.category_id, 'r', c.read_restricted,
	'v', t.visible, 'td', t.deleted_at is not null, 'pm', t.archetype = 'private_message',
	'sd', exists (select 1 from shared_drafts sd where sd.topic_id = t.id),
	'p', coalesce(p.id, p2.id), 'pt', coalesce(p.post_type, p2.post_type),
	'pd', coalesce(p.deleted_at, p2.deleted_at) is not null, 'h', coalesce(p.hidden, p2.hidden, false))`

// Stream is UserAction.stream for the guardian: the user's visible
// actions, newest first. Every row the SQL filters keep is checked again
// with the guardian.
func Stream(ctx context.Context, g *guardian.Guardian, o StreamOptions) ([]Action, error) {
	var where []string
	var args []any
	add := func(cond string, a ...any) {
		where = append(where, "("+cond+")")
		args = append(args, a...)
	}
	// apply_common_filters
	add("t.deleted_at is null")
	if !g.CanSeeDeletedPosts() {
		add("p.deleted_at is null and p2.deleted_at is null")
		add(`NOT COALESCE(p.hidden, p2.hidden, false) OR
CASE WHEN p.id IS NULL THEN p2.user_id ELSE p.user_id END = ?`, -2) // no current user
	}
	add("COALESCE(p.post_type, p2.post_type) IN (" + inInts(g.VisiblePostTypes()) + ")")
	if !g.IsStaff() {
		add("t.visible")
	}
	add("t.archetype <> ?", "private_message") // filter_private_messages: no current user
	if !g.IsAdmin() {
		if ids := g.SecureCategoryIDs(); len(ids) > 0 {
			add("( t.category_id IS NULL OR NOT c.read_restricted OR (c.read_restricted and c.id in (?)) )", db.In(ids))
		} else {
			add("(t.category_id IS NULL OR NOT c.read_restricted)")
		}
	}
	add("a.user_id = ?", o.UserID)
	if len(o.ActionTypes) > 0 {
		add("a.action_type in (" + inInts(o.ActionTypes) + ")")
	}
	if o.ActingUsername != "" {
		add("u.username_lower = ?", strings.ToLower(o.ActingUsername))
	}
	if !o.EnableMentions {
		add("a.action_type <> ?", 7) // UserAction::MENTION
	}
	args = append(args, o.Offset, o.Limit)
	rows, err := db.Select[Action](ctx, `SELECT
  a.id,
  t.title, a.action_type, a.created_at, t.id topic_id,
  t.closed AS topic_closed, t.archived AS topic_archived,
  a.user_id AS target_user_id, au.name AS target_name, au.username AS target_username,
  coalesce(p.post_number, 1) post_number, p.id as post_id,
  p.reply_to_post_number,
  pu.username, pu.name, pu.id user_id,
  pu.uploaded_avatar_id,
  u.id AS acting_user_id, u.name AS acting_name, u.username AS acting_username,
  u.uploaded_avatar_id AS acting_uploaded_avatar_id,
  coalesce(p.cooked, p2.cooked) cooked,
  CASE WHEN coalesce(p.deleted_at, p2.deleted_at, t.deleted_at) IS NULL THEN false ELSE true END deleted,
  p.hidden,
  p.post_type,
  p.action_code,
  pc.value AS action_code_who,
  pc2.value AS action_code_path,
  p.edit_reason,
  t.category_id,
  `+streamFacts+`::text AS facts
FROM user_actions as a
JOIN topics t on t.id = a.target_topic_id
LEFT JOIN posts p on p.id = a.target_post_id
JOIN posts p2 on p2.topic_id = a.target_topic_id and p2.post_number = 1
JOIN users u on u.id = a.acting_user_id
JOIN users pu on pu.id = COALESCE(p.user_id, t.user_id)
JOIN users au on au.id = a.user_id
LEFT JOIN categories c on c.id = t.category_id
LEFT JOIN post_custom_fields pc ON pc.post_id = a.target_post_id AND pc.name = 'action_code_who'
LEFT JOIN post_custom_fields pc2 ON pc2.post_id = a.target_post_id AND pc2.name = 'action_code_path'
WHERE `+strings.Join(where, " AND ")+`
ORDER BY a.created_at desc
OFFSET ?
LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, r := range rows {
		f, err := decodeFacts(r.Facts)
		if err != nil {
			return nil, err
		}
		if f.readable(g) {
			out = append(out, r)
		}
	}
	return out, nil
}

func inInts(v []int) string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

func itoa(n int) string { return strconv.Itoa(n) }
