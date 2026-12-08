// Derived from Discourse lib/topic_view.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package topics

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	compatposts "app/compat/posts"
	"app/compat/request"
	"app/domain/category"
	"app/domain/guardian"
	"app/domain/rbconv"
	"app/domain/topicview"
	"app/domain/user"
	"app/store/categories"
	"app/store/messagebus"
	store "app/store/posts"
	storetopics "app/store/topics"
)

// TopicView's errors (check_and_raise_exceptions).
var (
	errNotFound      = errors.New("topic not found")
	errNotLoggedIn   = errors.New("not logged in")
	errInvalidAccess = errors.New("invalid access")
)

var topicsIDBySlug = storetopics.IDBySlug

// viewOptions are TopicView's options.
type viewOptions struct {
	postNumber       string // show's params[:post_number]
	page             int64
	print            bool
	postIDs          []int64
	hasPostIDs       bool
	filterPostNumber string
	asc              bool
	skipLimit        bool
	filters          store.Filters
	includeSuggested bool
	// skipPosts only resolves and checks the topic.
	skipPosts bool
}

// topicView is a TopicView for an anonymous visitor.
type topicView struct {
	h        *handler
	ctx      context.Context
	opts     viewOptions
	topic    *storetopics.ViewTopic
	cats     *categories.Lists
	category *category.Category
	facts    guardian.TopicFacts

	messageBusLastID int64
	chunkSize        int
	postNumber       int
	page             int
	stream           []topicview.StreamPost
	unfiltered       []topicview.StreamPost
	posts            []store.Post
	includeSuggested bool

	// Filled by load.
	px           *compatposts.Context
	counts       []store.PostCount
	participants int
}

// loadView is TopicView.new(id, nil, opts): the topic, the visitor's
// right to see it, the stream and the page's posts. With errNotLoggedIn
// and errInvalidAccess the view holds only the topic.
func loadView(h *handler, idParam string, opts viewOptions) (*topicView, error) {
	ctx := h.r.Context()
	if !digits.MatchString(idParam) {
		return nil, errNotFound
	}
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id > math.MaxInt32 { // topics.id is an integer column: no such row
		return nil, errNotFound
	}
	t, err := storetopics.View(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errNotFound
	}
	v := &topicView{h: h, ctx: ctx, opts: opts, topic: t, includeSuggested: opts.includeSuggested}
	if v.cats, err = categories.ForLists(ctx); err != nil {
		return nil, err
	}
	if t.CategoryID != nil {
		v.category = v.cats.Full(*t.CategoryID)
	}
	v.facts = t.Facts(v.category)
	if v.facts.PrivateMessage && h.g.Anonymous() {
		return v, errNotLoggedIn
	}
	if !h.g.CanSeeTopic(v.facts) {
		return v, errInvalidAccess // the topic goes with InvalidAccess (ex.obj)
	}
	if opts.skipPosts {
		return v, nil
	}
	return v, v.loadStream()
}

func (v *topicView) loadStream() error {
	var err error
	if v.messageBusLastID, err = messagebus.LastID(v.ctx, "/topic/"+strconv.FormatInt(v.topic.ID, 10)); err != nil {
		return err
	}
	v.postNumber = postNumberOf(v.opts.postNumber)
	v.chunkSize = topicview.ChunkSize
	if v.opts.print {
		v.chunkSize = topicview.PrintChunkSize
	}
	if v.stream, err = store.Stream(v.ctx, &v.facts, v.h.g, v.opts.filters); err != nil {
		return err
	}
	unfiltered := v.stream
	if v.opts.filters.Any() {
		if unfiltered, err = store.Unfiltered(v.ctx, &v.facts, v.h.g); err != nil {
			return err
		}
	}
	v.unfiltered = unfiltered
	if v.opts.page > 1 {
		v.page = int(v.opts.page)
	} else {
		count := v.postNumber
		if !v.mega() {
			count = 0
			for _, p := range unfiltered {
				if p.PostNumber <= v.postNumber {
					count++
				}
			}
		}
		v.page = topicview.CalculatePage(count, v.chunkSize)
	}
	ids, desc, err := v.selectPosts()
	if err != nil {
		return err
	}
	rows, err := store.ByIDs(v.ctx, v.topic.ID, ids, v.h.g, desc)
	if err != nil {
		return err
	}
	for i := range rows { // filter_visible_posts in SQL, then each post again
		if rows[i].TopicID == v.topic.ID && v.h.g.CanSeeStreamPost(rows[i].Facts(&v.facts)) {
			v.posts = append(v.posts, rows[i])
		}
	}
	return nil
}

// selectPosts is filter_posts: the ids of the posts to load and whether
// they come latest first.
func (v *topicView) selectPosts() ([]int64, bool, error) {
	o := v.opts
	switch {
	case o.postNumber != "":
		so, err := store.SortOrder(v.ctx, v.topic.ID, int32Of(o.postNumber))
		return topicview.Near(v.stream, so, v.chunkSize), false, err
	case o.hasPostIDs:
		return o.postIDs, false, nil
	case o.filterPostNumber != "":
		so, err := store.SortOrder(v.ctx, v.topic.ID, int32Of(o.filterPostNumber))
		limit := v.chunkSize
		if o.skipLimit {
			limit = 0
		}
		return topicview.AfterSortOrder(v.stream, so, o.asc, limit), !o.asc, err
	}
	return topicview.Paged(v.stream, v.page, v.chunkSize), false, nil
}

func (v *topicView) mega() bool { return topicview.MegaTopic(v.topic.PostsCount) }

// highest is highest_post_number; 0 is nil.
func (v *topicView) highest() int { return topicview.HighestPostNumber(v.stream) }

// nextPage is next_page; 0 for none.
func (v *topicView) nextPage() int {
	last := 0
	if len(v.posts) > 0 {
		last = v.posts[len(v.posts)-1].PostNumber
	}
	return topicview.NextPage(v.page, last, v.highest())
}

// prevPage is prev_page; 0 for none.
func (v *topicView) prevPage() int { return topicview.PrevPage(v.page, len(v.posts)) }

func (v *topicView) slug() string {
	if v.topic.Slug == nil {
		return ""
	}
	return *v.topic.Slug
}

// relativeURL is Topic#relative_url.
func (v *topicView) relativeURL() string {
	u := "/t/"
	if s := v.slug(); s != "" {
		u += s + "/"
	}
	return u + strconv.FormatInt(v.topic.ID, 10)
}

// viewURL is TopicView#relative_url (print pages add /print).
func (v *topicView) viewURL() string {
	if v.opts.print {
		return v.relativeURL() + "/print"
	}
	return v.relativeURL()
}

// currentPagePath is current_page_path.
func (v *topicView) currentPagePath() string {
	if v.page > 1 {
		return v.viewURL() + "?page=" + strconv.Itoa(v.page)
	}
	return v.viewURL()
}

// pagePath is prev_page_path and next_page_path.
func (v *topicView) pagePath(page int) string {
	if page > 1 {
		return v.viewURL() + "?page=" + strconv.Itoa(page)
	}
	return v.viewURL()
}

// postNumberOf is params[:post_number].to_i, at least 1.
func postNumberOf(param string) int { return max(int32Of(param), 1) }

// int32Of is a parameter's to_i for an integer column: a larger number
// matches no row, as the column's maximum does.
func int32Of(param string) int { return int(min(rbconv.ToI(param), math.MaxInt32)) }

// singlePostRequest is single_post_request?.
func (v *topicView) singlePostRequest() bool { return v.postNumber != 1 }

// load looks up what the serializers read: the posts' users, groups and
// extras, and the participants.
func (v *topicView) load() error {
	sh, err := request.Snapshot(v.ctx)
	if err != nil {
		return err
	}
	s := sh.Settings()
	host := request.HostOf(v.h.base)
	if f := s.String("force_hostname"); f != "" {
		host = f
	}
	v.px = &compatposts.Context{S: s, G: v.h.g, Avatar: user.Context{Settings: s, Hostname: host},
		Locale: s.String("default_locale"), TopicView: true, IncludeRaw: v.h.r.URL.Query().Has("include_raw"),
		StaticDocTopicIDs: staticDocTopicIDs(s.Int("tos_topic_id"), s.Int("guidelines_topic_id"), s.Int("privacy_topic_id")),
		Now:               time.Now(),
		Topic: compatposts.Topic{ID: v.topic.ID, Slug: v.slug(), Title: v.topic.Title, CategoryID: v.topic.CategoryID,
			PostsCount: v.topic.PostsCount}}
	extra := []int64{}
	for _, id := range []*int64{v.topic.UserID, v.topic.LastPostUserID} {
		if id != nil {
			extra = append(extra, *id)
		}
	}
	if v.h.p.action == "show" && !v.mega() {
		if v.counts, err = store.CountsByUser(v.ctx, v.topic.ID, v.h.g); err != nil {
			return err
		}
		for _, c := range v.counts {
			extra = append(extra, c.UserID)
		}
	}
	if err := v.px.Load(v.ctx, v.posts, extra); err != nil {
		return err
	}
	return v.loadParticipantCount()
}

// loadParticipantCount is participant_count.
func (v *topicView) loadParticipantCount() error {
	if v.h.p.action != "show" {
		return nil
	}
	known := 0
	for _, c := range v.counts {
		if _, ok := v.px.User(&c.UserID); ok {
			known++
		}
	}
	if !v.mega() && known != topicview.MaxParticipants {
		v.participants = known
		return nil
	}
	if v.topic.PostsCount > topicview.MaxPostsCountParticipants {
		if v.topic.ParticipantCount != nil {
			v.participants = *v.topic.ParticipantCount
		}
		return nil
	}
	ids := topicview.IDs(v.stream)
	if v.opts.filters.ContainsGaps() {
		ids = topicview.IDs(v.unfiltered)
	}
	var err error
	v.participants, err = store.DistinctPosters(v.ctx, ids)
	return err
}

// staticDocTopicIDs is Discourse.static_doc_topic_ids.
func staticDocTopicIDs(ids ...int64) []int64 { return ids }
