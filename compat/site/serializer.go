// Derived from Discourse app/serializers/site_serializer.rb, app/serializers/flag_serializer.rb, app/serializers/color_scheme_serializer.rb, app/serializers/color_scheme_selectable_serializer.rb, app/serializers/color_scheme_color_serializer.rb, app/serializers/sidebar_section_serializer.rb, app/serializers/sidebar_url_serializer.rb, app/serializers/archetype_serializer.rb and app/serializers/user_field_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package site

import (
	"slices"
	"strings"

	"app/domain/colorscheme"
	"app/domain/guardian"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/settings"
	store "app/store/site"
)

// maxSystemFlagID is Flag::MAX_SYSTEM_FLAG_ID; likeFlagID is PostActionType::LIKE_POST_ACTION_ID.
const (
	maxSystemFlagID = 1000
	likeFlagID      = 2
)

// siteData is a Site object: everything SiteSerializer reads from the database.
type siteData struct {
	s          *settings.Settings
	g          *guardian.Guardian
	locale     string
	categories []rbjson.Object
	groups     []store.Group
	postFlags  []store.Flag
	topicFlags []store.Flag
	themes     []store.Theme
	schemes    []colorscheme.Scheme
	light      *colorscheme.Scheme
	dark       *colorscheme.Scheme
	sidebar    []store.SidebarSection
	userFields []store.UserField
	linkIDs    []int64
	tosURL     string
	privacyURL string
	smtp       bool
	// systemAvatar is Discourse.system_user.avatar_template.
	systemAvatar string
}

type obj = rbjson.Object
type kv = rbjson.Member

// serialize is SiteSerializer for an anonymous scope: attributes in
// declaration order, then the has_many associations, include_*? applied.
func serialize(d siteData) obj {
	o := obj{{Key: "default_archetype", Val: "regular"}, {Key: "notification_types", Val: notificationTypes},
		{Key: "post_types", Val: obj{{Key: "regular", Val: 1}, {Key: "moderator_action", Val: 2}, {Key: "small_action", Val: 3}, {Key: "whisper", Val: 4}}}}
	if d.s.Bool("enable_user_tips") {
		o = append(o, kv{Key: "user_tips", Val: obj{{Key: "first_notification", Val: 1}, {Key: "topic_timeline", Val: 2},
			{Key: "post_menu", Val: 3}, {Key: "topic_notification_levels", Val: 4}, {Key: "suggested_topics", Val: 5}}})
	}
	o = append(o,
		kv{Key: "trust_levels", Val: obj{{Key: "newuser", Val: 0}, {Key: "basic", Val: 1}, {Key: "member", Val: 2}, {Key: "regular", Val: 3}, {Key: "leader", Val: 4}}},
		kv{Key: "groups", Val: groups(d.groups)}, kv{Key: "filters", Val: filters},
		kv{Key: "anonymous_list_filters", Val: anonymousListFilters}, kv{Key: "homepage_choices", Val: homepageChoices(d.s)},
		kv{Key: "homepage_options", Val: homepageOptions(d.s)}, kv{Key: "periods", Val: periods},
		kv{Key: "top_menu_items", Val: topMenuItems}, kv{Key: "anonymous_top_menu_items", Val: anonymousTopMenuItems},
		kv{Key: "uncategorized_category_id", Val: d.s.Int("uncategorized_category_id")},
		kv{Key: "user_field_max_length", Val: userFieldMaxLength},
		kv{Key: "post_action_types", Val: flags(d, d.postFlags, "post_action")},
		kv{Key: "topic_flag_types", Val: flags(d, d.topicFlags, "topic_flag")},
		kv{Key: "can_create_tag", Val: d.g.CanCreateTag()}, kv{Key: "can_search", Val: d.g.CanSearch()},
		kv{Key: "can_tag_topics", Val: d.g.CanTagTopics()}, kv{Key: "can_tag_pms", Val: d.g.CanTagPMs()},
	)
	if d.s.Bool("tagging_enabled") {
		// Tags arrive with their milestone; with no tags top_tags is empty.
		o = append(o, kv{Key: "tags_filter_regexp", Val: tagsFilterRegexp}, kv{Key: "top_tags", Val: []any{}},
			kv{Key: "navigation_menu_site_top_tags", Val: []any{}})
	}
	if d.s.Bool("topic_featured_link_enabled") {
		o = append(o, kv{Key: "topic_featured_link_allowed_category_ids", Val: d.linkIDs})
	}
	o = append(o, kv{Key: "user_themes", Val: userThemes(d)}, kv{Key: "user_color_schemes", Val: selectableSchemes(d.schemes)},
		kv{Key: "default_light_color_scheme", Val: scheme(d.light)}, kv{Key: "default_dark_color_scheme", Val: scheme(d.dark)},
		// Watched words arrive with their milestone; with none these are [], null, null.
		kv{Key: "censored_regexp", Val: []any{}})
	if d.g.CanSeeSharedDraft() && d.s.Int("shared_drafts_category") > 0 {
		o = append(o, kv{Key: "shared_drafts_category_id", Val: d.s.Int("shared_drafts_category")})
	}
	o = append(o, kv{Key: "custom_emoji_translation", Val: obj{}}, kv{Key: "watched_words_replace", Val: nil},
		kv{Key: "watched_words_link", Val: nil})
	if len(d.categories) > 0 {
		o = append(o, kv{Key: "categories", Val: d.categories})
	}
	o = append(o, kv{Key: "markdown_additional_options", Val: markdownAdditionalOptions},
		kv{Key: "hashtag_configurations", Val: hashtagConfigurations(d.s)}, kv{Key: "hashtag_icons", Val: hashtagIcons(d.s)})
	return append(o, optional(d)...)
}

// optional is the tail of SiteSerializer's attributes, most behind include_*?.
func optional(d siteData) obj {
	var o obj
	if d.g.Anonymous() {
		o = append(o, kv{Key: "anonymous_sidebar_sections", Val: sidebarSections(d.sidebar)})
	}
	if denied := d.s.String("emoji_deny_list"); denied != "" {
		o = append(o, kv{Key: "denied_emojis", Val: strings.Split(denied, "|")})
	}
	if d.tosURL != "" {
		o = append(o, kv{Key: "tos_url", Val: d.tosURL})
	}
	if d.privacyURL != "" {
		o = append(o, kv{Key: "privacy_policy_url", Val: d.privacyURL})
	}
	if d.s.Bool("show_user_menu_avatars") {
		o = append(o, kv{Key: "system_user_avatar_template", Val: d.systemAvatar})
	}
	if d.g.CanLazyLoadCategories() {
		o = append(o, kv{Key: "lazy_load_categories", Val: true})
	}
	return append(o, kv{Key: "full_name_required_for_signup", Val: fullNameRequired(d.s)},
		kv{Key: "full_name_visible_in_signup", Val: fullNameVisible(d.s)}, kv{Key: "email_configured", Val: d.smtp},
		kv{Key: "upcoming_changes_with_css", Val: upcomingWithCSS()}, kv{Key: "access_control", Val: accessControl},
		kv{Key: "archetypes", Val: archetypes(d.locale)}, kv{Key: "user_fields", Val: userFields(d.userFields)},
		kv{Key: "auth_providers", Val: authProviders(d.s)})
}

func fullNameRequired(s *settings.Settings) bool {
	return s.String("full_name_requirement") == "required_at_signup"
}

func fullNameVisible(s *settings.Settings) bool {
	return s.String("full_name_requirement") != "hidden_at_signup"
}

// upcomingWithCSS is UpcomingChanges.including_css: changes declaring body_class.
func upcomingWithCSS() []string {
	out := []string{}
	for _, d := range settings.Defs {
		if d.Upcoming != nil && d.Upcoming.BodyClass {
			out = append(out, d.Name)
		}
	}
	slices.Sort(out) // upcoming_change_site_settings sorts the names
	return out
}

func groups(gs []store.Group) []any {
	out := make([]any, len(gs))
	for i, g := range gs {
		name := any(g.Name)
		if g.FullName != nil && strings.TrimSpace(*g.FullName) != "" {
			name = *g.FullName
		}
		var flair any
		switch {
		case g.FlairIcon != nil && strings.TrimSpace(*g.FlairIcon) != "":
			flair = strings.TrimSpace(*g.FlairIcon)
		case g.FlairURL != nil:
			flair = *g.FlairURL
		}
		out[i] = obj{{Key: "id", Val: g.ID}, {Key: "name", Val: g.Name}, {Key: "full_name", Val: name},
			{Key: "display_name", Val: name}, {Key: "flair_url", Val: flair}, {Key: "flair_bg_color", Val: ptr(g.FlairBgColor)},
			{Key: "flair_color", Val: ptr(g.FlairColor)}, {Key: "automatic", Val: g.Automatic}}
	}
	return out
}

// flags is FlagSerializer over flags with target post_action or topic_flag.
func flags(d siteData, fs []store.Flag, target string) []any {
	out := make([]any, len(fs))
	for i, f := range fs {
		key := ptrString(f.NameKey)
		prefix := target + "_types." + key
		args := map[string]any{"base_path": ""}
		out[i] = obj{{Key: "id", Val: f.ID},
			{Key: "name", Val: i18n.TOr(d.locale, prefix+".title", ptrString(f.Name), nil)},
			{Key: "name_key", Val: ptr(f.NameKey)},
			{Key: "description", Val: i18n.TOr(d.locale, prefix+".description", ptrString(f.Description), args)},
			{Key: "short_description", Val: i18n.TOr(d.locale, prefix+".short_description", "", args)},
			{Key: "applies_to", Val: f.AppliesTo}, {Key: "position", Val: f.Position},
			{Key: "require_message", Val: f.RequireMessage}, {Key: "enabled", Val: f.Enabled},
			{Key: "is_flag", Val: !f.ScoreType && f.ID != likeFlagID}, {Key: "is_used", Val: f.Used},
			{Key: "auto_action_type", Val: f.AutoActionType}, {Key: "system", Val: f.ID < maxSystemFlagID}}
	}
	return out
}

func userThemes(d siteData) []any {
	def := d.s.Int("default_theme_id")
	out := make([]any, len(d.themes))
	for i, t := range d.themes {
		out[i] = obj{{Key: "theme_id", Val: t.ID}, {Key: "name", Val: t.Name}, {Key: "default", Val: t.ID == def},
			{Key: "color_scheme_id", Val: ptrInt(t.ColorSchemeID)}, {Key: "dark_color_scheme_id", Val: ptrInt(t.DarkColorSchemeID)},
			{Key: "only_theme_color_schemes", Val: t.OnlyThemeColorSchemes}}
	}
	return out
}

func color(s colorscheme.Scheme, c colorscheme.Color) obj {
	return obj{{Key: "name", Val: c.Name}, {Key: "hex", Val: c.Hex}, {Key: "default_hex", Val: ptr(s.DefaultHex(c))},
		{Key: "is_advanced", Val: colorscheme.IsAdvanced(c.Name)}}
}

// selectableSchemes is ColorSchemeSelectableSerializer over the schemes.
func selectableSchemes(ss []colorscheme.Scheme) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		colors := make([]any, len(s.Colors))
		for j, c := range s.Colors {
			colors[j] = color(s, c)
		}
		out[i] = obj{{Key: "id", Val: s.ID}, {Key: "name", Val: s.Name}, {Key: "is_dark", Val: ptrBool(s.IsDark())},
			{Key: "theme_id", Val: ptrInt(s.ThemeID)}, {Key: "colors", Val: colors}}
	}
	return out
}

// scheme is ColorSchemeSerializer: colors are the sorted resolved palette,
// stored colors winning over resolved defaults.
func scheme(s *colorscheme.Scheme) any {
	if s == nil {
		return nil
	}
	resolved := colorscheme.Sorted(s.Resolved())
	colors := make([]any, len(resolved))
	for i, r := range resolved {
		c := r
		for _, db := range s.Colors {
			if db.Name == r.Name {
				c = db
				break
			}
		}
		colors[i] = color(*s, c)
	}
	return obj{{Key: "id", Val: s.ID}, {Key: "name", Val: s.Name}, {Key: "is_base", Val: nil},
		{Key: "base_scheme_id", Val: ptrInt(s.BaseSchemeID)}, {Key: "theme_id", Val: ptrInt(s.ThemeID)},
		{Key: "theme_name", Val: ptr(s.ThemeName)}, {Key: "user_selectable", Val: s.UserSelectable},
		{Key: "is_builtin_default", Val: nil}, {Key: "is_dark", Val: ptrBool(s.IsDark())}, {Key: "colors", Val: colors}}
}

// sidebarSegments is SidebarUrl's segment enum.
var sidebarSegments = map[int]string{0: "primary", 1: "secondary"}

// sidebarSections is SidebarSectionSerializer over the public sections.
// Content localization of titles and link names is not modelled.
func sidebarSections(ss []store.SidebarSection) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		links := make([]any, len(s.URLs))
		for j, u := range s.URLs {
			links[j] = obj{{Key: "id", Val: u.ID}, {Key: "name", Val: u.Name}, {Key: "value", Val: u.Value},
				{Key: "icon", Val: u.Icon}, {Key: "external", Val: u.External}, {Key: "segment", Val: sidebarSegments[u.Segment]},
				{Key: "locale", Val: ptr(u.Locale)}}
		}
		var sectionType any
		if s.SectionType != nil && *s.SectionType == 0 {
			sectionType = "community"
		}
		out[i] = obj{{Key: "id", Val: s.ID}, {Key: "title", Val: s.Title}, {Key: "links", Val: links},
			{Key: "slug", Val: parameterize(s.Title)}, {Key: "public", Val: s.Public}, {Key: "section_type", Val: sectionType},
			{Key: "locale", Val: ptr(s.Locale)}}
	}
	return out
}

// archetypes is Archetype.list without private messages, through ArchetypeSerializer.
func archetypes(locale string) []any {
	out := []any{}
	for _, id := range []string{"regular", "banner"} {
		out = append(out, obj{{Key: "id", Val: id}, {Key: "name", Val: i18n.T(locale, "archetypes."+id+".title", nil)},
			{Key: "options", Val: []any{}}})
	}
	return out
}

var (
	userFieldTypes        = map[int]string{0: "text", 1: "confirm", 2: "dropdown", 3: "multiselect", 4: "textarea", 5: "date", 6: "number"}
	userFieldRequirements = map[int]string{0: "optional", 1: "for_all_users", 2: "on_signup"}
)

func userFields(fs []store.UserField) []any {
	out := make([]any, len(fs))
	for i, f := range fs {
		o := obj{{Key: "id", Val: f.ID}, {Key: "name", Val: f.Name}, {Key: "description", Val: f.Description},
			{Key: "field_type", Val: userFieldTypes[f.FieldTypeEnum]}, {Key: "editable", Val: f.Editable},
			{Key: "required", Val: f.Requirement != 0}, {Key: "requirement", Val: userFieldRequirements[f.Requirement]},
			{Key: "show_on_profile", Val: f.ShowOnProfile}, {Key: "show_on_user_card", Val: f.ShowOnUserCard},
			{Key: "show_on_signup", Val: f.ShowOnSignup}, {Key: "searchable", Val: f.Searchable},
			{Key: "position", Val: ptrIntPlain(f.Position)}}
		if len(f.Options) > 0 {
			o = append(o, kv{Key: "options", Val: f.Options})
		}
		out[i] = o
	}
	return out
}

// parameterize is ActiveSupport's String#parameterize for ASCII titles.
func parameterize(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
			continue
		}
		dash = true
	}
	return b.String()
}

func ptr(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func ptrString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func ptrInt(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func ptrIntPlain(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func ptrBool(p *bool) any {
	if p == nil {
		return nil
	}
	return *p
}
