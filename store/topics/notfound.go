// Package topics reads topic lists.
//
// Derived from Discourse (GPLv2): app/controllers/application_controller.rb
// (build_not_found_page), lib/topic_query.rb (list_top_for, default_results)
// and app/models/topic.rb (Topic.recent, listable_topics, secured).
package topics

import (
	"context"
	"strconv"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/store/categories"
)

// Link is what a topic link with a category badge reads.
type Link struct {
	ID         int64
	Slug       string
	FancyTitle string `db:"fancy_title"`
	CategoryID *int64 `db:"category_id"`
}

// RelativeURL is Topic#relative_url.
func (l Link) RelativeURL() string {
	slug := l.Slug
	if slug == "" {
		slug = "topic"
	}
	return "/t/" + slug + "/" + itoa(l.ID)
}

// listable is Topic.listable_topics.visible.secured(guardian) without
// category definition topics (build_not_found_page's except_topic_ids):
// regular topics a visitor can list.
func listable(g *guardian.Guardian) (string, []any) {
	secured, args := categories.Secured(g)
	return `t.deleted_at is null and t.archetype <> 'private_message' and t.visible
		and (t.category_id is null or t.category_id in (select categories.id from categories where ` + secured + `))
		and t.id not in (select topic_id from categories where topic_id is not null)`, args
}

const linkColumns = `select t.id, coalesce(t.slug, '') as slug, coalesce(t.fancy_title, t.title) as fancy_title, t.category_id from topics t`

// TopViewed is TopicQuery.new(nil, except_topic_ids:).list_top_for("monthly")
// .topics.first(10) for an anonymous visitor: topics with a positive monthly
// score, best first. Muted categories (default_categories_muted) are not
// modelled.
func TopViewed(ctx context.Context, g *guardian.Guardian) ([]Link, error) {
	where, args := listable(g)
	return db.Select[Link](ctx, linkColumns+` join top_topics tt on tt.topic_id = t.id
		where `+where+` and tt.monthly_score > 0
		order by coalesce(tt.monthly_score, 0) desc, t.bumped_at desc limit 10`, args...)
}

// Recent is Topic.recent(10) without category definition topics: the
// newest listable topics.
func Recent(ctx context.Context, g *guardian.Guardian) ([]Link, error) {
	where, args := listable(g)
	return db.Select[Link](ctx, linkColumns+` where `+where+` order by t.created_at desc limit 10`, args...)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
