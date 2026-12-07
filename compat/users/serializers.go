// Derived from Discourse app/serializers/basic_user_serializer.rb, app/serializers/user_card_serializer.rb, app/serializers/user_serializer.rb, app/serializers/basic_group_serializer.rb, app/models/user.rb (user_fields, featured_user_badges) and app/models/user_field.rb (cast_value) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package users

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"app/compat/layout"
	compatposts "app/compat/posts"
	"app/domain/excerpt"
	"app/domain/guardian"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/settings"
	"app/domain/user"
	storeposts "app/store/posts"
	"app/store/topics"
	"app/store/users"
)

// profile is a user with everything its serializers read.
type profile struct {
	p              *users.Profile
	groups         map[int64]topics.Group // primary and flair groups
	customFields   [][2]string
	userFields     []users.UserField
	suspendReason  *string
	silenceReason  *string
	topicPostCount rbjson.Object
	featuredTopic  *users.SummaryTopic
	badges         *badgeSet
	invitedBy      *users.BasicUser
	publicGroups   []users.Group
}

// load reads what UserCardSerializer (and UserSerializer unless card)
// reads besides the users row.
func (h *handler) load(p *users.Profile, card bool) (*profile, error) {
	ctx := h.r.Context()
	x := &profile{p: p}
	var err error
	ids := []int64{}
	for _, id := range []*int64{p.PrimaryGroupID, p.FlairGroupID} {
		if id != nil {
			ids = append(ids, *id)
		}
	}
	if x.groups, err = topics.Groups(ctx, ids); err != nil {
		return nil, err
	}
	if fields := compatposts.PublicUserFields(h.s); len(fields) > 0 {
		cf, err := storeposts.UserCustomFields(ctx, []int64{p.ID}, fields)
		if err != nil {
			return nil, err
		}
		x.customFields = cf[p.ID]
	}
	if h.includeProfileDetails(p) {
		if x.userFields, err = users.PublicUserFields(ctx, p.ID); err != nil {
			return nil, err
		}
	}
	if err := x.loadPenalties(ctx, h); err != nil {
		return nil, err
	}
	if p.FeaturedTopicID != nil {
		if x.featuredTopic, err = users.TopicByID(ctx, *p.FeaturedTopicID); err != nil {
			return nil, err
		}
	}
	if x.badges, err = h.loadBadges(p); err != nil {
		return nil, err
	}
	if card {
		return x, nil
	}
	if x.invitedBy, err = users.InvitedBy(ctx, p.ID); err != nil {
		return nil, err
	}
	x.publicGroups, err = users.PublicGroups(ctx, p.ID)
	return x, err
}

func (x *profile) loadPenalties(ctx context.Context, h *handler) error {
	var err error
	if x.p.Suspended(h.now) && h.g.CanSeeSuspensionReason() {
		if x.suspendReason, err = users.SuspendReason(ctx, x.p.ID); err != nil {
			return err
		}
	}
	if x.p.Silenced(h.now) && h.g.CanSeeSilencingReason() {
		x.silenceReason, err = users.SilenceReason(ctx, x.p.ID)
	}
	return err
}

// includeProfileDetails is UserCardSerializer#include_profile_details?.
func (h *handler) includeProfileDetails(p *users.Profile) bool {
	return h.g.PublicCanSeeProfiles() && !h.g.RestrictUserFields(p.Facts())
}

// trusted is has_trust_level?(TrustLevel[1]) && !suspended?: a bio keeps
// its links.
func (h *handler) trusted(p *users.Profile) bool {
	return (p.Admin || p.Moderator || p.Staged || p.TrustLevel >= guardian.TrustLevelBasic) && !p.Suspended(h.now)
}

// basicUser is BasicUser for the request.
func (h *handler) basicUser(id int64, username string, name *string, uploadedAvatarID *int64) rbjson.Object {
	return BasicUser(h.avatar, id, username, name, uploadedAvatarID)
}

// BasicUser is BasicUserSerializer's attributes (user status is not
// ported: it needs enable_user_status and a status, which no fixture has).
func BasicUser(x user.Context, id int64, username string, name *string, uploadedAvatarID *int64) rbjson.Object {
	o := rbjson.Object{{Key: "id", Val: id}, {Key: "username", Val: username}}
	if x.Settings.Bool("enable_names") {
		o = append(o, rbjson.Member{Key: "name", Val: nullable(name)})
	}
	return append(o, rbjson.Member{Key: "avatar_template",
		Val: user.AvatarTemplate(x, user.Avatar{ID: id, Username: username, UploadedAvatarID: uploadedAvatarID})})
}

func (h *handler) basicProfile(p *users.Profile) rbjson.Object {
	return h.basicUser(p.ID, p.Username, p.Name, p.UploadedAvatarID)
}

// cardJSON is UserCardSerializer's attributes for an anonymous visitor (no
// email, no staff or private attributes).
func (h *handler) cardJSON(x *profile) rbjson.Object {
	p := x.p
	o := h.basicProfile(p)
	o = append(o,
		rbjson.Member{Key: "last_posted_at", Val: timeOrNil(p.LastPostedAt)},
		rbjson.Member{Key: "last_seen_at", Val: timeOrNil(p.LastSeenAt)},
		rbjson.Member{Key: "created_at", Val: rbjson.Time(p.CreatedAt)},
		rbjson.Member{Key: "ignored", Val: false}, rbjson.Member{Key: "muted", Val: false},
		rbjson.Member{Key: "can_ignore_user", Val: false}, rbjson.Member{Key: "can_mute_user", Val: false},
		rbjson.Member{Key: "can_send_private_messages", Val: false},
		rbjson.Member{Key: "can_send_private_message_to_user", Val: false},
		rbjson.Member{Key: "trust_level", Val: p.TrustLevel}, rbjson.Member{Key: "moderator", Val: p.Moderator},
		rbjson.Member{Key: "admin", Val: p.Admin}, rbjson.Member{Key: "title", Val: nullable(p.Title)})
	o = append(o, x.penalties(h)...)
	o = append(o, rbjson.Member{Key: "badge_count", Val: x.stat(p.DistinctBadgeCount)})
	if h.includeProfileDetails(p) && len(x.userFields) > 0 {
		o = append(o, rbjson.Member{Key: "user_fields", Val: userFieldsJSON(x.userFields)})
	}
	o = append(o, rbjson.Member{Key: "custom_fields", Val: compatposts.CustomFieldsJSON(x.customFields)})
	if x.topicPostCount != nil {
		o = append(o, rbjson.Member{Key: "topic_post_count", Val: x.topicPostCount})
	}
	o = append(o, rbjson.Member{Key: "time_read", Val: x.stat(p.TimeRead)},
		rbjson.Member{Key: "recent_time_read", Val: p.RecentTimeRead})
	o = append(o, x.groupAttributes()...)
	if x.featuredTopic != nil && x.featuredTopic.Discoverable(h.g) {
		o = append(o, rbjson.Member{Key: "featured_topic", Val: h.basicTopic(x.featuredTopic)})
	}
	if h.s.Bool("display_local_time_in_user_card") {
		o = append(o, rbjson.Member{Key: "timezone", Val: nullable(p.Timezone)})
	}
	return append(o, x.untrusted(h)...)
}

// penalties are suspend_reason, suspended_till, silence_reason and
// silenced_till.
func (x *profile) penalties(h *handler) rbjson.Object {
	var o rbjson.Object
	p := x.p
	if p.Suspended(h.now) {
		if r := penaltyReason(x.suspendReason); r != nil {
			o = append(o, rbjson.Member{Key: "suspend_reason", Val: *r})
		}
		if !p.AnonymousUserMasterUser {
			o = append(o, rbjson.Member{Key: "suspended_till", Val: rbjson.Time(*p.SuspendedTill)})
		}
	}
	if p.Silenced(h.now) {
		if r := penaltyReason(x.silenceReason); r != nil {
			o = append(o, rbjson.Member{Key: "silence_reason", Val: *r})
		}
		if !p.AnonymousUserMasterUser {
			o = append(o, rbjson.Member{Key: "silenced_till", Val: rbjson.Time(*p.SilencedTill)})
		}
	}
	return o
}

var textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// penaltyReason is User#suspend_reason: the logged reason's first line
// (newlines become <br>), as text. sanitize_staff_reason's few allowed tags
// are not kept: a reason with markup comes out escaped.
func penaltyReason(details *string) *string {
	if !present(details) {
		return nil
	}
	first, _, _ := strings.Cut(*details, "\n")
	first = textEscaper.Replace(first)
	return &first
}

// stat is a user_stat&.<column>: nil without a user_stats row.
func (x *profile) stat(v int) any {
	if !x.p.HasStats {
		return nil
	}
	return v
}

// groupAttributes are primary_group_id, primary_group_name and the flair
// attributes.
func (x *profile) groupAttributes() rbjson.Object {
	p := x.p
	var primaryName any
	if p.PrimaryGroupID != nil {
		if g, ok := x.groups[*p.PrimaryGroupID]; ok {
			primaryName = g.Name
		}
	}
	var name, url, bg, color any
	if p.FlairGroupID != nil {
		if g, ok := x.groups[*p.FlairGroupID]; ok {
			name, bg, color = g.Name, nullable(g.FlairBgColor), nullable(g.FlairColor)
			if f := compatposts.FlairURL(&g); f != "" {
				url = f
			}
		}
	}
	return rbjson.Object{{Key: "primary_group_id", Val: nullable(p.PrimaryGroupID)}, {Key: "primary_group_name", Val: primaryName},
		{Key: "flair_group_id", Val: nullable(p.FlairGroupID)}, {Key: "flair_name", Val: name}, {Key: "flair_url", Val: url},
		{Key: "flair_bg_color", Val: bg}, {Key: "flair_color", Val: color}}
}

// untrusted are the untrusted_attributes: shown when profile details are
// and the value is present.
func (x *profile) untrusted(h *handler) rbjson.Object {
	p := x.p
	if !h.includeProfileDetails(p) {
		return nil
	}
	var o rbjson.Object
	add := func(key string, v *string) {
		if present(v) {
			o = append(o, rbjson.Member{Key: key, Val: *v})
		}
	}
	add("bio_excerpt", user.BioExcerpt(p.BioCooked, h.trusted(p)))
	add("website", p.Website)
	if p.Website != nil {
		if name := user.WebsiteName(*p.Website); name != "" {
			o = append(o, rbjson.Member{Key: "website_name", Val: name})
		}
	}
	add("location", p.Location)
	add("card_background_upload_url", p.CardBackgroundURL)
	return o
}

// userJSON is UserSerializer for an anonymous visitor: the card, the
// profile attributes and the invited_by and groups associations.
func (h *handler) userJSON(x *profile) rbjson.Object {
	p := x.p
	o := h.cardJSON(x)
	if h.includeProfileDetails(p) {
		if present(p.BioRaw) {
			o = append(o, rbjson.Member{Key: "bio_raw", Val: *p.BioRaw})
		}
		if b := user.BioProcessed(p.BioCooked, h.trusted(p)); present(b) {
			o = append(o, rbjson.Member{Key: "bio_cooked", Val: *b})
		}
	}
	o = append(o,
		rbjson.Member{Key: "can_edit", Val: false}, rbjson.Member{Key: "can_edit_avatar", Val: false},
		rbjson.Member{Key: "can_upload_avatar", Val: false}, rbjson.Member{Key: "can_edit_username", Val: false},
		rbjson.Member{Key: "can_edit_email", Val: false}, rbjson.Member{Key: "can_edit_name", Val: false},
		rbjson.Member{Key: "uploaded_avatar_id", Val: nullable(p.UploadedAvatarID)},
		rbjson.Member{Key: "pending_count", Val: 0}, rbjson.Member{Key: "profile_view_count", Val: p.Views},
		rbjson.Member{Key: "available_profile_flag_ids", Val: []int64{}},
		rbjson.Member{Key: "can_report_profile_by_email", Val: false},
		rbjson.Member{Key: "can_submit_profile_dsa_notice", Val: false})
	if h.includeProfileDetails(p) && present(p.ProfileBackgroundURL) {
		o = append(o, rbjson.Member{Key: "profile_background_upload_url", Val: *p.ProfileBackgroundURL})
	}
	o = append(o, rbjson.Member{Key: "can_upload_profile_header", Val: false},
		rbjson.Member{Key: "can_upload_user_card_background", Val: false},
		rbjson.Member{Key: "featured_user_badge_ids", Val: x.badges.ids()})
	var invitedBy any
	if b := x.invitedBy; b != nil {
		invitedBy = h.basicUser(b.ID, b.Username, b.Name, b.UploadedAvatarID)
	}
	groups := make([]rbjson.Object, len(x.publicGroups))
	for i := range x.publicGroups {
		groups[i] = h.basicGroup(&x.publicGroups[i])
	}
	return append(o, rbjson.Member{Key: "invited_by", Val: invitedBy}, rbjson.Member{Key: "groups", Val: groups})
}

// basicGroup is BasicGroup for the request.
func (h *handler) basicGroup(g *users.Group) rbjson.Object {
	return BasicGroup(h.s, h.g, g)
}

// BasicGroup is BasicGroupSerializer for a principal in no group: no
// owner, membership or edit attributes; user_count when the guardian may
// see the members.
func BasicGroup(s *settings.Settings, gd *guardian.Guardian, g *users.Group) rbjson.Object {
	canSeeMembers := gd.CanSeeGroupMembers(g.MembersVisibilityLevel)
	o := rbjson.Object{{Key: "id", Val: g.ID}, {Key: "automatic", Val: g.Automatic}, {Key: "name", Val: g.Name}}
	auto := autoGroupName(g.ID)
	if g.Automatic {
		var display any
		if auto != "" {
			display = i18n.T(s.String("default_locale"), "groups.default_names."+auto, nil)
		}
		o = append(o, rbjson.Member{Key: "display_name", Val: display})
	}
	bio := g.BioCooked
	if auto != "" {
		d := i18n.T(s.String("default_locale"), "groups.default_descriptions."+auto, nil)
		bio = &d
	}
	var bioExcerpt any
	if present(bio) {
		bioExcerpt = excerpt.Of(*bio, 200, excerpt.Options{KeepEmojiImages: true})
	}
	var flairURL any
	if f := compatposts.FlairURL(&topics.Group{FlairIcon: g.FlairIcon, FlairUploadURL: g.FlairUploadURL}); f != "" {
		flairURL = f
	}
	if canSeeMembers {
		o = append(o, rbjson.Member{Key: "user_count", Val: g.UserCount})
	}
	return append(o,
		rbjson.Member{Key: "mentionable_level", Val: nullable(g.MentionableLevel)},
		rbjson.Member{Key: "messageable_level", Val: nullable(g.MessageableLevel)},
		rbjson.Member{Key: "visibility_level", Val: g.VisibilityLevel},
		rbjson.Member{Key: "primary_group", Val: g.PrimaryGroup}, rbjson.Member{Key: "title", Val: nullable(g.Title)},
		rbjson.Member{Key: "grant_trust_level", Val: nullable(g.GrantTrustLevel)},
		rbjson.Member{Key: "flair_url", Val: flairURL}, rbjson.Member{Key: "flair_bg_color", Val: nullable(g.FlairBgColor)},
		rbjson.Member{Key: "flair_color", Val: nullable(g.FlairColor)}, rbjson.Member{Key: "bio_cooked", Val: nullable(bio)},
		rbjson.Member{Key: "bio_excerpt", Val: bioExcerpt},
		rbjson.Member{Key: "public_admission", Val: g.PublicAdmission}, rbjson.Member{Key: "public_exit", Val: g.PublicExit},
		rbjson.Member{Key: "allow_membership_requests", Val: g.AllowMembershipRequests},
		rbjson.Member{Key: "full_name", Val: nullable(g.FullName)},
		rbjson.Member{Key: "default_notification_level", Val: g.DefaultNotificationLevel},
		rbjson.Member{Key: "membership_request_template", Val: nullable(g.MembershipRequestTemplate)},
		rbjson.Member{Key: "members_visibility_level", Val: g.MembersVisibilityLevel},
		rbjson.Member{Key: "can_see_members", Val: canSeeMembers},
		rbjson.Member{Key: "publish_read_state", Val: g.PublishReadState})
}

// autoGroupName is Group::AUTO_GROUP_IDS: the automatic group's key.
func autoGroupName(id int64) string {
	names := []string{"everyone", "admins", "moderators", "staff", "anonymous_users", "logged_in_users"}
	switch {
	case id >= 0 && int(id) < len(names):
		return names[id]
	case id >= 10 && id <= 14:
		return "trust_level_" + strconv.FormatInt(id-10, 10)
	}
	return ""
}

// userFieldsJSON is User#user_fields: each field's value by id, cast by
// its type.
func userFieldsJSON(fields []users.UserField) rbjson.Object {
	o := rbjson.Object{}
	for _, f := range fields {
		var v any
		switch len(f.Values) {
		case 0:
		case 1:
			v = f.Values[0]
		default:
			v = f.Values
		}
		o = append(o, rbjson.Member{Key: strconv.FormatInt(f.ID, 10), Val: castUserField(f.FieldType, v)})
	}
	return o
}

var numberRe = regexp.MustCompile(`\A-?(?:\d+(?:\.\d+)?|\.\d+)(?:[eE][-+]?\d{1,3})?\z`)

// castUserField is UserField.cast_value.
func castUserField(fieldType int, v any) any {
	s, isString := v.(string)
	switch fieldType {
	case 1: // confirm
		return isString && slices.Contains([]string{"1", "t", "true", "T", "True", "TRUE"}, s)
	case 6: // number
		if !isString || !numberRe.MatchString(s) {
			return nil
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil
		}
		if f == float64(int64(f)) {
			return int64(f)
		}
		return rbjson.Float(f)
	}
	return v
}

// basicTopic is BasicTopicSerializer (with the localized fancy title).
func (h *handler) basicTopic(t *users.SummaryTopic) rbjson.Object {
	o := rbjson.Object{}
	if ft := fancyTitle(h, t); ft != "" {
		o = append(o, rbjson.Member{Key: "fancy_title", Val: ft})
	}
	slug := ""
	if t.Slug != nil {
		slug = *t.Slug
	}
	return append(o, rbjson.Member{Key: "id", Val: t.ID}, rbjson.Member{Key: "title", Val: t.Title},
		rbjson.Member{Key: "slug", Val: slug}, rbjson.Member{Key: "posts_count", Val: t.PostsCount})
}

// fancyTitle is Topic#fancy_title: the stored fancy title, or the escaped
// title when title_fancy_entities is off or none is stored.
func fancyTitle(h *handler, t *users.SummaryTopic) string {
	if !h.s.Bool("title_fancy_entities") || t.FancyTitle == nil {
		return string(layout.Escape(t.Title))
	}
	return *t.FancyTitle
}

func nullable[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func present(s *string) bool {
	if s == nil {
		return false
	}
	for _, r := range *s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' && r != '\f' && r != '\v' {
			return true
		}
	}
	return false
}

func timeOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return rbjson.Time(*t)
}
