// Derived from Discourse app/models/topic_posters_summary.rb, lib/user_lookup.rb, app/serializers/topic_poster_serializer.rb, app/serializers/poster_serializer.rb, app/serializers/basic_user_serializer.rb, app/serializers/concerns/user_primary_group_mixin.rb, app/serializers/concerns/user_flair_mixin.rb, app/serializers/primary_group_serializer.rb and app/serializers/flair_group_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"slices"
	"strings"

	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/user"
	"app/store/topics"
)

// poster is a TopicPoster: a user shown on a topic's row.
type poster struct {
	user         topics.Poster
	description  string
	extras       string // "" is nil
	primaryGroup *topics.Group
	flairGroup   *topics.Group
}

// translations is TopicPostersSummary.translations.
type translations struct{ original, mostRecent, frequent, recent, joiner string }

func posterTranslations(locale string) translations {
	t := func(k string) string { return i18n.T(locale, k, nil) }
	return translations{t("original_poster"), t("most_recent_poster"), t("frequent_poster"), t("recent_poster"),
		t("poster_description_joiner")}
}

// lookup is UserLookup over a page of topics.
type lookup struct {
	users  map[int64]topics.Poster
	groups map[int64]topics.Group
}

func (l lookup) user(id *int64) (topics.Poster, bool) {
	if id == nil {
		return topics.Poster{}, false
	}
	u, ok := l.users[*id]
	return u, ok
}

func (l lookup) group(id *int64) *topics.Group {
	if id == nil {
		return nil
	}
	if g, ok := l.groups[*id]; ok {
		return &g
	}
	return nil
}

// summaryIDs is TopicPostersSummary#user_ids: the creator, the last
// poster, then the featured users (nil ids kept, as in the reference).
func summaryIDs(t *topics.ListTopic) []*int64 {
	ids := []*int64{t.UserID, t.LastPostUserID}
	for _, id := range uniqueIDs(t.FeaturedUserIDs()) {
		ids = append(ids, &id)
	}
	return ids
}

func uniqueIDs(ids []int64) []int64 {
	var out []int64
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func sameID(a, b *int64) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

// postersSummary is TopicPostersSummary#summary.
func postersSummary(t *topics.ListTopic, l lookup, tr translations) []poster {
	ids := summaryIDs(t)
	var top []topics.Poster // top_posters: looked up, compact, uniq, first five
	for _, id := range ids {
		if u, ok := l.user(id); ok && !slices.ContainsFunc(top, func(p topics.Poster) bool { return p.ID == u.ID }) {
			top = append(top, u)
		}
	}
	top = top[:min(len(top), 5)]
	if !sameID(t.UserID, t.LastPostUserID) { // shuffle_last_poster_to_back_in
		top = slices.DeleteFunc(top, func(p topics.Poster) bool { return t.LastPostUserID != nil && p.ID == *t.LastPostUserID })
		if u, ok := l.user(t.LastPostUserID); ok {
			top = append(top, u)
		}
	}
	descriptions := describe(ids, t.RecentUserIDs(), tr)
	distinct := 0 // user_ids.uniq.size
	for i, id := range ids {
		if !slices.ContainsFunc(ids[:i], func(o *int64) bool { return sameID(o, id) }) {
			distinct++
		}
	}
	out := make([]poster, len(top))
	for i, u := range top {
		p := poster{user: u, description: strings.Join(descriptions[u.ID], tr.joiner),
			primaryGroup: l.group(u.PrimaryGroupID), flairGroup: l.group(u.FlairGroupID)}
		if t.LastPostUserID != nil && *t.LastPostUserID == u.ID {
			p.extras = "latest"
			if distinct == 1 {
				p.extras += " single"
			}
		}
		out[i] = p
	}
	return out
}

// describe is descriptions_by_id: the first id is the original poster,
// the second the most recent, the rest recent or frequent posters.
func describe(ids []*int64, recent []int64, tr translations) map[int64][]string {
	out := map[int64][]string{}
	for i, id := range ids {
		if id == nil {
			continue
		}
		switch {
		case i == 0:
			out[*id] = append(out[*id], tr.original)
		case i == 1:
			out[*id] = append(out[*id], tr.mostRecent)
		case slices.Contains(recent, *id):
			out[*id] = append(out[*id], tr.recent)
		default:
			out[*id] = append(out[*id], tr.frequent)
		}
	}
	return out
}

// posterJSON is TopicPosterSerializer with its associations as ids.
func posterJSON(p poster) rbjson.Object {
	o := rbjson.Object{{Key: "extras", Val: nilIfEmpty(p.extras)}, {Key: "description", Val: p.description},
		{Key: "user_id", Val: p.user.ID}}
	o = append(o, rbjson.Member{Key: "primary_group_id", Val: groupID(p.primaryGroup)})
	return append(o, rbjson.Member{Key: "flair_group_id", Val: groupID(p.flairGroup)})
}

func groupID(g *topics.Group) any {
	if g == nil {
		return nil
	}
	return g.ID
}

// userJSON is PosterSerializer (BasicUserSerializer with the primary
// group and flair mixins); status is never included in topic lists.
func userJSON(x *listContext, u topics.Poster, l lookup) rbjson.Object {
	o := rbjson.Object{{Key: "id", Val: u.ID}, {Key: "username", Val: u.Username}}
	if x.s.Bool("enable_names") {
		o = append(o, rbjson.Member{Key: "name", Val: nullable(u.Name)})
	}
	o = append(o, rbjson.Member{Key: "avatar_template", Val: user.AvatarTemplate(x.avatar,
		user.Avatar{ID: u.ID, Username: u.Username, UploadedAvatarID: u.UploadedAvatarID})})
	if g := l.group(u.FlairGroupID); g != nil {
		o = append(o, rbjson.Member{Key: "flair_name", Val: g.Name})
		if url := flairURL(g); url != "" {
			o = append(o, rbjson.Member{Key: "flair_url", Val: url})
		}
		if present(g.FlairBgColor) {
			o = append(o, rbjson.Member{Key: "flair_bg_color", Val: *g.FlairBgColor})
		}
		if present(g.FlairColor) {
			o = append(o, rbjson.Member{Key: "flair_color", Val: *g.FlairColor})
		}
	}
	if u.FlairGroupID != nil {
		o = append(o, rbjson.Member{Key: "flair_group_id", Val: *u.FlairGroupID})
	}
	if g := l.group(u.PrimaryGroupID); g != nil {
		o = append(o, rbjson.Member{Key: "primary_group_name", Val: g.Name})
	}
	if u.Admin {
		o = append(o, rbjson.Member{Key: "admin", Val: true})
	}
	if u.Moderator {
		o = append(o, rbjson.Member{Key: "moderator", Val: true})
	}
	return append(o, rbjson.Member{Key: "trust_level", Val: u.TrustLevel})
}

// flairURL is Group#flair_url: the icon, else the flair upload's URL.
func flairURL(g *topics.Group) string {
	if present(g.FlairIcon) {
		return strings.TrimSpace(*g.FlairIcon)
	}
	if g.FlairUploadURL != nil {
		return *g.FlairUploadURL
	}
	return ""
}

// groupJSON is PrimaryGroupSerializer, or FlairGroupSerializer with flair.
func groupJSON(g *topics.Group, flair bool) rbjson.Object {
	o := rbjson.Object{{Key: "id", Val: g.ID}, {Key: "name", Val: g.Name}}
	if flair {
		url := any(nil)
		if u := flairURL(g); u != "" {
			url = u
		}
		o = append(o, rbjson.Member{Key: "flair_url", Val: url}, rbjson.Member{Key: "flair_bg_color", Val: nullable(g.FlairBgColor)},
			rbjson.Member{Key: "flair_color", Val: nullable(g.FlairColor)})
	}
	return o
}

func present(s *string) bool { return s != nil && strings.TrimSpace(*s) != "" }

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullable[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
