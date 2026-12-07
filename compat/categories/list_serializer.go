// Derived from Discourse app/serializers/category_list_serializer.rb and app/serializers/category_and_topic_lists_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package categories

import (
	"app/compat/list"
	"app/domain/categorylist"
	"app/domain/rbjson"
)

// categoryList is CategoryListSerializer for an anonymous visitor, who can
// create neither categories nor topics.
func (z *serializer) categoryList(l *categorylist.List) rbjson.Object {
	cats := make([]rbjson.Object, len(l.Categories))
	for i, it := range l.Categories {
		cats[i] = z.detailed(it)
	}
	return rbjson.Object{{Key: "can_create_category", Val: false}, {Key: "can_create_topic", Val: false},
		{Key: "categories", Val: cats}}
}

// listJSON is render_serialized(@category_list, CategoryListSerializer).
func (z *serializer) listJSON(l *categorylist.List) ([]byte, error) {
	return rbjson.Encode(rbjson.Object{{Key: "category_list", Val: z.categoryList(l)}}, false)
}

// andTopicsJSON is CategoryAndTopicListsSerializer, rendered without a root.
func (z *serializer) andTopicsJSON(l *categorylist.List, t *list.TopicList) ([]byte, error) {
	topicList, users, groups := t.Embedded()
	return rbjson.Encode(rbjson.Object{{Key: "category_list", Val: z.categoryList(l)}, {Key: "topic_list", Val: topicList},
		{Key: "users", Val: users}, {Key: "primary_groups", Val: groups}}, false)
}
