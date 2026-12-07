// Derived from Discourse lib/topic_query.rb (list_suggested_for, random_suggested, remove_muted), app/services/random_topic_selector.rb and lib/suggested_topics_builder.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"slices"
	"strconv"
	"strings"

	"app/compat/list"
	"app/domain/category"
	"app/domain/rbjson"
	"app/domain/topicquery"
	"app/domain/topicview"
	"app/domain/user"
	storetopics "app/store/topics"
)

// suggested is TopicView#suggested_topics serialized: nil when the view
// does not include them or the topic is a message.
func (v *topicView) suggested() ([]rbjson.Object, error) {
	if !v.includeSuggested || v.facts.PrivateMessage {
		return nil, nil
	}
	s := v.px.S
	categoryTopicIDs := v.categoryTopicIDs()
	b := topicview.NewSuggestedBuilder(v.topic.ID, v.topic.CategoryID, categoryTopicIDs, int(s.Int("suggested_topics")),
		s.Bool("limit_suggested_to_category"))
	var rows []storetopics.ListTopic
	if !b.Full() { // include_random
		var err error
		if rows, err = v.randomSuggested(b.Left(), b.Excluded(), categoryTopicIDs); err != nil {
			return nil, err
		}
		rows = v.discoverable(rows)
		cands := make([]topicview.Candidate, len(rows))
		for i := range rows {
			cands[i] = topicview.Candidate{ID: rows[i].ID, CategoryID: rows[i].CategoryID, Visible: rows[i].Visible}
		}
		b.Add(cands)
	}
	var picked []storetopics.ListTopic
	for _, c := range b.Results() {
		for i := range rows {
			if rows[i].ID == c.ID {
				picked = append(picked, rows[i])
				break
			}
		}
	}
	if picked == nil {
		return []rbjson.Object{}, nil
	}
	return list.Suggested(v.ctx, s, user.Context{Settings: s, Hostname: v.px.Avatar.Hostname}, v.h.base, picked)
}

// discoverable drops any row the guardian would not list. The SQL already
// secures the rows; the pool comes from the system guardian, so a gap in
// it must not leak a restricted topic.
func (v *topicView) discoverable(rows []storetopics.ListTopic) []storetopics.ListTopic {
	out := rows[:0]
	for i := range rows {
		var c *category.Category
		if rows[i].CategoryID != nil {
			c = v.cats.Full(*rows[i].CategoryID)
		}
		if v.h.g.CanDiscoverTopic(rows[i].Facts(c)) {
			out = append(out, rows[i])
		}
	}
	return out
}

// categoryTopicIDs is Category.topic_ids.
func (v *topicView) categoryTopicIDs() []int64 {
	var ids []int64
	for _, c := range v.cats.Categories() {
		if c.TopicID != nil {
			ids = append(ids, *c.TopicID)
		}
	}
	return ids
}

// randomSuggested is TopicQuery#random_suggested for an anonymous visitor.
func (v *topicView) randomSuggested(count int, excluded, categoryTopicIDs []int64) ([]storetopics.ListTopic, error) {
	s := v.px.S
	limit := s.Bool("limit_suggested_to_category")
	except := slices.Clone(excluded)
	if limit {
		if v.topic.CategoryID != nil {
			except = append(except, *v.topic.CategoryID) // Category.where(id:).pluck(:id), as the reference does
		}
	} else {
		except = append(except, categoryTopicIDs...)
	}
	max := topicview.RandomOverselect(count)
	var ids []int64
	if !limit {
		global, err := storetopics.RandomTopicIDs(v.ctx, max, "", func() ([]int64, error) { return v.backfill(nil) })
		if err != nil {
			return nil, err
		}
		ids = global
	}
	key, cat := "", v.topic.CategoryID
	if cat != nil {
		key = strconv.FormatInt(*cat, 10)
	}
	inCategory, err := storetopics.RandomTopicIDs(v.ctx, max, key, func() ([]int64, error) { return v.backfill(cat) })
	if err != nil {
		return nil, err
	}
	for _, id := range inCategory {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	q := v.listQuery(nil, false)
	q.PerPage, q.TopicIDs = count, ids
	if ids == nil {
		q.TopicIDs = []int64{}
	}
	return storetopics.RandomSuggested(v.ctx, q, except, v.topic.CategoryID)
}

// backfill is RandomTopicSelector.backfill's pool: the anonymous latest
// list, or a category's with the system guardian.
func (v *topicView) backfill(categoryID *int64) ([]int64, error) {
	s := v.px.S
	q := v.listQuery(categoryID, categoryID != nil)
	q.NoDefinitions = true
	var except []int64
	if categoryID != nil {
		if c := v.cats.Full(*categoryID); c != nil && c.TopicID != nil {
			except = append(except, *c.TopicID)
		}
	}
	return storetopics.RandomBackfill(v.ctx, q, int(s.Int("suggested_topics_max_days_old")), except)
}

// listQuery is default_results with remove_muted for the anonymous
// visitor (system: the system guardian, which sees every category), in
// the category when given.
func (v *topicView) listQuery(categoryID *int64, system bool) storetopics.ListQuery {
	s := v.px.S
	q := storetopics.ListQuery{Visible: true, ShowDefinitions: s.Bool("show_category_definitions_in_topic_lists"),
		AnyCategory: system}
	if !system {
		q.AllowedCategoryIDs = v.h.g.AllowedCategoryIDs(v.cats.Categories())
	}
	if categoryID != nil {
		q.CategoryID = *categoryID
		q.CategoryIDs = v.subcategoryIDs(*categoryID)
		q.NoSubcategories = s.Bool("limit_suggested_to_category")
	}
	if s.Bool("mute_all_categories_by_default") {
		for _, name := range []string{"default_categories_watching", "default_categories_tracking",
			"default_categories_watching_first_post", "default_categories_normal"} {
			for _, id := range strings.Split(s.String(name), "|") {
				if id != "" {
					q.OnlyCategoryIDs = append(q.OnlyCategoryIDs, topicquery.ToI(id))
				}
			}
		}
		if q.CategoryID != 0 && !slices.Contains(q.OnlyCategoryIDs, q.CategoryID) {
			q.OnlyCategoryIDs = append(q.OnlyCategoryIDs, q.CategoryID)
		}
	} else {
		for _, id := range strings.Split(s.String("default_categories_muted"), "|") {
			if n := topicquery.ToI(id); id != "" && n != q.CategoryID {
				q.MutedCategoryIDs = append(q.MutedCategoryIDs, n)
			}
		}
	}
	return q
}

// subcategoryIDs is Category.subcategory_ids.
func (v *topicView) subcategoryIDs(id int64) []int64 {
	ids := []int64{id}
	level := []int64{id}
	for depth := 1; depth < int(v.px.S.Int("max_category_nesting")) && len(level) > 0; depth++ {
		var next []int64
		for _, c := range v.cats.All {
			if slices.Contains(level, c.ParentCategoryID) && c.ParentCategoryID != 0 && !slices.Contains(ids, c.ID) {
				next = append(next, c.ID)
			}
		}
		ids, level = append(ids, next...), next
	}
	return ids
}
