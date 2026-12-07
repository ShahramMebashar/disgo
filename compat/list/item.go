// Derived from Discourse app/serializers/topic_list_item_serializer.rb, app/serializers/listable_topic_serializer.rb, app/serializers/basic_topic_serializer.rb, app/serializers/concerns/localized_fancy_topic_title_mixin.rb, app/serializers/concerns/topic_tags_mixin.rb, lib/pinned_check.rb and app/models/topic.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"

	"app/compat/layout"
	"app/compat/request"
	"app/domain/emoji"
	"app/domain/rbjson"
	"app/store/topics"
)

// fancyTitle is Topic#fancy_title: the stored fancy title, or the escaped
// title when title_fancy_entities is off. A topic whose fancy_title column
// is null gets the escaped title (Topic.fancy_title's typographer and its
// write-back are not ported; no fixture has one).
func fancyTitle(x *listContext, t *topics.ListTopic) string {
	if !x.s.Bool("title_fancy_entities") || t.FancyTitle == nil {
		return string(layout.Escape(t.Title))
	}
	return *t.FancyTitle
}

func slug(t *topics.ListTopic) string {
	if t.Slug == nil {
		return ""
	}
	return *t.Slug
}

// itemJSON is TopicListItemSerializer for an anonymous visitor: no
// user_data (unread, notification level, bookmarks and likes), no theme
// or plugin modifiers (thumbnails, is_hot, op likes), never a private
// message.
func itemJSON(x *listContext, t *topics.ListTopic, posters []poster) rbjson.Object {
	o := listableJSON(x, t)
	if x.s.Bool("tagging_enabled") && t.Archetype != "private_message" { // can_see_tags?
		// Tags are not loaded yet (M1 follow-up: tags, M6).
		o = append(o, rbjson.Member{Key: "tags", Val: []any{}}, rbjson.Member{Key: "tags_descriptions", Val: rbjson.Object{}})
	}
	o = append(o, rbjson.Member{Key: "views", Val: t.Views}, rbjson.Member{Key: "like_count", Val: t.LikeCount},
		rbjson.Member{Key: "has_summary", Val: t.HasSummary},
		rbjson.Member{Key: "last_poster_username", Val: lastPosterUsername(t, posters)},
		rbjson.Member{Key: "category_id", Val: nullable(t.CategoryID)},
		rbjson.Member{Key: "op_like_count", Val: nullable(t.OpLikeCount)},
		rbjson.Member{Key: "pinned_globally", Val: t.PinnedGlobally})
	o = append(o, featuredLink(x, t)...)
	ps := make([]rbjson.Object, len(posters))
	for i, p := range posters {
		ps[i] = posterJSON(p)
	}
	return append(o, rbjson.Member{Key: "posters", Val: ps})
}

// listableJSON is ListableTopicSerializer's attributes for an anonymous
// visitor: no user_data, no thumbnail sizes, no published read state.
func listableJSON(x *listContext, t *topics.ListTopic) rbjson.Object {
	o := rbjson.Object{}
	if ft := fancyTitle(x, t); ft != "" { // include_fancy_title?
		o = append(o, rbjson.Member{Key: "fancy_title", Val: ft})
	}
	o = append(o,
		rbjson.Member{Key: "id", Val: t.ID}, rbjson.Member{Key: "title", Val: t.Title},
		rbjson.Member{Key: "slug", Val: slug(t)}, rbjson.Member{Key: "posts_count", Val: t.PostsCount},
		rbjson.Member{Key: "reply_count", Val: t.ReplyCount}, rbjson.Member{Key: "highest_post_number", Val: t.HighestPostNumber},
		rbjson.Member{Key: "image_url", Val: imageURL(x, t)}, rbjson.Member{Key: "created_at", Val: rbjson.Time(t.CreatedAt)},
		rbjson.Member{Key: "last_posted_at", Val: timeOrNil(t.LastPostedAt)},
		rbjson.Member{Key: "bumped", Val: t.CreatedAt.Before(t.BumpedAt)}, rbjson.Member{Key: "bumped_at", Val: rbjson.Time(t.BumpedAt)},
		rbjson.Member{Key: "archetype", Val: t.Archetype}, rbjson.Member{Key: "unseen", Val: false},
		// PinnedCheck without a topic user: unpinned? is nil.
		rbjson.Member{Key: "pinned", Val: t.PinnedAt != nil}, rbjson.Member{Key: "unpinned", Val: nil})
	if t.PinnedAt != nil || x.s.Bool("always_include_topic_excerpts") {
		o = append(o, rbjson.Member{Key: "excerpt", Val: excerpt(t)})
	}
	o = append(o, rbjson.Member{Key: "visible", Val: t.Visible}, rbjson.Member{Key: "closed", Val: t.Closed},
		rbjson.Member{Key: "archived", Val: t.Archived})
	if t.Subtype != nil && *t.Subtype == "moderator_warning" { // include_is_warning?
		o = append(o, rbjson.Member{Key: "is_warning", Val: true})
	}
	o = append(o, rbjson.Member{Key: "bookmarked", Val: nil}, rbjson.Member{Key: "liked", Val: nil})
	if emoji.HasCode(t.Title) {
		o = append(o, rbjson.Member{Key: "unicode_title", Val: emoji.GsubToUnicode(t.Title, x.s.String("emoji_deny_list"))})
	}
	if t.VisibilityReasonID != nil {
		o = append(o, rbjson.Member{Key: "visibility_reason_id", Val: *t.VisibilityReasonID})
	}
	return o
}

// excerpt is ListableTopicSerializer#excerpt: nil when the first post is
// hidden.
func excerpt(t *topics.ListTopic) any {
	if t.Excerpt == nil || (*t.Excerpt != "" && t.FirstPostHidden) {
		return nil
	}
	return *t.Excerpt
}

// featuredLink is featured_link and featured_link_root_domain.
func featuredLink(x *listContext, t *topics.ListTopic) rbjson.Object {
	if !x.s.Bool("topic_featured_link_enabled") {
		return nil
	}
	o := rbjson.Object{{Key: "featured_link", Val: nullable(t.FeaturedLink)}}
	if t.FeaturedLink != nil && strings.TrimSpace(*t.FeaturedLink) != "" {
		o = append(o, rbjson.Member{Key: "featured_link_root_domain", Val: rootDomain(*t.FeaturedLink)})
	}
	return o
}

// lastPosterUsername is the username of the poster who posted last.
func lastPosterUsername(t *topics.ListTopic, posters []poster) any {
	for _, p := range posters {
		if t.LastPostUserID != nil && p.user.ID == *t.LastPostUserID {
			return p.user.Username
		}
	}
	return nil
}

// imageURL is Topic#image_url without the thumbnail job: the share
// thumbnail's or image upload's URL, made absolute (UrlHelper.cook_url
// for a local upload without a CDN; secure uploads are not modelled).
func imageURL(x *listContext, t *topics.ListTopic) any {
	if t.ImageURL == nil {
		return nil
	}
	return request.Absolute(x.baseURL, *t.ImageURL)
}

// rootDomain is featured_link_root_domain: the registrable domain of the
// link's host (MiniSuffix.domain).
func rootDomain(link string) any {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u.Hostname() == "" {
		return nil
	}
	d, err := publicsuffix.EffectiveTLDPlusOne(u.Hostname())
	if err != nil {
		return u.Hostname()
	}
	return d
}

func timeOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return rbjson.Time(*t)
}
