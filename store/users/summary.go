package users

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/domain/rbconv"
)

// maxSummaryResults is UserSummary::MAX_SUMMARY_RESULTS.
const maxSummaryResults = 6

// SummaryTopic is a topics row as UserSummarySerializer::TopicSerializer
// reads it.
type SummaryTopic struct {
	ID         int64
	Title      string
	FancyTitle *string `db:"fancy_title"`
	Slug       *string
	PostsCount int       `db:"posts_count"`
	CategoryID *int64    `db:"category_id"`
	LikeCount  int       `db:"like_count"`
	CreatedAt  time.Time `db:"created_at"`
	Facts      string    `db:"facts"`
}

const summaryTopicColumns = `t.id, t.title, t.fancy_title, t.slug, t.posts_count, t.category_id, t.like_count, t.created_at`

// SummaryTopics is UserSummary#topics: the user's listable topics, most
// liked first.
func SummaryTopics(ctx context.Context, g *guardian.Guardian, userID int64) ([]SummaryTopic, error) {
	where, args := listableSecured(g, "t")
	rows, err := db.Select[SummaryTopic](ctx, `select `+summaryTopicColumns+`, `+factsSQL("t", "")+` as facts
		from topics t where `+where+` and t.user_id = ? order by t.like_count desc, t.created_at desc limit ?`,
		append(args, userID, maxSummaryResults)...)
	if err != nil {
		return nil, err
	}
	return keepVisible(g, rows, func(r SummaryTopic) string { return r.Facts })
}

// Reply is a post of UserSummary#replies with its topic.
type Reply struct {
	PostNumber int       `db:"post_number"`
	LikeCount  int       `db:"like_count"`
	CreatedAt  time.Time `db:"created_at"`
	Topic      SummaryTopic
}

type replyRow struct {
	PostNumber    int       `db:"post_number"`
	PostLikeCount int       `db:"post_like_count"`
	PostCreatedAt time.Time `db:"post_created_at"`
	SummaryTopic
}

// postQuery is UserSummary#post_query's conditions: the user's posts of
// the regular type in listable topics.
func postQuery(g *guardian.Guardian, userID int64) (string, []any) {
	where, args := listableSecured(g, "t")
	return `p.deleted_at is null and p.post_type in (` + itoa(guardian.PostTypeRegular) + `) and ` + where + ` and p.user_id = ?`,
		append(args, userID)
}

// SummaryReplies is UserSummary#replies: the user's replies, most liked first.
func SummaryReplies(ctx context.Context, g *guardian.Guardian, userID int64) ([]Reply, error) {
	where, args := postQuery(g, userID)
	rows, err := db.Select[replyRow](ctx, `select p.post_number, p.like_count as post_like_count, p.created_at as post_created_at,
			`+summaryTopicColumns+`, `+factsSQL("t", "p")+` as facts
		from posts p join topics t on t.deleted_at is null and t.id = p.topic_id
		where `+where+` and (post_number > 1) order by p.like_count desc, p.created_at desc limit ?`,
		append(args, maxSummaryResults)...)
	if err != nil {
		return nil, err
	}
	rows, err = keepVisible(g, rows, func(r replyRow) string { return r.Facts })
	out := make([]Reply, len(rows))
	for i, r := range rows {
		out[i] = Reply{PostNumber: r.PostNumber, LikeCount: r.PostLikeCount, CreatedAt: r.PostCreatedAt, Topic: r.SummaryTopic}
	}
	return out, err
}

// Link is a topic_links row of UserSummary#links with its topic.
type Link struct {
	URL        string
	Title      *string `db:"link_title"`
	Clicks     int
	PostNumber int `db:"post_number"`
	SummaryTopic
}

// SummaryLinks is UserSummary#links: the user's external links, most
// clicked first.
func SummaryLinks(ctx context.Context, g *guardian.Guardian, userID int64) ([]Link, error) {
	where, args := listableSecured(g, "t")
	rows, err := db.Select[Link](ctx, `select l.url, l.title as link_title, l.clicks, p.post_number, `+summaryTopicColumns+`,
			`+factsSQL("t", "p")+` as facts
		from topic_links l
		join topics t on t.deleted_at is null and t.id = l.topic_id
		join posts p on p.deleted_at is null and p.id = l.post_id
		where p.user_id = ? and p.hidden = false and (p.post_type in (`+rbconv.JoinInts(g.VisiblePostTypes())+`)) and `+where+`
			and l.user_id = ? and l.internal = false and l.reflection = false and l.quote = false
		order by clicks desc, l.created_at desc limit ?`,
		append(append([]any{userID}, args...), userID, maxSummaryResults)...)
	if err != nil {
		return nil, err
	}
	return keepVisible(g, rows, func(r Link) string { return r.Facts })
}

// UserCount is a user of the summary's user lists with its count.
type UserCount struct {
	UserID int64 `db:"user_id"`
	Count  int
	Facts  string `db:"facts"`
}

// likes is the summary's like lists: was_liked actions on listable topics,
// grouped by the column.
func likes(ctx context.Context, g *guardian.Guardian, column, filter string, userID int64) ([]UserCount, error) {
	where, args := listableSecured(g, "t")
	rows, err := db.Select[UserCount](ctx, `select a.`+column+` as user_id, count(*) as count,
			json_agg(`+factsSQL("t", "p")+`)::text as facts
		from user_actions a
		join topics t on t.deleted_at is null and t.id = a.target_topic_id
		join posts p on p.deleted_at is null and p.id = a.target_post_id
		where `+where+` and a.`+filter+` = ? and a.action_type = 2
		group by a.`+column+` order by count(*) desc limit ?`, append(args, userID, maxSummaryResults)...)
	if err != nil {
		return nil, err
	}
	return recount(g, rows)
}

// MostLikedBy is UserSummary#most_liked_by_users: who liked the user's
// posts most, by acting user.
func MostLikedBy(ctx context.Context, g *guardian.Guardian, userID int64) ([]UserCount, error) {
	return likes(ctx, g, "acting_user_id", "user_id", userID)
}

// MostLiked is UserSummary#most_liked_users: whose posts the user liked most.
func MostLiked(ctx context.Context, g *guardian.Guardian, userID int64) ([]UserCount, error) {
	return likes(ctx, g, "user_id", "acting_user_id", userID)
}

// MostRepliedTo is UserSummary#most_replied_to_users: whom the user's
// replies answer most (other users' visible posts outside messages).
func MostRepliedTo(ctx context.Context, g *guardian.Guardian, userID int64) ([]UserCount, error) {
	where, args := postQuery(g, userID)
	rows, err := db.Select[UserCount](ctx, `select replies.user_id, count(*) as count,
			json_agg(`+factsSQL("t", "replies")+`)::text as facts
		from posts p join topics t on t.deleted_at is null and t.id = p.topic_id
		join posts replies on p.topic_id = replies.topic_id and p.reply_to_post_number = replies.post_number
		join topics on replies.topic_id = topics.id and topics.archetype <> 'private_message'
			and replies.post_type in (`+itoa(guardian.PostTypeRegular)+`)
		where `+where+` and replies.user_id <> p.user_id
		group by replies.user_id order by count(*) desc limit ?`, append(args, maxSummaryResults)...)
	if err != nil {
		return nil, err
	}
	return recount(g, rows)
}

// recount replaces each count with the rows the guardian lets through,
// drops users left with none and keeps the SQL order otherwise.
func recount(g *guardian.Guardian, rows []UserCount) ([]UserCount, error) {
	out := rows[:0]
	for _, r := range rows {
		n, err := visibleCount(g, r.Facts)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			r.Count = n
			out = append(out, r)
		}
	}
	return out, nil
}

// TopCategory is a category of UserSummary#top_categories with the user's
// counts in it.
type TopCategory struct {
	ID               int64
	Name             string
	Color            string
	TextColor        string  `db:"text_color"`
	StyleType        int     `db:"style_type"`
	Icon             *string `db:"icon"`
	Emoji            *string `db:"emoji"`
	Slug             string
	ReadRestricted   bool   `db:"read_restricted"`
	ParentCategoryID *int64 `db:"parent_category_id"`
	TopicCount       int    `db:"-"`
	PostCount        int    `db:"-"`
}

// TopCategories is UserSummary#top_categories before its sort: the
// categories the user posted in most, with the user's reply and topic
// counts, in the order the categories query returns them.
func TopCategories(ctx context.Context, g *guardian.Guardian, userID int64) ([]TopCategory, error) {
	where, args := postQuery(g, userID)
	type idRow struct {
		CategoryID *int64 `db:"category_id"`
		Facts      string
	}
	ids, err := db.Select[idRow](ctx, `select t.category_id, json_agg(`+factsSQL("t", "p")+`)::text as facts
		from posts p join topics t on t.deleted_at is null and t.id = p.topic_id
		where `+where+` group by t.category_id order by count(*) desc limit ?`, append(args, maxSummaryResults)...)
	if err != nil {
		return nil, err
	}
	var present []int64
	for _, r := range ids {
		n, err := visibleCount(g, r.Facts)
		if err != nil {
			return nil, err
		}
		if r.CategoryID != nil && n > 0 { // a category only rows the guardian refuses name is dropped
			present = append(present, *r.CategoryID)
		}
	}
	if len(present) == 0 {
		return nil, nil
	}
	cats, err := db.Select[TopCategory](ctx, `select id, name, color, text_color, style_type, icon, emoji, slug, read_restricted,
		parent_category_id from categories where id in (?)`, db.In(present))
	if err != nil || len(cats) == 0 {
		return nil, err
	}
	return cats, countInCategories(ctx, g, userID, cats)
}

// countInCategories sets each category's post_count (the user's replies)
// and topic_count (the user's listable topics), each row rechecked with
// the guardian.
func countInCategories(ctx context.Context, g *guardian.Guardian, userID int64, cats []TopCategory) error {
	index := make(map[int64]*TopCategory, len(cats))
	catIDs := make([]int64, len(cats))
	for i := range cats {
		index[cats[i].ID] = &cats[i]
		catIDs[i] = cats[i].ID
	}
	type countRow struct {
		CategoryID int64 `db:"category_id"`
		Facts      string
	}
	where, args := postQuery(g, userID)
	posts, err := db.Select[countRow](ctx, `select t.category_id, json_agg(`+factsSQL("t", "p")+`)::text as facts
		from posts p join topics t on t.deleted_at is null and t.id = p.topic_id
		where `+where+` and (post_number > 1) and (t.category_id in (?)) group by t.category_id`,
		append(args, db.In(catIDs))...)
	if err != nil {
		return err
	}
	topicWhere, topicArgs := listableSecured(g, "t")
	topics, err := db.Select[countRow](ctx, `select t.category_id, json_agg(`+factsSQL("t", "")+`)::text as facts
		from topics t where `+topicWhere+` and (t.category_id in (?)) and t.user_id = ? group by t.category_id`,
		append(topicArgs, db.In(catIDs), userID)...)
	if err != nil {
		return err
	}
	for _, r := range posts {
		if c := index[r.CategoryID]; c != nil {
			if c.PostCount, err = visibleCount(g, r.Facts); err != nil {
				return err
			}
		}
	}
	for _, r := range topics {
		if c := index[r.CategoryID]; c != nil {
			if c.TopicCount, err = visibleCount(g, r.Facts); err != nil {
				return err
			}
		}
	}
	return nil
}

// keepVisible drops the rows the guardian does not let through.
func keepVisible[T any](g *guardian.Guardian, rows []T, facts func(T) string) ([]T, error) {
	out := rows[:0]
	for _, r := range rows {
		f, err := decodeFacts(facts(r))
		if err != nil {
			return nil, err
		}
		if f.discoverable(g) {
			out = append(out, r)
		}
	}
	return out, nil
}
