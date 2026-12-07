package topics

import (
	"context"

	"go.laravel.com/db"

	"app/domain/guardian"
	"app/store/categories"
)

// FeaturedTopic is a category's featured topic: the topics row as lists
// read it and the category_featured_topics category it is featured in.
type FeaturedTopic struct {
	ListTopic
	FeaturedCategoryID int64 `db:"featured_category_id"`
}

// Featured is CategoryList#relevant_topics_query for an anonymous visitor:
// the featured topics of the categories, in rank order, that the guardian
// may list (Topic.secured without uncategorized topics, listable, visible),
// with their Extras.
func Featured(ctx context.Context, g *guardian.Guardian, categoryIDs []int64) ([]FeaturedTopic, error) {
	if len(categoryIDs) == 0 {
		return nil, nil
	}
	secured, args := categories.Secured(g)
	rows, err := db.Select[FeaturedTopic](ctx, listColumns+`, category_featured_topics.category_id as featured_category_id
		from topics inner join category_featured_topics on topics.id = category_featured_topics.topic_id
		where topics.deleted_at is null
		and topics.category_id in (select categories.id from categories where `+secured+`)
		and topics.archetype <> 'private_message' and topics.visible
		and category_featured_topics.category_id in (?)
		order by category_featured_topics.rank`, append(args, db.In(categoryIDs))...)
	if err != nil || len(rows) == 0 {
		return rows, err
	}
	list := make([]ListTopic, len(rows))
	for i := range rows {
		list[i] = rows[i].ListTopic
	}
	if err := Extras(ctx, list); err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].ListTopic = list[i]
	}
	return rows, nil
}
