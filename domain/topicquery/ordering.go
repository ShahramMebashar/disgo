package topicquery

// SortableMapping is TopicQuery::SORTABLE_MAPPING: the topics column each
// public order sorts by ("op_likes" and "category" are special-cased).
var SortableMapping = map[string]string{
	"likes":    "like_count",
	"op_likes": "op_likes",
	"views":    "views",
	"posts":    "posts_count",
	"activity": "bumped_at",
	"posters":  "participant_count",
	"category": "category_id",
	"created":  "created_at",
}

// Ordering is apply_ordering's decision: the column and direction, or None
// when the list keeps its own order (unordered default lists).
type Ordering struct {
	Column string
	Desc   bool
	None   bool
}

// Order is apply_ordering (topic_query.rb:760-814) without plugin
// modifiers: ascending is compared to "true" exactly; an unknown order is
// the default, which is bumped_at, or no order for an unordered list
// sorted descending.
func Order(order, ascending string, unordered bool) Ordering {
	desc := ascending != "true"
	column, ok := SortableMapping[order]
	if !ok {
		if desc && unordered {
			return Ordering{None: true}
		}
		column = "bumped_at"
	}
	return Ordering{Column: column, Desc: desc}
}

// AppliesPinning is create_list's apply_pinning order check: pinned topics
// are prioritized for the activity and default orders only (no order is
// activity).
func AppliesPinning(order string) bool {
	return order == "" || order == "activity" || order == "default"
}
