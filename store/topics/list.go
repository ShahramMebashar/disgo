package topics

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/db"

	"app/domain/category"
	"app/domain/guardian"
	"app/domain/rbconv"
	"app/domain/topicquery"
)

// ListTopic is a topics row with the columns topic lists serialize, and
// what Extras adds from its first post, shared draft and image.
type ListTopic struct {
	ID                     int64
	Title                  string
	FancyTitle             *string `db:"fancy_title"`
	Slug                   *string
	PostsCount             int        `db:"posts_count"`
	ReplyCount             int        `db:"reply_count"`
	HighestPostNumber      int        `db:"highest_post_number"`
	HighestStaffPostNumber int        `db:"highest_staff_post_number"`
	ImageUploadID          *int64     `db:"image_upload_id"`
	CreatedAt              time.Time  `db:"created_at"`
	LastPostedAt           *time.Time `db:"last_posted_at"`
	BumpedAt               time.Time  `db:"bumped_at"`
	Archetype              string
	PinnedAt               *time.Time `db:"pinned_at"`
	PinnedGlobally         bool       `db:"pinned_globally"`
	PinnedUntil            *time.Time `db:"pinned_until"`
	Excerpt                *string
	Visible                bool
	Closed                 bool
	Archived               bool
	Subtype                *string
	Views                  int
	LikeCount              int        `db:"like_count"`
	HasSummary             bool       `db:"has_summary"`
	LastPostUserID         *int64     `db:"last_post_user_id"`
	UserID                 *int64     `db:"user_id"`
	CategoryID             *int64     `db:"category_id"`
	FeaturedUser1ID        *int64     `db:"featured_user1_id"`
	FeaturedUser2ID        *int64     `db:"featured_user2_id"`
	FeaturedUser3ID        *int64     `db:"featured_user3_id"`
	FeaturedUser4ID        *int64     `db:"featured_user4_id"`
	FeaturedLink           *string    `db:"featured_link"`
	VisibilityReasonID     *int       `db:"visibility_reason_id"`
	DeletedAt              *time.Time `db:"deleted_at"`

	// OpLikeCount is first_post.like_count; nil without a first post.
	OpLikeCount *int `db:"-"`
	// FirstPostHidden is first_post&.hidden?.
	FirstPostHidden bool `db:"-"`
	// SharedDraft is whether a shared_drafts row points at the topic.
	SharedDraft bool `db:"-"`
	// ImageURL is the share thumbnail's or image upload's URL, uncooked.
	ImageURL *string `db:"-"`
}

// Facts are the topic's visibility facts (guardian.TopicFacts); c is its
// category, nil when it has none or an unknown one.
func (t *ListTopic) Facts(c *category.Category) guardian.TopicFacts {
	f := guardian.TopicFacts{ID: t.ID, Category: c, Visible: t.Visible, Deleted: t.DeletedAt != nil,
		PrivateMessage: t.Archetype == "private_message", SharedDraft: t.SharedDraft}
	if t.UserID != nil {
		f.UserID = *t.UserID
	}
	return f
}

// FeaturedUserIDs is Topic#featured_user_ids: the four slots, nils dropped.
func (t *ListTopic) FeaturedUserIDs() []int64 {
	var ids []int64
	for _, p := range []*int64{t.FeaturedUser1ID, t.FeaturedUser2ID, t.FeaturedUser3ID, t.FeaturedUser4ID} {
		if p != nil {
			ids = append(ids, *p)
		}
	}
	return ids
}

// RecentUserIDs is TopicFeaturedUsers#recent_user_ids: the last two slots.
func (t *ListTopic) RecentUserIDs() []int64 {
	var ids []int64
	for _, p := range []*int64{t.FeaturedUser3ID, t.FeaturedUser4ID} {
		if p != nil {
			ids = append(ids, *p)
		}
	}
	return ids
}

const listColumns = `select topics.id, topics.title, topics.fancy_title, topics.slug, topics.posts_count,
	topics.reply_count, topics.highest_post_number, topics.highest_staff_post_number, topics.image_upload_id,
	topics.created_at, topics.last_posted_at, topics.bumped_at, topics.archetype, topics.pinned_at,
	topics.pinned_globally, topics.pinned_until, topics.excerpt, topics.visible, topics.closed, topics.archived,
	topics.subtype, topics.views, topics.like_count, topics.has_summary, topics.last_post_user_id, topics.user_id,
	topics.category_id, topics.featured_user1_id, topics.featured_user2_id, topics.featured_user3_id,
	topics.featured_user4_id, topics.featured_link, topics.visibility_reason_id, topics.deleted_at`

// ListQuery is TopicQuery#default_results and what the list methods add,
// resolved for one request. Every value is an integer or a fixed word, so
// the SQL inlines them as the reference's ActiveRecord does: the plan, and
// with it the order of rows tied on the sort key, is the reference's.
type ListQuery struct {
	// AllowedCategoryIDs is guardian.allowed_category_ids; AnyCategory
	// lifts the restriction (the system guardian).
	AllowedCategoryIDs []int64
	AnyCategory        bool
	// CategoryID is the list's category, 0 for none; CategoryIDs are the
	// categories it covers (Category.subcategory_ids, or itself alone with
	// NoSubcategories).
	CategoryID      int64
	CategoryIDs     []int64
	NoSubcategories bool
	// ShowDefinitions is show_category_definitions_in_topic_lists.
	ShowDefinitions bool
	NoDefinitions   bool
	// Visible keeps unlisted topics out (options[:visible]).
	Visible         bool
	Order           topicquery.Ordering
	UncategorizedID int64
	// TopPeriod joins top_topics and orders by the period's score.
	TopPeriod string
	PerPage   int
	Page      int
	// Pinning is create_list's apply_pinning.
	Pinning      bool
	Before       int
	BumpedBefore int
	Status       string
	MinPosts     *int
	MaxPosts     *int
	TopicIDs     []int64
	// MutedCategoryIDs is default_categories_muted (less the viewed
	// category); OnlyCategoryIDs the default categories a
	// mute_all_categories_by_default site still lists.
	MutedCategoryIDs []int64
	OnlyCategoryIDs  []int64
	// SharedDraftsCategoryID is shared_drafts_category, 0 when unset.
	SharedDraftsCategoryID int64
	// Search is a valid keyword search term (with_post_keywords), "" for
	// none; TSConfig is Search.ts_config (a fixed configuration name) and
	// Unaccent search_ignore_accents.
	Search   string
	TSConfig string
	Unaccent bool
	// None empties the list (watching_first_post without a user).
	None bool
	Now  time.Time
}

// List runs the list query and prioritize_pinned_topics: the topics of
// the requested page.
func List(ctx context.Context, q ListQuery) ([]ListTopic, error) {
	if q.TopPeriod != "" && !slices.Contains(topicquery.Periods, q.TopPeriod) {
		return nil, ErrInvalidTopPeriod
	}
	if q.Search == "" {
		return list(ctx, q)
	}
	return WithKeywordSearchTimeout(ctx, func(ctx context.Context) ([]ListTopic, error) { return list(ctx, q) })
}

// ErrInvalidTopPeriod is a top period that is not one of TopTopic.periods;
// the period becomes part of a column name, so it is checked here too.
var ErrInvalidTopPeriod = errors.New("invalid top period")

// keywordSearchTimeout is Topic::KeywordSearch::STATEMENT_TIMEOUT_MS.
const keywordSearchTimeout = 10_000

// ErrKeywordSearchTimeout is a keyword search Postgres cancelled at its
// statement timeout; the action answers it as invalid parameters.
var ErrKeywordSearchTimeout = errors.New("keyword search timed out")

// WithKeywordSearchTimeout is Topic::KeywordSearch#with_keyword_search_timeout:
// fn's queries run in a transaction whose statement timeout is at most 10s.
func WithKeywordSearchTimeout(ctx context.Context, fn func(ctx context.Context) ([]ListTopic, error)) ([]ListTopic, error) {
	out, err := db.TransactionValue(ctx, func(ctx context.Context) ([]ListTopic, error) {
		if _, err := db.Exec(ctx, `SELECT set_config('statement_timeout', LEAST(NULLIF(setting::int, 0), ?)::text, true)
			FROM pg_settings WHERE name = 'statement_timeout'`, keywordSearchTimeout); err != nil {
			return nil, err
		}
		return fn(ctx)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "57014" { // query_canceled
		return nil, ErrKeywordSearchTimeout
	}
	return out, err
}

func list(ctx context.Context, q ListQuery) ([]ListTopic, error) {
	from, where, args := q.from(), q.where(), q.args()
	limit := " limit " + itoa(int64(q.PerPage))
	if !q.Pinning {
		return selectList(ctx, from, where, args, q.orderBy(), limit+q.offset(q.Page*q.PerPage))
	}
	clause := "pinned_globally AND  pinned_at IS NOT NULL "
	if q.CategoryID != 0 {
		clause = "topics.category_id = " + itoa(q.CategoryID) + " AND pinned_at IS NOT NULL "
	}
	pinned, err := selectList(ctx, from, append(where, "("+clause+")"), args, ` order by "topics"."pinned_at" desc`, limit)
	if err != nil {
		return nil, err
	}
	offset := q.offset(q.Page * q.PerPage)
	if q.Page > 0 {
		offset = " offset " + strconv.Itoa(topicquery.UnpinnedOffset(q.Page, q.PerPage, len(pinned)))
	}
	unpinned, err := selectList(ctx, from, append(where, "(NOT ( "+clause+" ))"), args, q.orderBy(), limit+offset)
	if err != nil {
		return nil, err
	}
	return topicquery.Prioritize(pinned, unpinned, q.Page, q.PerPage), nil
}

func selectList(ctx context.Context, from string, where []string, args []any, order, tail string) ([]ListTopic, error) {
	return db.Select[ListTopic](ctx, listColumns+from+" where "+strings.Join(where, " and ")+order+tail, args...)
}

// args are the bind parameters of where: the search term only.
func (q ListQuery) args() []any {
	if q.Search == "" {
		return nil
	}
	return []any{topicquery.TSQueryTerm(q.Search)}
}

// keywordSearch is Topic.with_post_keywords over Post.with_visible_post_types
// for an anonymous visitor: topics with a visible, unhidden post matching
// Search.ts_query (the term is the one bind parameter).
func (q ListQuery) keywordSearch() string {
	term := "?"
	if q.Unaccent {
		term = "unaccent(?)"
	}
	return `("topics"."id" in (select "posts"."topic_id" from "posts" inner join "post_search_data" on "post_search_data"."post_id" = "posts"."id"
		where "posts"."deleted_at" is null and (posts.post_type in (1, 2, 3)) and "posts"."hidden" = false
		and (post_search_data.search_data @@ regexp_replace(to_tsquery('` + q.TSConfig + `', ` + term + `)::text, '<->|<\d+>', '&', 'g')::tsquery)))`
}

func (q ListQuery) offset(n int) string {
	if n <= 0 {
		return ""
	}
	return " offset " + strconv.Itoa(n)
}

func (q ListQuery) from() string {
	from := ` from "topics"`
	if q.TopPeriod != "" {
		from += ` inner join "top_topics" on "top_topics"."topic_id" = "topics"."id"`
	}
	from += ` left outer join "categories" on "categories"."id" = "topics"."category_id"`
	if q.sharedDraftsViewed() {
		from += ` left outer join shared_drafts sd on sd.topic_id = topics.id`
	}
	return from
}

func (q ListQuery) sharedDraftsViewed() bool {
	return q.SharedDraftsCategoryID != 0 && q.CategoryID == q.SharedDraftsCategoryID
}

// where is default_results' conditions in the reference's order, then
// remove_muted's and apply_shared_drafts'.
func (q ListQuery) where() []string {
	w := []string{`"topics"."deleted_at" is null`}
	if q.CategoryID != 0 {
		if q.NoSubcategories {
			w = append(w, "(topics.category_id = "+itoa(q.CategoryID)+")")
		} else {
			w = append(w, "(topics.category_id in ("+rbconv.JoinInts(q.CategoryIDs)+"))")
			if !q.ShowDefinitions {
				w = append(w, "(categories.topic_id is distinct from topics.id or topics.category_id = "+itoa(q.CategoryID)+")")
			}
		}
	}
	w = append(w, `"topics"."archetype" != 'private_message'`)
	switch {
	case q.AnyCategory:
	case len(q.AllowedCategoryIDs) == 0:
		w = append(w, "(topics.category_id is null)")
	default:
		w = append(w, "(topics.category_id is null or categories.id in ("+rbconv.JoinInts(q.AllowedCategoryIDs)+"))")
	}
	if q.NoDefinitions {
		w = append(w, "(coalesce(categories.topic_id, 0) <> topics.id)")
	}
	if q.Visible {
		w = append(w, `"topics"."visible" = true`)
	}
	if q.TopicIDs != nil {
		ids := "null"
		if len(q.TopicIDs) > 0 {
			ids = rbconv.JoinInts(q.TopicIDs)
		}
		w = append(w, "(topics.id in ("+ids+"))")
	}
	if q.Search != "" {
		w = append(w, q.keywordSearch())
	}
	if q.None {
		w = append(w, "(1=0)")
	}
	w = append(w, q.filters()...)
	if q.TopPeriod != "" {
		if score := q.topScore(); score != "" {
			w = append(w, "("+score+" > 0)")
		} else {
			w = append(w, "(1=0)")
		}
	}
	return append(w, q.mutedAndDrafts()...)
}

// topScore is TopPeriod's top_topics score column, "" for anything but one
// of TopTopic.periods: every query of a ListQuery interpolates the period
// through here, whichever entry point built it.
func (q ListQuery) topScore() string {
	if !slices.Contains(topicquery.Periods, q.TopPeriod) {
		return ""
	}
	return "top_topics." + q.TopPeriod + "_score"
}

// filters are default_results' before, bumped_before, status, max_posts
// and min_posts.
func (q ListQuery) filters() []string {
	var w []string
	day := 24 * time.Hour
	if q.Before > 0 {
		w = append(w, "(topics.created_at < '"+q.Now.Add(-time.Duration(q.Before)*day).UTC().Format("2006-01-02 15:04:05.999999")+"')")
	}
	if q.BumpedBefore > 0 {
		w = append(w, "(topics.bumped_at < '"+q.Now.Add(-time.Duration(q.BumpedBefore)*day).UTC().Format("2006-01-02 15:04:05.999999")+"')")
	}
	if s := statusFilter(q.Status); s != "" {
		w = append(w, s)
	}
	if q.MaxPosts != nil {
		w = append(w, "(topics.posts_count <= "+strconv.Itoa(*q.MaxPosts)+")")
	}
	if q.MinPosts != nil {
		w = append(w, "(topics.posts_count >= "+strconv.Itoa(*q.MinPosts)+")")
	}
	return w
}

// statusFilter is TopicsFilter#filter_status for an anonymous visitor
// (deleted topics are never visible to one); an unknown status filters
// nothing.
func statusFilter(status string) string {
	switch status {
	case "open":
		return "(not topics.closed and not topics.archived)"
	case "closed":
		return "(topics.closed)"
	case "archived":
		return "(topics.archived)"
	case "listed":
		return "(topics.visible)"
	case "unlisted":
		return "(not topics.visible)"
	case "deleted":
		return "(1=0)"
	case "public":
		return "(not categories.read_restricted)"
	case "noreplies":
		return "(topics.posts_count = 1)"
	case "single_user", "single-user":
		return "(topics.participant_count = 1)"
	case "scheduled": // TopicTimer.types[:publish_to_category]
		return `("topics"."id" in (select "topic_timers"."timerable_id" from "topic_timers" where "topic_timers"."deleted_at" is null and "topic_timers"."status_type" = 3))`
	}
	return ""
}

func (q ListQuery) mutedAndDrafts() []string {
	var w []string
	switch {
	case len(q.OnlyCategoryIDs) > 0:
		w = append(w, "(categories.id in ("+rbconv.JoinInts(q.OnlyCategoryIDs)+"))")
	case len(q.MutedCategoryIDs) > 0:
		w = append(w, `"categories"."id" not in (`+rbconv.JoinInts(q.MutedCategoryIDs)+")")
	}
	if q.SharedDraftsCategoryID != 0 {
		if q.sharedDraftsViewed() {
			w = append(w, "(sd.id is null)")
		} else {
			w = append(w, `"topics"."category_id" != `+itoa(q.SharedDraftsCategoryID))
		}
	}
	return w
}

// orderBy is apply_ordering's ORDER BY, or list_top_for's.
func (q ListQuery) orderBy() string {
	if q.TopPeriod != "" {
		if score := q.topScore(); score != "" {
			return " order by coalesce(" + score + ", 0) desc, topics.bumped_at desc"
		}
		return "" // where lists nothing
	}
	o := q.Order
	if o.None {
		return ""
	}
	dir := " asc"
	if o.Desc {
		dir = " desc"
	}
	switch o.Column {
	case "category_id":
		return " order by case when categories.id = " + itoa(q.UncategorizedID) + " then '' else categories.name end" + dir
	case "op_likes":
		return " order by (select like_count from posts p3 where p3.topic_id = topics.id and p3.post_number = 1)" + dir
	}
	return " order by topics." + o.Column + dir
}
