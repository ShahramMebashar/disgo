// Derived from Discourse app/controllers/user_actions_controller.rb (index, ensure_user_actions_visible!), app/serializers/user_action_serializer.rb and app/serializers/post_item_excerpt.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package users

import (
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"

	"app/compat/request"
	"app/domain/excerpt"
	"app/domain/guardian"
	"app/domain/rbjson"
	"app/domain/slug"
	"app/domain/user"
	"app/store/users"
)

// excerptLength is PostItemExcerpt's excerpt length.
const excerptLength = 300

// UserActions is user_actions#index: a user's activity stream.
func UserActions(r *web.Request) *web.Response {
	h, err := newHandler(r, "user_actions/index")
	if err != nil {
		return web.Fail(err)
	}
	if res := h.loginRequired(); res != nil {
		return res
	}
	if !h.json && !request.XHR(r) { // check_xhr
		return h.renderEmpty()
	}
	q := r.URL.Query()
	username := q.Get("username")
	if strings.TrimSpace(username) == "" { // user_actions_params.require(:username)
		return h.parameterMissing("username")
	}
	p, res := h.fetchUser(username, false) // include_inactive needs a current user
	if res != nil {
		return res
	}
	offset, limit := user.StreamPage(q.Get("offset"), q.Get("limit"), q.Has("limit"))
	types := user.ActionTypes(q.Get("filter"))
	// ensure_user_actions_visible!
	if !h.g.CanSeeProfile(p.Facts()) || !h.g.CanSeeUserActions(p.Facts(), types) {
		return h.notFound()
	}
	if len(types) == 0 && !h.g.CanSeeUserActions(p.Facts(), guardian.PrivateActionTypes()) {
		types = user.PublicActionTypes()
	}
	stream, err := users.Stream(r.Context(), h.g, users.StreamOptions{UserID: p.ID, ActionTypes: types,
		ActingUsername: q.Get("acting_username"), Offset: offset, Limit: limit, EnableMentions: h.s.Bool("enable_mentions")})
	if err != nil {
		return web.Fail(err)
	}
	list := make([]rbjson.Object, len(stream))
	for i := range stream {
		list[i] = h.userActionJSON(&stream[i])
	}
	// categories are sideloaded only when categories load lazily, which
	// anonymous visitors never do (can_lazy_load_categories?).
	return h.respondJSON(rbjson.Object{{Key: "user_actions", Val: list}})
}

// userActionJSON is UserActionSerializer for an anonymous visitor.
func (h *handler) userActionJSON(a *users.Action) rbjson.Object {
	names := h.s.Bool("enable_names")
	cooked := ""
	if a.Cooked != nil {
		cooked = *a.Cooked
	}
	o := rbjson.Object{{Key: "excerpt", Val: excerpt.Of(cooked, excerptLength, excerpt.Options{KeepEmojiImages: true})}}
	if utf8.RuneCountInString(cooked) > excerptLength {
		o = append(o, rbjson.Member{Key: "truncated", Val: true})
	}
	// User.avatar_template (the class method: no system logo).
	o = append(o, rbjson.Member{Key: "action_type", Val: a.ActionType}, rbjson.Member{Key: "created_at", Val: rbjson.Time(a.CreatedAt)},
		rbjson.Member{Key: "avatar_template", Val: user.AvatarTemplate(h.avatar, user.Avatar{Username: a.Username, UploadedAvatarID: a.UploadedAvatarID})})
	if present(a.ActingUsername) {
		o = append(o, rbjson.Member{Key: "acting_avatar_template",
			Val: user.AvatarTemplate(h.avatar, user.Avatar{Username: *a.ActingUsername, UploadedAvatarID: a.ActingUploadedAvatarID})})
	}
	if present(a.Title) {
		o = append(o, rbjson.Member{Key: "slug", Val: slug.For(*a.Title, "topic")})
	}
	o = append(o, rbjson.Member{Key: "topic_id", Val: a.TopicID}, rbjson.Member{Key: "target_user_id", Val: a.TargetUserID})
	if names {
		o = append(o, rbjson.Member{Key: "target_name", Val: nullable(a.TargetName)})
	}
	o = append(o, rbjson.Member{Key: "target_username", Val: a.TargetUsername}, rbjson.Member{Key: "post_number", Val: a.PostNumber},
		rbjson.Member{Key: "post_id", Val: nullable(a.PostID)})
	if a.ActionType == 5 { // UserAction::REPLY
		o = append(o, rbjson.Member{Key: "reply_to_post_number", Val: nullable(a.ReplyToPostNumber)})
	}
	o = append(o, rbjson.Member{Key: "username", Val: a.Username})
	if names {
		o = append(o, rbjson.Member{Key: "name", Val: nullable(a.Name)})
	}
	o = append(o, rbjson.Member{Key: "user_id", Val: a.UserID}, rbjson.Member{Key: "acting_username", Val: nullable(a.ActingUsername)})
	if names {
		o = append(o, rbjson.Member{Key: "acting_name", Val: nullable(a.ActingName)})
	}
	o = append(o, rbjson.Member{Key: "acting_user_id", Val: a.ActingUserID}, rbjson.Member{Key: "title", Val: nullable(a.Title)},
		rbjson.Member{Key: "deleted", Val: a.Deleted}, rbjson.Member{Key: "hidden", Val: nullable(a.Hidden)},
		rbjson.Member{Key: "post_type", Val: nullable(a.PostType)}, rbjson.Member{Key: "action_code", Val: nullable(a.ActionCode)})
	if present(a.ActionCodeWho) {
		o = append(o, rbjson.Member{Key: "action_code_who", Val: *a.ActionCodeWho})
	}
	if present(a.ActionCodePath) {
		o = append(o, rbjson.Member{Key: "action_code_path", Val: *a.ActionCodePath})
	}
	if a.ActionType == 11 { // UserAction::EDIT
		o = append(o, rbjson.Member{Key: "edit_reason", Val: nullable(a.EditReason)})
	}
	return append(o, rbjson.Member{Key: "category_id", Val: nullable(a.CategoryID)},
		rbjson.Member{Key: "closed", Val: a.TopicClosed}, rbjson.Member{Key: "archived", Val: a.TopicArchived})
}
