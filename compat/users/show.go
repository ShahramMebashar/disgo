// Derived from Discourse app/controllers/users_controller.rb (show, show_card, assign_topic_post_count, track_visit_to_user_profile), app/models/user_profile_view.rb and app/views/users/show.html.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package users

import (
	"log/slog"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/layout"
	"app/compat/request"
	"app/domain/i18n"
	"app/domain/rbconv"
	"app/domain/rbjson"
	"app/domain/user"
	"app/store/pageview"
	"app/store/users"
)

// Show is users#show: /u/:username(.json) and the profile's tab pages
// (activity), which render the same page.
func Show(r *web.Request) *web.Response { return show(r, false) }

// Card is users#show_card: /u/:username/card.json.
func Card(r *web.Request) *web.Response { return show(r, true) }

func show(r *web.Request, card bool) *web.Response {
	route := "users/show"
	if card {
		route = "users/show_card"
	}
	h, err := newHandler(r, route)
	if err != nil {
		return web.Fail(err)
	}
	if card { // the card's ".json" is part of the path, not a format
		h.json = formatJSON(r)
	}
	if res := h.loginRequired(); res != nil {
		return res
	}
	if card && !h.json && !request.XHR(r) {
		return h.renderEmpty()
	}
	if !h.g.PublicCanSeeProfiles() { // ensure_public_can_see_profiles!
		return h.fail(failure{forbidden: true})
	}
	p, res := h.fetchUser(h.username(), card || h.s.Bool("show_inactive_accounts"))
	if res != nil {
		return res
	}
	root, err := h.showJSON(p, card)
	if err != nil {
		return web.Fail(err)
	}
	if h.json {
		res = h.respondJSON(root)
	} else {
		res = h.profilePage(p, []layout.PreloadEntry{{Key: "user_" + p.Username, JSON: encodePreload(root)}})
	}
	if !r.URL.Query().Has("skip_track_visit") { // !params[:skip_track_visit]: any value skips
		h.trackVisit(p)
	}
	return res
}

// showJSON picks show's serializer: InactiveUserSerializer, then
// HiddenProfileSerializer, then UserCardSerializer or UserSerializer.
func (h *handler) showJSON(p *users.Profile, card bool) (rbjson.Object, error) {
	switch {
	case !p.Active:
		return rbjson.Object{{Key: "user", Val: h.inactiveJSON(p, card)}}, nil
	case !h.g.CanSeeProfile(p.Facts()):
		return rbjson.Object{{Key: "user", Val: h.hiddenJSON(p, card)}}, nil
	}
	x, err := h.load(p, card)
	if err != nil {
		return nil, err
	}
	if x.topicPostCount, err = h.topicPostCount(p); err != nil {
		return nil, err
	}
	userBadges, roots := h.sideload(x.badges)
	root := append(rbjson.Object{{Key: "user_badges", Val: userBadges}}, roots...)
	if card {
		o := append(h.cardJSON(x), rbjson.Member{Key: "featured_user_badge_ids", Val: x.badges.ids()})
		return append(root, rbjson.Member{Key: "user", Val: o}), nil
	}
	return append(root, rbjson.Member{Key: "user", Val: h.userJSON(x)}), nil
}

// topicPostCount is assign_topic_post_count: {topic_id => count} of the
// user's visible posts in the include_post_count_for topic, when the
// visitor can see it; nil otherwise.
func (h *handler) topicPostCount(p *users.Profile) (rbjson.Object, error) {
	id := rbconv.ToI(h.r.URL.Query().Get("include_post_count_for"))
	if id == 0 || !rbconv.Int4(id) { // topics.id is an integer column: no such topic
		return nil, nil
	}
	ctx := h.r.Context()
	t, _, ok, err := pageview.Topic(ctx, id)
	if err != nil || !ok || !h.g.CanSeeTopic(t) {
		return nil, err
	}
	n, err := users.TopicPostCount(ctx, id, p.ID, h.g.VisiblePostTypes())
	return rbjson.Object{{Key: strconv.FormatInt(id, 10), Val: n}}, err
}

// withTopicPostCount appends topic_post_count to a hidden or inactive
// serializer when the card asks for it.
func (h *handler) withTopicPostCount(o rbjson.Object, p *users.Profile) rbjson.Object {
	tpc, err := h.topicPostCount(p)
	if err != nil {
		slog.ErrorContext(h.r.Context(), "users: topic post count", "error", err)
	}
	if tpc != nil {
		o = append(o, rbjson.Member{Key: "topic_post_count", Val: tpc})
	}
	return o
}

// trackVisit is track_visit_to_user_profile: UserProfileView.add, which the
// reference defers past the response. A failure is logged, never shown.
func (h *handler) trackVisit(p *users.Profile) {
	if p.ProfileID == nil {
		return
	}
	ttl := time.Duration(h.s.Int("user_profile_view_duration_hours")) * time.Hour
	if err := users.AddProfileView(h.r.Context(), *p.ProfileID, h.r.IP(), time.Now(), ttl); err != nil {
		slog.ErrorContext(h.r.Context(), "users: profile view", "error", err)
	}
}

// formatJSON is request.format.json? from the Accept header: an XHR's
// Accept counts even when it looks like a browser's.
func formatJSON(r *web.Request) bool {
	accept := r.Header.Get("Accept")
	if !request.XHR(r) || accept == "" {
		return request.AcceptsJSON(r)
	}
	first, _, _ := strings.Cut(accept, ",")
	first, _, _ = strings.Cut(first, ";")
	switch strings.TrimSpace(first) {
	case "application/json", "text/x-json", "application/jsonrequest":
		return true
	}
	return false
}

// encodePreload is MultiJson.dump(serializer) for store_preloaded.
func encodePreload(o rbjson.Object) string {
	b, _ := rbjson.Encode(o, true) // serializer output always encodes
	return string(b)
}

// profilePage is users/show.html.erb in the application layout.
func (h *handler) profilePage(p *users.Profile, preload []layout.PreloadEntry) *web.Response {
	sh, err := layout.Load(h.r)
	if err != nil {
		return web.Fail(err)
	}
	s := sh.Settings
	restrict := h.g.RestrictUserFields(p.Facts())
	avatar := sh.SmallAvatarURL(user.AvatarTemplate(user.Context{Settings: s, Hostname: sh.Hostname}, p.Avatar()))
	content := "<div class=\"user-crawler\">\n\t<img src='" + layout.Escape(avatar) + "' alt='" + layout.Escape(p.Username) +
		"' title='" + layout.Escape(p.Username) + "' />\n\t<h2 class='username'>" + layout.Escape(p.Username) + "</h2>\n</div>\n\n"
	if !restrict {
		bio := ""
		if b := user.BioProcessed(p.BioCooked, h.trusted(p)); b != nil {
			bio = *b
		}
		content += "<p>" + layout.HTML(bio) + "</p>\n" // cooked HTML
	}
	content += "\n\n"
	title := "  " + layout.Escape(i18n.T(sh.Locale, "js.user.profile", nil)) + " - " + layout.Escape(p.Username) +
		" - " + layout.Escape(s.String("title")) + "\n"
	meta := layout.CrawlableMeta{Title: p.Username, Image: avatar, ImageWidth: 45, ImageHeight: 45}
	if !restrict {
		meta.Description = user.BioSummary(p.BioCooked, h.trusted(p))
	}
	return sh.Respond(layout.Page{Route: h.route, Title: title, Head: "    " + sh.CrawlableMeta(meta) + "\n",
		Content: content, Preload: preload, Headers: h.noindex()})
}
