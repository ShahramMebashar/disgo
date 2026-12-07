// Derived from Discourse app/controllers/users_controller.rb (summary, summary_cache_key), app/models/user_summary.rb and app/serializers/user_summary_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package users

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/web"

	"app/compat/anoncache"
	compatposts "app/compat/posts"
	"app/compat/request"
	"app/domain/category"
	"app/domain/guardian"
	"app/domain/rbjson"
	"app/domain/user"
	storeposts "app/store/posts"
	"app/store/topics"
	"app/store/users"
)

// summaryTTL is the summary JSON cache's expires_in.
const summaryTTL = time.Hour

// maxSummaryBadges is UserSummary::MAX_BADGES.
const maxSummaryBadges = 6

// Summary is users#summary: the profile page in HTML, the cached
// UserSummarySerializer JSON, or 404 when the profile is hidden.
func Summary(r *web.Request) *web.Response {
	h, err := newHandler(r, "users/summary")
	if err != nil {
		return web.Fail(err)
	}
	if res := h.loginRequired(); res != nil {
		return res
	}
	if !h.g.PublicCanSeeProfiles() { // ensure_public_can_see_profiles!
		return h.fail(failure{forbidden: true})
	}
	// include_inactive needs a current user; anonymous visitors never get one.
	p, res := h.fetchUser(h.username(), false)
	if res != nil {
		return res
	}
	if !h.g.CanSeeProfile(p.Facts()) {
		return h.notFound()
	}
	if !h.json && !request.XHR(r) {
		return h.profilePage(p, nil)
	}
	key := h.summaryCacheKey(p)
	body, err := cache.Remember(r.Context(), key, summaryTTL, func(ctx context.Context) (string, error) {
		o, err := h.summaryJSON(ctx, p)
		if err != nil {
			return "", err
		}
		b, err := rbjson.Encode(o, true) // MultiJson.dump of the serializer
		return string(b), err
	})
	if err != nil {
		return web.Fail(err)
	}
	return h.jsonBody(body, 200)
}

// summaryCacheKey is summary_cache_key: the user, the visitor (the
// guardian's current user), the locale and whether content is translated.
func (h *handler) summaryCacheKey(p *users.Profile) string {
	return strings.Join([]string{"user_summary", strconv.FormatInt(p.ID, 10), strconv.FormatInt(h.g.CurrentUserID(), 10),
		h.s.String("default_locale"), strconv.FormatBool(anoncache.AutomaticallyTranslate(h.r))}, ":")
}

// summaryJSON is UserSummarySerializer with its root: the topics the
// summary names, the badges' sideloads, then user_summary.
func (h *handler) summaryJSON(ctx context.Context, p *users.Profile) (rbjson.Object, error) {
	topicList, err := users.SummaryTopics(ctx, h.g, p.ID)
	if err != nil {
		return nil, err
	}
	replies, err := users.SummaryReplies(ctx, h.g, p.ID)
	if err != nil {
		return nil, err
	}
	links, err := users.SummaryLinks(ctx, h.g, p.ID)
	if err != nil {
		return nil, err
	}
	sideloaded := &topicSideload{seen: map[int64]bool{}}
	topicIDs := make([]int64, len(topicList))
	for i := range topicList {
		topicIDs[i] = topicList[i].ID
		sideloaded.add(h, &topicList[i])
	}
	replyJSON := make([]rbjson.Object, len(replies))
	for i := range replies {
		r := &replies[i]
		sideloaded.add(h, &r.Topic)
		replyJSON[i] = rbjson.Object{{Key: "post_number", Val: r.PostNumber}, {Key: "like_count", Val: r.LikeCount},
			{Key: "created_at", Val: rbjson.Time(r.CreatedAt)}, {Key: "topic_id", Val: r.Topic.ID}}
	}
	linkJSON := make([]rbjson.Object, len(links))
	for i := range links {
		l := &links[i]
		sideloaded.add(h, &l.SummaryTopic)
		linkJSON[i] = rbjson.Object{{Key: "url", Val: l.URL}, {Key: "title", Val: nullable(l.Title)},
			{Key: "clicks", Val: l.Clicks}, {Key: "post_number", Val: l.PostNumber}, {Key: "topic_id", Val: l.ID}}
	}
	people, err := h.summaryPeople(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	cats, err := users.TopCategories(ctx, h.g, p.ID)
	if err != nil {
		return nil, err
	}
	stats := h.summaryStats(p)
	stats = append(stats, rbjson.Member{Key: "topic_ids", Val: topicIDs}, rbjson.Member{Key: "replies", Val: replyJSON},
		rbjson.Member{Key: "links", Val: linkJSON})
	stats = append(stats, people...)
	root := rbjson.Object{{Key: "topics", Val: sideloaded.list}}
	if h.s.Bool("enable_badges") {
		badges, err := h.loadBadgeSet(p.ID, maxSummaryBadges, false)
		if err != nil {
			return nil, err
		}
		userBadges, roots := h.sideload(badges)
		root = append(root, roots...)
		stats = append(stats, rbjson.Member{Key: "badges", Val: userBadges})
	}
	stats = append(stats, rbjson.Member{Key: "top_categories", Val: topCategoriesJSON(cats)})
	return append(root, rbjson.Member{Key: "user_summary", Val: stats}), nil
}

// summaryStats are the user_stat attributes (can_see_summary_stats? is
// always true) and the two can_see flags.
func (h *handler) summaryStats(p *users.Profile) rbjson.Object {
	return rbjson.Object{{Key: "likes_given", Val: p.LikesGiven}, {Key: "likes_received", Val: p.LikesReceived},
		{Key: "topics_entered", Val: p.TopicsEntered}, {Key: "posts_read_count", Val: p.PostsReadCount},
		{Key: "days_visited", Val: p.DaysVisited}, {Key: "topic_count", Val: p.TopicCount},
		{Key: "post_count", Val: p.PostCount}, {Key: "time_read", Val: p.TimeRead},
		{Key: "recent_time_read", Val: p.RecentTimeRead}, {Key: "can_see_summary_stats", Val: true},
		{Key: "can_see_user_actions", Val: h.g.CanSeeUserActions(p.Facts(), nil)}}
}

// topicSideload is the summary's topics root: each topic once, in the
// order the summary names them (AMS merge_association).
type topicSideload struct {
	list []rbjson.Object
	seen map[int64]bool
}

func (s *topicSideload) add(h *handler, t *users.SummaryTopic) {
	if s.seen[t.ID] {
		return
	}
	s.seen[t.ID] = true
	s.list = append(s.list, append(h.basicTopic(t), rbjson.Member{Key: "category_id", Val: nullable(t.CategoryID)},
		rbjson.Member{Key: "like_count", Val: t.LikeCount}, rbjson.Member{Key: "created_at", Val: rbjson.Time(t.CreatedAt)}))
}

// summaryPeople are most_liked_by_users, most_liked_users and
// most_replied_to_users, their users looked up together.
func (h *handler) summaryPeople(ctx context.Context, userID int64) (rbjson.Object, error) {
	keys := []string{"most_liked_by_users", "most_liked_users", "most_replied_to_users"}
	loads := []func(context.Context, *guardian.Guardian, int64) ([]users.UserCount, error){
		users.MostLikedBy, users.MostLiked, users.MostRepliedTo}
	counts := make([][]users.UserCount, len(loads))
	var ids []int64
	for i, load := range loads {
		var err error
		if counts[i], err = load(ctx, h.g, userID); err != nil {
			return nil, err
		}
		for _, c := range counts[i] {
			ids = append(ids, c.UserID)
		}
	}
	people, err := storeposts.Users(ctx, ids)
	if err != nil {
		return nil, err
	}
	var groupIDs []int64
	for _, u := range people {
		for _, id := range []*int64{u.PrimaryGroupID, u.FlairGroupID} {
			if id != nil {
				groupIDs = append(groupIDs, *id)
			}
		}
	}
	groups, err := topics.Groups(ctx, groupIDs)
	if err != nil {
		return nil, err
	}
	out := make(rbjson.Object, len(keys))
	for i, key := range keys {
		out[i] = rbjson.Member{Key: key, Val: h.userCounts(counts[i], people, groups)}
	}
	return out, nil
}

// userCounts is UserSummary#user_counts with UserWithCountSerializer: the
// users found (UserLookup), most counted first (a stable sort).
func (h *handler) userCounts(counts []users.UserCount, people map[int64]storeposts.User, groups map[int64]topics.Group) []rbjson.Object {
	var found []users.UserCount
	for _, c := range counts {
		if _, ok := people[c.UserID]; ok {
			found = append(found, c)
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Count > found[j].Count })
	out := make([]rbjson.Object, len(found))
	for i, c := range found {
		out[i] = h.userWithCount(people[c.UserID], c.Count, groups)
	}
	return out
}

// userWithCount is UserSummarySerializer::UserWithCountSerializer.
func (h *handler) userWithCount(u storeposts.User, count int, groups map[int64]topics.Group) rbjson.Object {
	o := rbjson.Object{{Key: "id", Val: u.ID}, {Key: "username", Val: u.Username}}
	if h.s.Bool("enable_names") {
		o = append(o, rbjson.Member{Key: "name", Val: nullable(u.Name)})
	}
	// User.avatar_template (the class method: no system logo).
	avatar := user.AvatarTemplate(h.avatar, user.Avatar{Username: u.Username, UploadedAvatarID: u.UploadedAvatarID})
	o = append(o, rbjson.Member{Key: "count", Val: count}, rbjson.Member{Key: "avatar_template", Val: avatar},
		rbjson.Member{Key: "admin", Val: u.Admin}, rbjson.Member{Key: "moderator", Val: u.Moderator},
		rbjson.Member{Key: "trust_level", Val: u.TrustLevel})
	var name, url, bg, color, primary any
	if u.FlairGroupID != nil {
		if g, ok := groups[*u.FlairGroupID]; ok {
			name, bg, color = g.Name, nullable(g.FlairBgColor), nullable(g.FlairColor)
			if f := compatposts.FlairURL(&g); f != "" {
				url = f
			}
		}
	}
	if u.PrimaryGroupID != nil {
		if g, ok := groups[*u.PrimaryGroupID]; ok {
			primary = g.Name
		}
	}
	return append(o, rbjson.Member{Key: "flair_name", Val: name}, rbjson.Member{Key: "flair_url", Val: url},
		rbjson.Member{Key: "flair_bg_color", Val: bg}, rbjson.Member{Key: "flair_color", Val: color},
		rbjson.Member{Key: "primary_group_name", Val: primary})
}

// topCategoriesJSON is top_categories with CategoryWithCountsSerializer:
// sorted (stably) by the user's posts and topics in each.
func topCategoriesJSON(cats []users.TopCategory) []rbjson.Object {
	sort.SliceStable(cats, func(i, j int) bool {
		return cats[i].PostCount+cats[i].TopicCount > cats[j].PostCount+cats[j].TopicCount
	})
	out := make([]rbjson.Object, len(cats))
	for i, c := range cats {
		out[i] = rbjson.Object{{Key: "topic_count", Val: c.TopicCount}, {Key: "post_count", Val: c.PostCount},
			{Key: "id", Val: c.ID}, {Key: "name", Val: c.Name}, {Key: "color", Val: c.Color},
			{Key: "text_color", Val: c.TextColor}, {Key: "style_type", Val: category.StyleTypes[c.StyleType]},
			{Key: "icon", Val: nullable(c.Icon)}, {Key: "emoji", Val: nullable(c.Emoji)}, {Key: "slug", Val: c.Slug},
			{Key: "read_restricted", Val: c.ReadRestricted}, {Key: "parent_category_id", Val: nullable(c.ParentCategoryID)}}
	}
	return out
}
