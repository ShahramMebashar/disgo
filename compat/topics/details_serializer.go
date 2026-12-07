// Derived from Discourse app/serializers/topic_view_details_serializer.rb, app/serializers/topic_post_count_serializer.rb, app/serializers/topic_link_serializer.rb and app/serializers/basic_user_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"strings"

	compatposts "app/compat/posts"
	"app/domain/rbjson"
	store "app/store/posts"
)

// details is TopicViewDetailsSerializer for an anonymous visitor: no
// can_* but can_edit, regular notification level, no message recipients.
func (v *topicView) details() (rbjson.Object, error) {
	o := rbjson.Object{{Key: "can_edit", Val: false}, {Key: "notification_level", Val: 1}}
	if len(v.counts) > 0 { // include_participants?
		o = append(o, rbjson.Member{Key: "participants", Val: v.participantsJSON()})
	}
	o = append(o, rbjson.Member{Key: "created_by", Val: v.basicUser(v.topic.UserID)},
		rbjson.Member{Key: "last_poster", Val: v.basicUser(v.topic.LastPostUserID)})
	links, err := store.TopicMap(v.ctx, v.topic.ID, v.h.g)
	if err != nil {
		return nil, err
	}
	if len(links) > 0 {
		out := make([]rbjson.Object, len(links))
		for i, l := range links {
			out[i] = v.linkJSON(l)
		}
		o = append(o, rbjson.Member{Key: "links", Val: out})
	}
	return o, nil
}

func (v *topicView) basicUser(id *int64) any {
	u, ok := v.px.User(id)
	if !ok {
		return nil
	}
	return v.px.BasicUser(u)
}

// participantsJSON is TopicPostCountSerializer of the participants that
// still exist, in post count order.
func (v *topicView) participantsJSON() []rbjson.Object {
	out := []rbjson.Object{}
	for _, c := range v.counts {
		u, ok := v.px.User(&c.UserID)
		if !ok {
			continue
		}
		o := v.px.BasicUser(u)
		var primary any
		if u.PrimaryGroupID != nil {
			if g := v.px.Group(u.PrimaryGroupID); g != nil {
				primary = g.Name
			}
		}
		var name, url, color, bg any
		if g := v.px.Group(u.FlairGroupID); g != nil {
			name, color, bg = g.Name, nullable(g.FlairColor), nullable(g.FlairBgColor)
			if f := compatposts.FlairURL(g); f != "" {
				url = f
			}
		}
		o = append(o, rbjson.Member{Key: "post_count", Val: c.Count}, rbjson.Member{Key: "primary_group_name", Val: primary},
			rbjson.Member{Key: "flair_name", Val: name}, rbjson.Member{Key: "flair_url", Val: url},
			rbjson.Member{Key: "flair_color", Val: color}, rbjson.Member{Key: "flair_bg_color", Val: bg},
			rbjson.Member{Key: "flair_group_id", Val: nullable(u.FlairGroupID)})
		if u.Admin {
			o = append(o, rbjson.Member{Key: "admin", Val: true})
		}
		if u.Moderator {
			o = append(o, rbjson.Member{Key: "moderator", Val: true})
		}
		out = append(out, append(o, rbjson.Member{Key: "trust_level", Val: u.TrustLevel}))
	}
	return out
}

// linkJSON is TopicLinkSerializer.
func (v *topicView) linkJSON(l store.MapLink) rbjson.Object {
	u := l.URL
	if l.Internal && v.px.S.Bool("force_https") && strings.HasPrefix(u, "http://") {
		u = "https://" + strings.TrimPrefix(u, "http://")
	}
	attachment := strings.HasPrefix(l.URL, "/uploads/") || strings.HasPrefix(l.URL, v.h.base+"/uploads/")
	o := rbjson.Object{{Key: "url", Val: u}, {Key: "title", Val: nullable(l.Title)}, {Key: "internal", Val: l.Internal},
		{Key: "attachment", Val: attachment}, {Key: "reflection", Val: l.Reflection}, {Key: "clicks", Val: l.Clicks}}
	if l.UserID != nil {
		o = append(o, rbjson.Member{Key: "user_id", Val: *l.UserID})
	}
	return append(o, rbjson.Member{Key: "domain", Val: l.Domain}, rbjson.Member{Key: "root_domain", Val: rootDomain("http://" + l.Domain)})
}
