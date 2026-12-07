// Package posts reads a topic's post stream and what the post serializer
// loads for a page of posts, in batched queries.
//
// Derived from Discourse (GPLv2): lib/topic_view.rb (unfiltered_posts,
// filtered_post_stream, get_sort_order, filter_posts_by_ids,
// post_counts_by_user, participant_count), app/models/topic_link.rb
// (counts_for, topic_map) and lib/guardian/post_guardian.rb
// (filter_visible_posts).
package posts

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/domain/topicview"
)

// Filters narrow the stream as setup_filtered_posts does.
type Filters struct {
	// UsernameFilters keeps the first post and posts by these users
	// (lowercased usernames).
	UsernameFilters []string
	// RepliesToPostNumber keeps the first post, that post and its replies.
	RepliesToPostNumber int
	// TopLevelReplies keeps replies to no post (filter_top_level_replies).
	TopLevelReplies bool
	// UpwardsPostID keeps the first post, the reply chain above the post and
	// every post after it (filter_upwards_post_id).
	UpwardsPostID int64
	// MaxReplyHistory is SiteSetting.max_reply_history.
	MaxReplyHistory int
}

// Any is whether a filter is set.
func (f Filters) Any() bool { return f.ContainsGaps() || f.TopLevelReplies }

// ContainsGaps is TopicView#contains_gaps? for an anonymous visitor: the
// filters that leave gaps (top-level replies do not count).
func (f Filters) ContainsGaps() bool {
	return len(f.UsernameFilters) > 0 || f.RepliesToPostNumber > 0 || f.UpwardsPostID > 0
}

func inInts(types []int) string {
	parts := make([]string, len(types))
	for i, t := range types {
		parts[i] = strconv.Itoa(t)
	}
	return strings.Join(parts, ", ")
}

// unfiltered is unfiltered_posts: the topic's live posts of the visible
// types. Post's default scope hides deleted posts; can_see_deleted_posts?
// is staff only.
func unfiltered(topicID int64, g *guardian.Guardian) (string, []any) {
	where := `posts.topic_id = ? and posts.post_type in (` + inInts(g.VisiblePostTypes()) + `)`
	if !g.CanSeeDeletedPosts() {
		where = `posts.deleted_at is null and ` + where
	}
	return where, []any{topicID}
}

const streamColumns = `select posts.id, posts.post_number, posts.sort_order,
	(EXTRACT(EPOCH FROM CURRENT_TIMESTAMP - posts.created_at) / 86400)::INT as days_ago, posts.post_type,
	posts.deleted_at is not null as deleted, posts.hidden, coalesce(posts.user_id, 0) as user_id from posts`

// Stream is filtered_post_stream: the visible posts in sort order with
// their age in days, narrowed by the filters. topic is the topic's
// visibility facts: each post is checked again with the guardian.
func Stream(ctx context.Context, topic *guardian.TopicFacts, g *guardian.Guardian, f Filters) ([]topicview.StreamPost, error) {
	where, args := unfiltered(topic.ID, g)
	more, moreArgs, err := f.where(ctx, topic.ID)
	if err != nil {
		return nil, err
	}
	rows, err := db.Select[topicview.StreamPost](ctx, streamColumns+` where `+where+more+` order by posts.sort_order asc`,
		append(args, moreArgs...)...)
	if err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, p := range rows {
		if g.CanSeeStreamPost(guardian.PostFacts{ID: p.ID, UserID: p.UserID, Topic: topic, PostType: p.PostType, Deleted: p.Deleted,
			Hidden: p.Hidden}) {
			out = append(out, p)
		}
	}
	return out, nil
}

// Unfiltered is the unfiltered stream (unfiltered_posts in sort order).
func Unfiltered(ctx context.Context, topic *guardian.TopicFacts, g *guardian.Guardian) ([]topicview.StreamPost, error) {
	return Stream(ctx, topic, g, Filters{})
}

func (f Filters) where(ctx context.Context, topicID int64) (string, []any, error) {
	var w strings.Builder
	var args []any
	if len(f.UsernameFilters) > 0 {
		w.WriteString(` and (posts.post_number = 1 OR posts.user_id IN (SELECT u.id FROM users u WHERE u.username_lower IN (?)))`)
		args = append(args, db.In(f.UsernameFilters))
	}
	if f.RepliesToPostNumber > 0 {
		postID, err := db.Select[int64](ctx, `select id from posts where deleted_at is null and topic_id = ? and post_number = ? limit 1`,
			topicID, f.RepliesToPostNumber)
		if err != nil {
			return "", nil, err
		}
		var id any
		if len(postID) > 0 {
			id = postID[0]
		}
		w.WriteString(` and (posts.post_number = 1 OR posts.post_number = ? OR posts.reply_to_post_number = ?
			OR posts.id IN (SELECT pr.reply_post_id FROM post_replies pr WHERE pr.post_id = ?))`)
		args = append(args, f.RepliesToPostNumber, f.RepliesToPostNumber, id)
	}
	if f.TopLevelReplies {
		w.WriteString(` and (posts.post_number > 1 AND posts.reply_to_post_number IS NULL)`)
	}
	if f.UpwardsPostID > 0 {
		ids, err := replyHistory(ctx, f.UpwardsPostID, f.MaxReplyHistory)
		if err != nil {
			return "", nil, err
		}
		ids = append(ids, f.UpwardsPostID)
		maxID := f.UpwardsPostID
		for _, id := range ids {
			maxID = max(maxID, id)
		}
		w.WriteString(` and (posts.post_number = 1 OR posts.id IN (?) OR posts.id > ?)`)
		args = append(args, db.In(ids), maxID)
	}
	return w.String(), args, nil
}

// replyHistory is find_post_replies_ids: the posts the post replies to, up
// the chain.
func replyHistory(ctx context.Context, postID int64, maxHistory int) ([]int64, error) {
	return db.Select[int64](ctx, `WITH RECURSIVE breadcrumb(id, reply_to_post_number, topic_id, level) AS (
		SELECT id, reply_to_post_number, topic_id, 0 FROM posts WHERE id = ?
		UNION
		SELECT p.id, p.reply_to_post_number, p.topic_id, b.level + 1 FROM posts AS p, breadcrumb AS b
		WHERE b.reply_to_post_number = p.post_number AND b.topic_id = p.topic_id AND b.level < `+strconv.Itoa(maxHistory)+`)
		SELECT id FROM breadcrumb WHERE id <> ? ORDER BY id`, postID, postID)
}

// SortOrder is get_sort_order: the sort order of the post with the number,
// else of the post nearest to it (any post of the topic); nil for none.
func SortOrder(ctx context.Context, topicID int64, postNumber int) (*int, error) {
	rows, err := db.Select[*int](ctx, `SELECT posts.sort_order FROM posts WHERE posts.post_number = `+strconv.Itoa(postNumber)+
		` AND posts.topic_id = `+strconv.FormatInt(topicID, 10)+` LIMIT 1`)
	if err != nil || len(rows) > 0 {
		if len(rows) > 0 {
			return rows[0], nil
		}
		return nil, err
	}
	rows, err = db.Select[*int](ctx, `SELECT posts.sort_order FROM posts WHERE posts.topic_id = `+strconv.FormatInt(topicID, 10)+
		` ORDER BY @(post_number - `+strconv.Itoa(postNumber)+`) LIMIT 1`)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// Post is a posts row as PostSerializer reads it.
type Post struct {
	ID                int64
	UserID            *int64 `db:"user_id"`
	TopicID           int64  `db:"topic_id"`
	PostNumber        int    `db:"post_number"`
	Raw               string
	Cooked            string
	CreatedAt         time.Time  `db:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at"`
	ReplyToPostNumber *int       `db:"reply_to_post_number"`
	ReplyCount        int        `db:"reply_count"`
	QuoteCount        int        `db:"quote_count"`
	DeletedAt         *time.Time `db:"deleted_at"`
	LikeCount         int        `db:"like_count"`
	IncomingLinkCount int        `db:"incoming_link_count"`
	Score             *float64
	Reads             int
	PostType          int  `db:"post_type"`
	SortOrder         *int `db:"sort_order"`
	Hidden            bool
	HiddenReasonID    *int       `db:"hidden_reason_id"`
	LastVersionAt     *time.Time `db:"last_version_at"`
	UserDeleted       bool       `db:"user_deleted"`
	ReplyToUserID     *int64     `db:"reply_to_user_id"`
	DeletedByID       *int64     `db:"deleted_by_id"`
	EditReason        *string    `db:"edit_reason"`
	Version           int
	PublicVersion     int `db:"public_version"`
	Wiki              bool
	ReplyQuoted       bool    `db:"reply_quoted"`
	ViaEmail          bool    `db:"via_email"`
	ActionCode        *string `db:"action_code"`
	LockedByID        *int64  `db:"locked_by_id"`
	ImageURL          *string `db:"image_url"`
}

// Facts are the post's visibility facts (guardian.PostFacts) for its topic.
func (p *Post) Facts(topic *guardian.TopicFacts) guardian.PostFacts {
	f := guardian.PostFacts{ID: p.ID, Topic: topic, PostType: p.PostType, Deleted: p.DeletedAt != nil, Hidden: p.Hidden}
	if p.UserID != nil {
		f.UserID = *p.UserID
	}
	return f
}

const postColumns = `select posts.id, posts.user_id, posts.topic_id, posts.post_number, posts.raw, posts.cooked, posts.created_at,
	posts.updated_at, posts.reply_to_post_number, posts.reply_count, posts.quote_count, posts.deleted_at, posts.like_count,
	posts.incoming_link_count, posts.score, posts.reads, posts.post_type, posts.sort_order, posts.hidden, posts.hidden_reason_id,
	posts.last_version_at, posts.user_deleted, posts.reply_to_user_id, posts.deleted_by_id, posts.edit_reason, posts.version,
	posts.public_version, posts.wiki, posts.reply_quoted, posts.via_email, posts.action_code, posts.locked_by_id,
	iu.url as image_url from posts left join uploads iu on iu.id = posts.image_upload_id`

// ByIDs is filter_posts_by_ids: the topic's visible posts among the ids,
// in sort order (descending with desc).
func ByIDs(ctx context.Context, topicID int64, ids []int64, g *guardian.Guardian, desc bool) ([]Post, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	where, args := unfiltered(topicID, g)
	order := " order by posts.sort_order asc"
	if desc {
		order = " order by posts.sort_order desc"
	}
	return db.Select[Post](ctx, postColumns+` where posts.id in (?) and `+where+order, append([]any{db.In(ids)}, args...)...)
}

// PostCount is a row of post_counts_by_user.
type PostCount struct {
	UserID int64 `db:"user_id"`
	Count  int   `db:"count_all"`
}

// CountsByUser is post_counts_by_user: the top posters of the topic, most
// posts first.
func CountsByUser(ctx context.Context, topicID int64, g *guardian.Guardian) ([]PostCount, error) {
	return db.Select[PostCount](ctx, `SELECT user_id, count(*) AS count_all FROM posts
		WHERE topic_id = ? AND post_type IN (`+inInts(g.VisiblePostTypes())+`) AND user_id IS NOT NULL
		AND posts.deleted_at IS NULL AND action_code IS NULL
		GROUP BY user_id ORDER BY count_all DESC LIMIT `+strconv.Itoa(topicview.MaxParticipants), topicID)
}

// DistinctPosters is participant_count's count of the users of the posts.
func DistinctPosters(ctx context.Context, postIDs []int64) (int, error) {
	if len(postIDs) == 0 {
		return 0, nil
	}
	return db.SelectOne[int](ctx, `SELECT COUNT(DISTINCT user_id) FROM posts WHERE id IN (?) AND user_id IS NOT NULL`, db.In(postIDs))
}

// CustomFields are the posts' custom fields with the names
// (Post.custom_fields_for_ids), by post id.
func CustomFields(ctx context.Context, postIDs []int64, names []string) (map[int64]map[string]string, error) {
	out := map[int64]map[string]string{}
	if len(postIDs) == 0 || len(names) == 0 {
		return out, nil
	}
	type row struct {
		PostID int64 `db:"post_id"`
		Name   string
		Value  *string
	}
	rows, err := db.Select[row](ctx, `select post_id, name, value from post_custom_fields where post_id in (?) and name in (?)
		order by id`, db.In(postIDs), db.In(names))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if out[r.PostID] == nil {
			out[r.PostID] = map[string]string{}
		}
		if r.Value != nil {
			out[r.PostID][r.Name] = *r.Value
		}
	}
	return out, nil
}

// Notice is a post's notice custom field (Post::NOTICE, a JSON object).
func Notice(raw string) map[string]any {
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return nil
	}
	return m
}

// Link is one of TopicLink.counts_for's links.
type Link struct {
	PostID     int64 `db:"post_id"`
	URL        string
	Clicks     int
	Title      *string
	Internal   bool
	Reflection bool
}

// linkVisibility is apply_link_visibility_filters for the visitor.
func linkVisibility(g *guardian.Guardian, link, topic, posts, category string) string {
	w := `` + topic + `.deleted_at IS NULL AND (` + topic + `.id IS NULL OR ` + topic + `.visible = true)
		AND (` + topic + `.category_id IS NULL OR ` + category + `.id IS NOT NULL)
		AND (` + link + `.internal = false OR ` + topic + `.id IS NOT NULL)
		AND (` + link + `.link_post_id IS NULL OR (` + posts + `.id IS NOT NULL AND ` + posts + `.deleted_at IS NULL))
		AND (` + link + `.link_post_id IS NULL OR ` + posts + `.post_type IN (` + inInts(g.VisiblePostTypes()) + `))`
	if !g.IsStaff() {
		w += ` AND (` + link + `.link_post_id IS NULL OR ` + posts + `.hidden = false)`
	}
	return w + ` AND COALESCE(` + topic + `.archetype, 'regular') <> 'private_message'` + secureCategory(g, category)
}

// secureCategory is MiniSqlMultisiteConnection#secure_category.
func secureCategory(g *guardian.Guardian, alias string) string {
	ids := g.SecureCategoryIDs()
	if len(ids) == 0 {
		return ` AND (NOT COALESCE(` + alias + `.read_restricted, false))`
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return ` AND (NOT COALESCE(` + alias + `.read_restricted, false) OR ` + alias + `.id in (` + strings.Join(parts, ", ") + `))`
}

// LinkCounts is TopicLink.counts_for: the links of the posts (visible
// sources only), by post id.
func LinkCounts(ctx context.Context, postIDs []int64, g *guardian.Guardian) (map[int64][]Link, error) {
	out := map[int64][]Link{}
	if len(postIDs) == 0 {
		return out, nil
	}
	rows, err := db.Select[Link](ctx, `SELECT l.post_id, l.url, l.clicks, COALESCE(t.title, l.title) AS title, l.internal, l.reflection
		FROM topic_links l
		LEFT JOIN topics t ON t.id = l.link_topic_id
		LEFT JOIN categories AS c ON c.id = t.category_id
		LEFT JOIN posts AS target_posts ON l.link_post_id = target_posts.id
		WHERE `+linkVisibility(g, "l", "t", "target_posts", "c")+` AND l.post_id in (?)
		ORDER BY reflection ASC, clicks DESC`, db.In(postIDs))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.PostID] = append(out[r.PostID], r)
	}
	return out, nil
}

// MapLink is a row of TopicLink.topic_map.
type MapLink struct {
	URL         string
	Title       *string
	LinkTopicID *int64 `db:"link_topic_id"`
	Reflection  bool
	Internal    bool
	Domain      string
	UserID      *int64 `db:"user_id"`
	Clicks      int
}

// TopicMap is TopicLink.topic_map: the topic's clicked links.
func TopicMap(ctx context.Context, topicID int64, g *guardian.Guardian) ([]MapLink, error) {
	hidden := ""
	if !g.IsStaff() {
		hidden = ` AND source_posts.hidden = false`
	}
	return db.Select[MapLink](ctx, `SELECT ftl.url, COALESCE(ft.title, ftl.title) AS title, ftl.link_topic_id, ftl.reflection,
		ftl.internal, ftl.domain, MIN(ftl.user_id) AS user_id, SUM(clicks) AS clicks
		FROM topic_links AS ftl
		JOIN posts AS source_posts ON ftl.post_id = source_posts.id
		LEFT JOIN topics AS ft ON ftl.link_topic_id = ft.id
		LEFT JOIN categories AS c ON c.id = ft.category_id
		LEFT JOIN posts AS target_posts ON ftl.link_post_id = target_posts.id
		WHERE ftl.topic_id = ? AND source_posts.deleted_at IS NULL
		AND source_posts.post_type IN (`+inInts(g.VisiblePostTypes())+`)`+hidden+` AND `+
		linkVisibility(g, "ftl", "ft", "target_posts", "c")+`
		AND (ftl.extension IS NULL OR ftl.extension NOT IN ('png','jpg','gif')) AND clicks > 0
		GROUP BY ftl.url, ft.title, ftl.title, ftl.link_topic_id, ftl.reflection, ftl.internal, ftl.domain
		ORDER BY clicks DESC, count(*) DESC LIMIT 51`, topicID)
}

// ByNumber is topic.posts.find_by(post_number:) with its user's username
// ("" without a user); nil for none.
func ByNumber(ctx context.Context, topicID int64, postNumber int) (*Post, string, error) {
	rows, err := db.Select[Post](ctx, postColumns+` where posts.deleted_at is null and posts.topic_id = ? and posts.post_number = ?
		limit 1`, topicID, postNumber)
	if err != nil || len(rows) == 0 {
		return nil, "", err
	}
	p := &rows[0]
	if p.UserID == nil {
		return p, "", nil
	}
	names, err := db.Select[string](ctx, `select username from users where id = ?`, *p.UserID)
	if err != nil || len(names) == 0 {
		return p, "", err
	}
	return p, names[0], nil
}
