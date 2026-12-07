// Derived from Discourse app/serializers/suggested_topic_serializer.rb and app/serializers/concerns/topic_tags_mixin.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"context"

	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/user"
	"app/store/topics"
)

// Suggested is SuggestedTopicSerializer for each topic of a suggested list
// (TopicView#suggested_topics), with the posters loaded as TopicList does.
func Suggested(ctx context.Context, s *settings.Settings, avatar user.Context, baseURL string, rows []topics.ListTopic) ([]rbjson.Object, error) {
	locale := s.String("default_locale")
	l := &topicList{topics: rows}
	if err := l.load(ctx, locale); err != nil {
		return nil, err
	}
	x := &listContext{s: s, avatar: avatar, baseURL: baseURL, locale: locale}
	out := make([]rbjson.Object, len(rows))
	for i := range rows {
		t := &rows[i]
		o := listableJSON(x, t)
		if s.Bool("tagging_enabled") && t.Archetype != "private_message" { // can_see_tags?; tags are M6
			o = append(o, rbjson.Member{Key: "tags", Val: []any{}}, rbjson.Member{Key: "tags_descriptions", Val: rbjson.Object{}})
		}
		o = append(o, rbjson.Member{Key: "like_count", Val: t.LikeCount}, rbjson.Member{Key: "views", Val: t.Views},
			rbjson.Member{Key: "category_id", Val: nullable(t.CategoryID)})
		o = append(o, featuredLink(x, t)...)
		o = append(o, rbjson.Member{Key: "op_like_count", Val: nullable(t.OpLikeCount)})
		posters := make([]rbjson.Object, len(l.posters[i]))
		for j, p := range l.posters[i] {
			posters[j] = rbjson.Object{{Key: "extras", Val: nilIfEmpty(p.extras)}, {Key: "description", Val: p.description},
				{Key: "user", Val: userJSON(x, p.user, l.lookup)}}
		}
		out[i] = append(o, rbjson.Member{Key: "posters", Val: posters})
	}
	return out, nil
}
