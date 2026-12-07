package categories

import (
	"context"
	"strconv"

	"go.laravel.com/db"

	"app/domain/guardian"
)

// Ordered is CategoryList#find_categories' query without pagination:
// Category.secured(guardian) ordered by CategoryList.order_categories
// (category_list.rb:62-73), the children of parentID when it is not 0.
// Without fixed positions a category sorts by its newest featured topic
// (deleted topics are out of the join, as Topic's default scope puts them);
// one whose featured topics all sit in hidden categories drops out, as in
// the reference. The subquery is taken before the parent filter applies.
func Ordered(ctx context.Context, g *guardian.Guardian, parentID int64, fixedPositions bool) ([]int64, error) {
	secured, args := Secured(g)
	where := secured
	if parentID != 0 {
		where += " and categories.parent_category_id = " + strconv.FormatInt(parentID, 10)
	}
	if fixedPositions {
		return db.Select[int64](ctx, `select categories.id from categories where `+where+
			` order by categories.position, categories.id`, args...)
	}
	return db.Select[int64](ctx, `select categories.id from categories
		left outer join category_featured_topics on category_featured_topics.category_id = categories.id
		left outer join topics on topics.id = category_featured_topics.topic_id and topics.deleted_at is null
		where `+where+` and (topics.category_id is null or topics.category_id in (select categories.id from categories where `+secured+`))
		group by categories.id
		order by max(topics.bumped_at) desc nulls last, categories.id asc`, append(args, args...)...)
}
