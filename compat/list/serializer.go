// Derived from Discourse app/serializers/topic_list_serializer.rb and app/models/topic_list.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"context"

	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/user"
	"app/store/topics"
)

// listContext is what the list serializers read besides the list.
type listContext struct {
	s       *settings.Settings
	avatar  user.Context
	baseURL string
	locale  string
}

// topicList is a TopicList: one page of topics with what was looked up
// for them.
type topicList struct {
	filter    string
	forPeriod string
	perPage   int
	// categoryID is TopicList#category's id: the list's category, 0 for none.
	categoryID    int64
	moreTopicsURL string
	prevTopicsURL string
	topics        []topics.ListTopic
	lookup        lookup
	posters       [][]poster
}

// load is TopicList#load_topics for an anonymous visitor after Extras:
// the posters and their groups (UserLookup), in two batched queries.
func (l *topicList) load(ctx context.Context, locale string) error {
	var ids []int64
	for i := range l.topics {
		for _, id := range summaryIDs(&l.topics[i]) {
			if id != nil {
				ids = append(ids, *id)
			}
		}
	}
	users, err := topics.Posters(ctx, uniqueIDs(ids))
	if err != nil {
		return err
	}
	var groupIDs []int64
	for _, u := range users {
		for _, id := range []*int64{u.PrimaryGroupID, u.FlairGroupID} {
			if id != nil {
				groupIDs = append(groupIDs, *id)
			}
		}
	}
	groups, err := topics.Groups(ctx, uniqueIDs(groupIDs))
	if err != nil {
		return err
	}
	l.lookup = lookup{users: users, groups: groups}
	tr := posterTranslations(locale)
	l.posters = make([][]poster, len(l.topics))
	for i := range l.topics {
		l.posters[i] = postersSummary(&l.topics[i], l.lookup, tr)
	}
	return nil
}

// rendered is a serialized topic list and the posters' users and groups,
// in the order they first appear.
type rendered struct {
	topicList             rbjson.Object
	users, primary, flair []rbjson.Object
}

// render is TopicListSerializer's topic_list for an anonymous visitor,
// with the posters' users and groups.
func (l *topicList) render(x *listContext) rendered {
	var r rendered
	seenUser, seenPrimary, seenFlair := map[int64]bool{}, map[int64]bool{}, map[int64]bool{}
	items := make([]rbjson.Object, len(l.topics))
	for i := range l.topics {
		for _, p := range l.posters[i] {
			if !seenUser[p.user.ID] {
				seenUser[p.user.ID] = true
				r.users = append(r.users, userJSON(x, p.user, l.lookup))
			}
			if g := p.primaryGroup; g != nil && !seenPrimary[g.ID] {
				seenPrimary[g.ID] = true
				r.primary = append(r.primary, groupJSON(g, false))
			}
			if g := p.flairGroup; g != nil && !seenFlair[g.ID] {
				seenFlair[g.ID] = true
				r.flair = append(r.flair, groupJSON(g, true))
			}
		}
		items[i] = itemJSON(x, &l.topics[i], l.posters[i])
	}
	tl := rbjson.Object{{Key: "can_create_topic", Val: false}, {Key: "filter", Val: l.filter}}
	if l.moreTopicsURL != "" && len(l.topics) == l.perPage {
		tl = append(tl, rbjson.Member{Key: "more_topics_url", Val: l.moreTopicsURL})
	}
	if l.forPeriod != "" {
		tl = append(tl, rbjson.Member{Key: "for_period", Val: l.forPeriod})
	}
	tl = append(tl, rbjson.Member{Key: "per_page", Val: l.perPage})
	if x.s.Bool("tagging_enabled") { // Tag.include_tags?; top tags are not loaded yet (M6)
		tl = append(tl, rbjson.Member{Key: "top_tags", Val: []any{}})
	}
	r.topicList = append(tl, rbjson.Member{Key: "topics", Val: items})
	return r
}

// JSON is TopicListSerializer for an anonymous visitor, with the posters'
// users and groups embedded in the root.
func (l *topicList) JSON(x *listContext) ([]byte, error) {
	r := l.render(x)
	// The embedded roots appear once a topic poster has been serialized.
	root := rbjson.Object{}
	if r.users != nil {
		root = append(root, rbjson.Member{Key: "users", Val: r.users}, rbjson.Member{Key: "primary_groups", Val: orEmpty(r.primary)},
			rbjson.Member{Key: "flair_groups", Val: orEmpty(r.flair)})
	}
	return rbjson.Encode(append(root, rbjson.Member{Key: "topic_list", Val: r.topicList}), false)
}

func orEmpty(o []rbjson.Object) []rbjson.Object {
	if o == nil {
		return []rbjson.Object{}
	}
	return o
}
