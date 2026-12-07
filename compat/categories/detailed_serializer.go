// Derived from Discourse app/serializers/category_detailed_serializer.rb, app/serializers/basic_category_serializer.rb and app/serializers/listable_topic_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package categories

import (
	compatcategory "app/compat/category"
	"app/compat/list"
	"app/domain/categorylist"
	"app/domain/rbjson"
	"app/store/topics"
)

// serializer is what the category list serializers read besides the list.
type serializer struct {
	category compatcategory.Context
	topics   *list.Serializer
	// featured are the listed featured topics by id, posters their last posters.
	featured map[int64]*topics.FeaturedTopic
	posters  map[int64]topics.Poster
}

// detailed is CategoryDetailedSerializer for an anonymous visitor.
func (z *serializer) detailed(it *categorylist.Item) rbjson.Object {
	c := it.Category
	o := compatcategory.Basic(z.category, c, compatcategory.UserFields{NotificationLevel: it.NotificationLevel,
		HasChildren: it.HasChildren, SubcategoryCount: it.SubcategoryCount})
	o = append(o, rbjson.Member{Key: "topics_day", Val: it.Stats[0]}, rbjson.Member{Key: "topics_week", Val: it.Stats[1]},
		rbjson.Member{Key: "topics_month", Val: it.Stats[2]}, rbjson.Member{Key: "topics_year", Val: it.Stats[3]},
		rbjson.Member{Key: "topics_all_time", Val: it.Stats[4]})
	if c.Uncategorized(z.category.Settings.Int("uncategorized_category_id")) {
		o = append(o, rbjson.Member{Key: "is_uncategorized", Val: true})
	}
	var subIDs any
	if it.SubcategoryIDs != nil {
		subIDs = it.SubcategoryIDs
	}
	o = append(o, rbjson.Member{Key: "subcategory_ids", Val: subIDs})
	o = append(o, compatcategory.Uploads(c)...)
	if ts := z.displayable(it.TopicIDs); len(ts) > 0 {
		o = append(o, rbjson.Member{Key: "topics", Val: ts})
	}
	if len(it.SubcategoryList) > 0 {
		subs := make([]rbjson.Object, len(it.SubcategoryList))
		for i, sub := range it.SubcategoryList {
			subs[i] = z.detailed(sub)
		}
		o = append(o, rbjson.Member{Key: "subcategory_list", Val: subs})
	}
	return o
}

// displayable is the displayable topics through ListableTopicSerializer,
// each with its last poster (include_last_poster).
func (z *serializer) displayable(ids []int64) []rbjson.Object {
	var out []rbjson.Object
	for _, id := range ids {
		t := z.featured[id]
		if t == nil {
			continue
		}
		o := z.topics.Listable(&t.ListTopic)
		var last any
		if t.LastPostUserID != nil {
			if u, ok := z.posters[*t.LastPostUserID]; ok {
				last = z.topics.BasicUser(u)
			}
		}
		out = append(out, append(o, rbjson.Member{Key: "last_poster", Val: last}))
	}
	return out
}
