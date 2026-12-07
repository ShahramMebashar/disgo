// Package categorylist is Discourse's CategoryList for an anonymous
// visitor: the visible categories of the categories page, their
// subcategories, featured topics and the per-request category fields.
//
// Derived from Discourse (GPLv2): app/models/category_list.rb,
// app/models/category.rb (preload_user_fields!),
// app/models/category_user.rb (notification_levels_for) and
// app/serializers/category_detailed_serializer.rb (count_with_subcategories).
package categorylist

import (
	"slices"

	"app/domain/category"
	"app/domain/guardian"
)

// NotificationLevels muted and regular (NotificationLevels.all).
const (
	LevelMuted   = 0
	LevelRegular = 1
)

// Options are CategoriesController#fetch_category_list's options and the
// settings CategoryList reads.
type Options struct {
	// ParentCategoryID lists the parent's children; 0 lists every category.
	ParentCategoryID     int64
	IncludeTopics        bool
	IncludeSubcategories bool
	Page                 int
	// AllowUncategorized is allow_uncategorized_topics.
	AllowUncategorized bool
	UncategorizedID    int64
	// Levels is CategoryUser.notification_levels_for(nil); DefaultLevel
	// CategoryUser.default_notification_level.
	Levels       map[int64]int
	DefaultLevel int
}

// Item is one listed category with what CategoryList and
// preload_user_fields! attach to it.
type Item struct {
	Category category.Category
	// SubcategoryIDs is nil when a parent was given (the reference leaves it unset).
	SubcategoryIDs    []int64
	SubcategoryList   []*Item
	NotificationLevel int
	HasChildren       bool
	SubcategoryCount  int
	// TopicIDs are the displayable topics, trimmed to num_featured_topics;
	// nil without include_topics.
	TopicIDs []int64
	// Stats are topics_day, topics_week, topics_month, topics_year and
	// topics_all_time with the visible children's counts added.
	Stats [5]int
}

// List is a built CategoryList.
type List struct {
	Categories []*Item
}

// Build is CategoryList.new without pagination (paginate_results? holds
// only for lazy-loaded categories or more than 1000 of them): ordered are
// the secured categories in order_categories order (the parent's children
// when one is given), all every category, featured the visible featured
// topic ids per category in rank order.
func Build(g *guardian.Guardian, o Options, ordered, all []category.Category, featured func(categoryIDs []int64) (map[int64][]int64, error)) (*List, error) {
	items := make([]*Item, 0, len(ordered))
	if max(1, o.Page) == 1 {
		for _, c := range ordered {
			items = append(items, &Item{Category: c})
		}
	}
	if o.ParentCategoryID == 0 {
		items = foldSubcategories(items, o.IncludeSubcategories)
	}
	l := &List{Categories: items}
	displayed := l.withDescendants()
	preloadUserFields(g, o, displayed, all)
	for _, it := range displayed {
		it.Stats = stats(g, it.Category, all)
	}
	if o.IncludeTopics {
		ids := make([]int64, len(displayed))
		for i, it := range displayed {
			ids[i] = it.Category.ID
		}
		byCategory, err := featured(ids)
		if err != nil {
			return nil, err
		}
		for _, it := range displayed {
			it.TopicIDs = byCategory[it.Category.ID]
		}
	}
	if !o.AllowUncategorized { // prune_empty
		l.Categories = slices.DeleteFunc(l.Categories, func(it *Item) bool { return it.Category.ID == o.UncategorizedID })
	}
	for _, it := range displayed { // trim_results
		if n := numFeatured(it.Category); len(it.TopicIDs) > n {
			it.TopicIDs = it.TopicIDs[:n]
		}
	}
	l.demoteMuted()
	return l, nil
}

// foldSubcategories is find_categories without a parent: every category
// records its children's ids, and children leave the top level (into their
// parent's subcategory_list with include_subcategories).
func foldSubcategories(items []*Item, includeSubcategories bool) []*Item {
	ids := map[int64][]int64{}
	lists := map[int64][]*Item{}
	for _, it := range items {
		if p := it.Category.ParentCategoryID; p != 0 {
			ids[p] = append(ids[p], it.Category.ID)
			if includeSubcategories {
				lists[p] = append(lists[p], it)
			}
		}
	}
	for _, it := range items {
		it.SubcategoryIDs = ids[it.Category.ID]
		if it.SubcategoryIDs == nil {
			it.SubcategoryIDs = []int64{}
		}
		it.SubcategoryList = lists[it.Category.ID]
	}
	return slices.DeleteFunc(items, func(it *Item) bool { return it.Category.ParentCategoryID != 0 })
}

// withDescendants is categories_with_descendants.
func (l *List) withDescendants() []*Item {
	var out []*Item
	var walk func([]*Item)
	walk = func(items []*Item) {
		for _, it := range items {
			out = append(out, it)
			walk(it.SubcategoryList)
		}
	}
	walk(l.Categories)
	return out
}

// preloadUserFields is Category.preload_user_fields! for an anonymous
// guardian: the notification level, has_children and subcategory_count
// over Category.secured.
func preloadUserFields(g *guardian.Guardian, o Options, items []*Item, all []category.Category) {
	children := map[int64]int{}
	for _, c := range all {
		if c.ParentCategoryID != 0 && g.CanSeeCategory(c) {
			children[c.ParentCategoryID]++
		}
	}
	for _, it := range items {
		level, ok := o.Levels[it.Category.ID]
		if !ok {
			level = o.DefaultLevel
		}
		it.NotificationLevel = level
		it.SubcategoryCount = children[it.Category.ID]
		it.HasChildren = it.SubcategoryCount > 0
	}
}

// stats is CategoryDetailedSerializer#count_with_subcategories for each
// stats column, topics_all_time counting topic_count.
func stats(g *guardian.Guardian, c category.Category, all []category.Category) [5]int {
	add := func(s *[5]int, c category.Category) {
		for i, p := range []*int{c.TopicsDay, c.TopicsWeek, c.TopicsMonth, c.TopicsYear} {
			if p != nil {
				s[i] += *p
			}
		}
		s[4] += c.TopicCount
	}
	var s [5]int
	add(&s, c)
	for _, sub := range all {
		if sub.ParentCategoryID == c.ID && g.CanSeeCategory(sub) {
			add(&s, sub)
		}
	}
	return s
}

func numFeatured(c category.Category) int {
	if c.NumFeaturedTopics == nil {
		return 0
	}
	return *c.NumFeaturedTopics
}

// demoteMuted moves muted categories to the end.
func (l *List) demoteMuted() {
	var kept, muted []*Item
	for _, it := range l.Categories {
		if it.NotificationLevel == LevelMuted {
			muted = append(muted, it)
		} else {
			kept = append(kept, it)
		}
	}
	l.Categories = append(kept, muted...)
}

// AnonymousLevels is CategoryUser.notification_levels_for(nil): the
// default categories regular, the default muted ones muted.
func AnonymousLevels(watching, tracking, watchingFirstPost, normal, muted []int64) map[int64]int {
	levels := map[int64]int{}
	for _, ids := range [][]int64{watching, tracking, watchingFirstPost, normal} {
		for _, id := range ids {
			levels[id] = LevelRegular
		}
	}
	for _, id := range muted {
		levels[id] = LevelMuted
	}
	return levels
}
