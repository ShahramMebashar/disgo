// Derived from Discourse app/serializers/topic_view_posts_serializer.rb and app/controllers/topics_controller.rb (render_json_dump) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"go.laravel.com/web"

	"app/compat/layout"
	"app/compat/request"
	"app/domain/rbjson"
)

// respondPosts is topics#posts' TopicViewPostsSerializer: the posts
// without the stream, the suggested topics when asked for, and the id.
func (h *handler) respondPosts(v *topicView) *web.Response {
	o := rbjson.Object{{Key: "post_stream", Val: rbjson.Object{{Key: "posts", Val: v.postsJSON()}}}}
	sug, err := v.suggested()
	if err != nil {
		return web.Fail(err)
	}
	if sug != nil {
		o = append(o, rbjson.Member{Key: "suggested_topics", Val: sug})
	}
	return h.jsonResponse(append(o, rbjson.Member{Key: "id", Val: v.topic.ID}))
}

// respondJSON is show's JSON branch.
func (h *handler) respondJSON(v *topicView) *web.Response {
	o, err := v.json()
	if err != nil {
		return web.Fail(err)
	}
	res := h.jsonResponse(o)
	for _, hd := range v.noindexHeader() {
		res = res.WithHeader(hd[0], hd[1])
	}
	return res
}

// jsonResponse is render_json_dump.
func (h *handler) jsonResponse(v any) *web.Response {
	if m, ok := v.(map[string]any); ok { // {post_ids: [...]}
		ids, _ := m["post_ids"].([]int64)
		v = rbjson.Object{{Key: "post_ids", Val: orEmpty(ids)}}
	}
	body, err := rbjson.Encode(v, true)
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(string(body))
	for _, hd := range layout.DefaultHeaders(h.routeName()) {
		res = res.WithHeader(hd[0], hd[1])
	}
	res = res.WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	return request.Finish(res, h.s)
}

// noindexHeader is add_topic_noindex_header: an unlisted topic tells
// search engines not to index it.
func (v *topicView) noindexHeader() [][2]string {
	if v.topic.Visible {
		return nil
	}
	value := "noindex, nofollow"
	if v.px.S.Bool("allow_index_in_robots_txt") {
		value = "noindex"
	}
	return [][2]string{{"X-Robots-Tag", value}}
}
