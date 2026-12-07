// Derived from Discourse app/serializers/topic_view_serializer.rb, app/serializers/post_stream_serializer_mixin.rb, app/serializers/suggested_topics_mixin.rb, app/serializers/concerns/topic_tags_mixin.rb, app/serializers/concerns/localized_fancy_topic_title_mixin.rb, app/serializers/topic_timer_serializer.rb, app/models/topic.rb (fancy_title, thumbnail_info, image_url, expandable_first_post?) and lib/topic_view.rb (actions_summary) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"

	"app/compat/layout"
	"app/compat/request"
	"app/domain/emoji"
	"app/domain/rbjson"
	"app/domain/topicview"
	storetopics "app/store/topics"
)

// postsJSON is PostStreamSerializerMixin#posts.
func (v *topicView) postsJSON() []rbjson.Object {
	out := make([]rbjson.Object, len(v.posts))
	for i := range v.posts {
		out[i] = v.px.JSON(&v.posts[i])
	}
	return out
}

// postStream is PostStreamSerializerMixin#post_stream with the stream.
func (v *topicView) postStream() rbjson.Object {
	o := rbjson.Object{{Key: "posts", Val: v.postsJSON()}}
	if v.mega() {
		var last any
		if len(v.stream) > 0 {
			last = v.stream[len(v.stream)-1].ID
		}
		return append(o, rbjson.Member{Key: "isMegaTopic", Val: true}, rbjson.Member{Key: "lastId", Val: last})
	}
	o = append(o, rbjson.Member{Key: "stream", Val: orEmpty(topicview.IDs(v.stream))})
	if gaps := v.gaps(); gaps != nil {
		o = append(o, rbjson.Member{Key: "gaps", Val: gaps})
	}
	return o
}

// gaps is GapSerializer of TopicView#gaps: for a filtered stream, the
// unfiltered posts hidden before each shown post and after the last.
func (v *topicView) gaps() rbjson.Object {
	if !v.opts.filters.ContainsGaps() || v.mega() {
		return nil
	}
	shown := topicview.IDs(v.stream)
	before, after := topicview.Gaps(shown, topicview.IDs(v.unfiltered))
	if len(before) == 0 && len(after) == 0 {
		return nil
	}
	b := rbjson.Object{}
	for _, g := range before {
		b = append(b, rbjson.Member{Key: itoa(g.ID), Val: g.IDs})
	}
	a := rbjson.Object{}
	for _, g := range after {
		a = append(a, rbjson.Member{Key: itoa(g.ID), Val: g.IDs})
	}
	return rbjson.Object{{Key: "before", Val: b}, {Key: "after", Val: a}}
}

func orEmpty(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}
	return ids
}

// timelineLookup is TimelineLookup.build of the stream.
func (v *topicView) timelineLookup() []any {
	lookup := topicview.TimelineLookup(v.stream)
	out := make([]any, len(lookup))
	for i, l := range lookup {
		out[i] = []any{l[0], l[1]}
	}
	return out
}

// tagsMembers are TopicTagsMixin's tags (not ported until M6: always none).
func (v *topicView) tagsMembers() rbjson.Object {
	if !v.px.S.Bool("tagging_enabled") || v.facts.PrivateMessage { // can_see_tags?
		return nil
	}
	return rbjson.Object{{Key: "tags", Val: []any{}}, {Key: "tags_descriptions", Val: rbjson.Object{}}}
}

// fancyTitle is Topic#fancy_title: the stored fancy title, or the escaped
// title when title_fancy_entities is off or none is stored.
func (v *topicView) fancyTitle() string {
	if !v.px.S.Bool("title_fancy_entities") || v.topic.FancyTitle == nil {
		return string(layout.Escape(v.topic.Title))
	}
	return *v.topic.FancyTitle
}

// json is TopicViewSerializer for an anonymous visitor.
func (v *topicView) json() (rbjson.Object, error) {
	s := v.px.S
	t := v.topic
	o := rbjson.Object{{Key: "post_stream", Val: v.postStream()}}
	if !v.mega() {
		o = append(o, rbjson.Member{Key: "timeline_lookup", Val: v.timelineLookup()})
	}
	sug, err := v.suggested()
	if err != nil {
		return nil, err
	}
	if sug != nil {
		o = append(o, rbjson.Member{Key: "suggested_topics", Val: sug})
	}
	o = append(o, v.tagsMembers()...)
	if ft := v.fancyTitle(); ft != "" {
		o = append(o, rbjson.Member{Key: "fancy_title", Val: ft})
	}
	o = append(o, rbjson.Member{Key: "id", Val: t.ID}, rbjson.Member{Key: "title", Val: t.Title},
		rbjson.Member{Key: "posts_count", Val: t.PostsCount}, rbjson.Member{Key: "created_at", Val: rbjson.Time(t.CreatedAt)},
		rbjson.Member{Key: "views", Val: t.Views}, rbjson.Member{Key: "reply_count", Val: t.ReplyCount},
		rbjson.Member{Key: "like_count", Val: t.LikeCount}, rbjson.Member{Key: "last_posted_at", Val: timeOrNil(t.LastPostedAt)},
		rbjson.Member{Key: "visible", Val: t.Visible}, rbjson.Member{Key: "closed", Val: t.Closed},
		rbjson.Member{Key: "archived", Val: t.Archived}, rbjson.Member{Key: "has_summary", Val: t.HasSummary},
		rbjson.Member{Key: "archetype", Val: t.Archetype}, rbjson.Member{Key: "slug", Val: v.slug()},
		rbjson.Member{Key: "category_id", Val: nullable(t.CategoryID)}, rbjson.Member{Key: "word_count", Val: nullable(t.WordCount)},
		rbjson.Member{Key: "deleted_at", Val: timeOrNil(t.DeletedAt)}, rbjson.Member{Key: "user_id", Val: nullable(t.UserID)})
	if s.Bool("topic_featured_link_enabled") {
		o = append(o, rbjson.Member{Key: "featured_link", Val: nullable(t.FeaturedLink)})
		if t.FeaturedLink != nil {
			o = append(o, rbjson.Member{Key: "featured_link_root_domain", Val: rootDomain(*t.FeaturedLink)})
		}
	}
	o = append(o, rbjson.Member{Key: "pinned_globally", Val: t.PinnedGlobally}, rbjson.Member{Key: "pinned_at", Val: timeOrNil(t.PinnedAt)},
		rbjson.Member{Key: "pinned_until", Val: timeOrNil(t.PinnedUntil)}, rbjson.Member{Key: "image_url", Val: v.imageURL()},
		rbjson.Member{Key: "slow_mode_seconds", Val: t.SlowModeSeconds})
	if t.ExternalID != nil && *t.ExternalID != "" {
		o = append(o, rbjson.Member{Key: "external_id", Val: *t.ExternalID})
	}
	if t.VisibilityReasonID != nil {
		o = append(o, rbjson.Member{Key: "visibility_reason_id", Val: *t.VisibilityReasonID})
	}
	rest, err := v.jsonRest()
	if err != nil {
		return nil, err
	}
	return append(o, rest...), nil
}

// jsonRest is TopicViewSerializer's own attributes and associations.
func (v *topicView) jsonRest() (rbjson.Object, error) {
	t := v.topic
	// draft, draft_key, draft_sequence (DraftSequence.current(nil) is nil);
	// unpinned and pinned are PinnedCheck without a topic user.
	o := rbjson.Object{{Key: "draft", Val: nil}, {Key: "draft_key", Val: "topic_" + itoa(t.ID)}, {Key: "draft_sequence", Val: nil},
		{Key: "unpinned", Val: nil}, {Key: "pinned", Val: t.PinnedAt != nil}}
	if h := v.highest(); h > 0 {
		o = append(o, rbjson.Member{Key: "current_post_number", Val: topicview.CurrentPostNumber(v.postNumber, h)},
			rbjson.Member{Key: "highest_post_number", Val: h})
	} else {
		o = append(o, rbjson.Member{Key: "highest_post_number", Val: nil})
	}
	actions, err := v.actionsSummary()
	if err != nil {
		return nil, err
	}
	o = append(o, rbjson.Member{Key: "deleted_by", Val: nil}, rbjson.Member{Key: "actions_summary", Val: actions})
	if v.expandableFirstPost() {
		o = append(o, rbjson.Member{Key: "expandable_first_post", Val: true})
	}
	o = append(o, rbjson.Member{Key: "chunk_size", Val: v.chunkSize}, rbjson.Member{Key: "bookmarked", Val: false})
	public, slowMode, err := storetopics.Timers(v.ctx, t.ID)
	if err != nil {
		return nil, err
	}
	o = append(o, rbjson.Member{Key: "topic_timer", Val: v.timer(public)})
	if emoji.HasCode(t.Title) {
		o = append(o, rbjson.Member{Key: "unicode_title", Val: emoji.GsubToUnicode(t.Title, v.px.S.String("emoji_deny_list"))})
	}
	o = append(o, rbjson.Member{Key: "message_bus_last_id", Val: v.messageBusLastID},
		rbjson.Member{Key: "participant_count", Val: v.participants}, rbjson.Member{Key: "show_read_indicator", Val: false})
	thumbs, err := v.thumbnails()
	if err != nil {
		return nil, err
	}
	var until any
	if slowMode != nil {
		until = rbjson.Time(slowMode.ExecuteAt)
	}
	o = append(o, rbjson.Member{Key: "thumbnails", Val: thumbs}, rbjson.Member{Key: "slow_mode_enabled_until", Val: until})
	details, err := v.details()
	if err != nil {
		return nil, err
	}
	return append(o, rbjson.Member{Key: "details", Val: details}, rbjson.Member{Key: "bookmarks", Val: []any{}}), nil
}

// actionsSummary is TopicView#actions_summary: the topic flag types,
// none acted on (post_can_act? is false for an anonymous visitor); empty
// without posts.
func (v *topicView) actionsSummary() ([]rbjson.Object, error) {
	out := []rbjson.Object{}
	if len(v.posts) == 0 {
		return out, nil
	}
	ids, err := storetopics.FlagTypeIDs(v.ctx)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		out = append(out, rbjson.Object{{Key: "id", Val: id}, {Key: "count", Val: 0}, {Key: "hidden", Val: false},
			{Key: "can_act", Val: false}})
	}
	return out, nil
}

// expandableFirstPost is Topic#expandable_first_post?.
func (v *topicView) expandableFirstPost() bool {
	if !v.topic.Embedded {
		return false
	}
	if v.topic.EmbedTruncated == nil {
		return v.px.S.Bool("embed_truncate")
	}
	return *v.topic.EmbedTruncated
}

// timer is TopicTimerSerializer of public_topic_timer; a publish timer to
// a category the visitor cannot see is nil.
func (v *topicView) timer(t *storetopics.Timer) any {
	if t == nil {
		return nil
	}
	if t.StatusType == 3 { // publishing_to_category?
		if t.CategoryID == nil {
			return nil
		}
		c := v.cats.Full(*t.CategoryID)
		if c == nil || !v.h.g.CanSeeCategory(*c) {
			return nil
		}
	}
	return rbjson.Object{{Key: "id", Val: t.ID}, {Key: "execute_at", Val: rbjson.Time(t.ExecuteAt)},
		{Key: "duration_minutes", Val: nullable(t.DurationMinutes)}, {Key: "based_on_last_post", Val: t.BasedOnLastPost},
		{Key: "status_type", Val: storetopics.TimerTypes[t.StatusType]}, {Key: "category_id", Val: nullable(t.CategoryID)}}
}

// imageURL is Topic#image_url: the share thumbnail or the image upload,
// made absolute.
func (v *topicView) imageURL() any {
	if v.topic.ImageURL == nil {
		return nil
	}
	return request.Absolute(v.h.base, *v.topic.ImageURL)
}

// thumbnails is Topic#thumbnail_info with the extra theme sizes none.
func (v *topicView) thumbnails() (any, error) {
	t := v.topic
	if t.ImageUploadID == nil || t.ImageUploadURL == nil || t.ImageWidth == nil || t.ImageHeight == nil {
		return nil, nil
	}
	if t.ImageFilesize != nil && *t.ImageFilesize >= v.px.S.Int("max_image_size_kb")*1024 {
		return nil, nil
	}
	infos := []thumbInfo{{nil, nil, *t.ImageWidth, *t.ImageHeight, *t.ImageWidth * *t.ImageHeight, *t.ImageUploadURL}}
	thumbs, err := storetopics.Thumbnails(v.ctx, *t.ImageUploadID)
	if err != nil {
		return nil, err
	}
	infos = append(infos, thumbInfos(thumbs)...)
	slices.SortStableFunc(infos, func(a, b thumbInfo) int { return b.area - a.area })
	out := make([]rbjson.Object, len(infos))
	for i, in := range infos {
		out[i] = rbjson.Object{{Key: "max_width", Val: in.maxW}, {Key: "max_height", Val: in.maxH}, {Key: "width", Val: in.w},
			{Key: "height", Val: in.h}, {Key: "url", Val: request.Absolute(v.h.base, in.url)}}
	}
	return out, nil
}

// thumbInfo is one entry of thumbnail_info.
type thumbInfo struct {
	maxW, maxH, w, h any
	area             int
	url              string
}

// thumbInfos are the thumbnails of Topic.thumbnail_sizes (1024x1024) with
// an optimized image.
func thumbInfos(thumbs []storetopics.Thumbnail) []thumbInfo {
	var out []thumbInfo
	for _, th := range thumbs {
		if th.MaxWidth == nil || th.MaxHeight == nil || *th.MaxWidth != 1024 || *th.MaxHeight != 1024 || th.URL == nil {
			continue
		}
		w, h := 0, 0
		if th.Width != nil {
			w = *th.Width
		}
		if th.Height != nil {
			h = *th.Height
		}
		out = append(out, thumbInfo{*th.MaxWidth, *th.MaxHeight, nullable(th.Width), nullable(th.Height), w * h, *th.URL})
	}
	return out
}

// rootDomain is featured_link_root_domain (MiniSuffix.domain).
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

func nullable[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func timeOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return rbjson.Time(*t)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
