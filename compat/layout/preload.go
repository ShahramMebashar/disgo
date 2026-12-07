// Derived from Discourse lib/application_layout_preloader.rb and app/helpers/application_helper.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"strings"
	"unicode/utf8"

	compatsite "app/compat/site"
	"app/domain/rbjson"
	"app/domain/settings"
	storesettings "app/store/settings"
	store "app/store/site"
)

// PreloadEntry is one preloaded key and its JSON document.
type PreloadEntry struct{ Key, JSON string }

// PreloadedJSON is preloaded_json (application_helper.rb:1189-1199): the
// controller's entries (store_preloaded, which turns "</" into "<\/"), then
// the anonymous ones, each value passed through escape_unicode, as a JSON
// object of JSON strings encoded by Hash#to_json.
func PreloadedJSON(controller, anon []PreloadEntry) string {
	o := make(rbjson.Object, 0, len(controller)+len(anon))
	for _, e := range controller {
		o.Set(e.Key, escapeUnicode(strings.ReplaceAll(e.JSON, "</", `<\/`)))
	}
	for _, e := range anon {
		o.Set(e.Key, escapeUnicode(e.JSON))
	}
	b, _ := rbjson.Encode(o, true) // strings always encode
	return string(b)
}

// escapeUnicode is escape_unicode (application_helper.rb:246-255): invalid
// UTF-8 is scrubbed, U+2028 becomes the text "&#x2028;" and "</" the text
// "\u003C/". U+2029 is left for the JSON encoder.
func escapeUnicode(s string) string {
	if !utf8.ValidString(s) {
		var b strings.Builder
		for i := 0; i < len(s); {
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && size == 1 {
				b.WriteRune(utf8.RuneError)
			} else {
				b.WriteString(s[i : i+size])
			}
			i += size
		}
		s = b.String()
	}
	s = strings.ReplaceAll(s, "\u2028", "&#x2028;")
	return strings.ReplaceAll(s, "</", `\u003C/`)
}

// anonymousPreload is ApplicationLayoutPreloader#preload_anonymous_data and
// preload_upcoming_change_data for an anonymous visitor
// (application_layout_preloader.rb:128-148).
func (sh *Shell) anonymousPreload() ([]PreloadEntry, error) {
	site, err := compatsite.JSONFor(sh.ctx, sh.Settings, sh.Guardian)
	if err != nil {
		return nil, err
	}
	client, err := settings.ClientJSON(settings.Defs, sh.snap, sh.snap)
	if err != nil {
		return nil, err
	}
	overrides, err := sh.themeOverrides()
	if err != nil {
		return nil, err
	}
	banner, err := sh.bannerJSON()
	if err != nil {
		return nil, err
	}
	emoji, err := sh.customEmojiJSON()
	if err != nil {
		return nil, err
	}
	readOnly, staffOnly, err := store.ReadOnly(sh.ctx)
	if err != nil {
		return nil, err
	}
	upcoming, err := settings.UpcomingChangesJSON(settings.Defs, sh.snap, sh.snap.Groups)
	if err != nil {
		return nil, err
	}
	return []PreloadEntry{
		{"site", site}, {"siteSettings", string(client)}, {"themeSiteSettingOverrides", overrides},
		{"customHTML", sh.customHTMLJSON()}, {"banner", banner}, {"customEmoji", emoji},
		{"isReadOnly", boolJSON(readOnly)}, {"isStaffWritesOnly", boolJSON(staffOnly)},
		{"activatedThemes", sh.activatedThemesJSON()}, {"upcomingChanges", string(upcoming)},
	}, nil
}

func boolJSON(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// themeOverrides is SiteSetting.theme_site_settings_json(theme_id).
func (sh *Shell) themeOverrides() (string, error) {
	var theme settings.Values
	if sh.ThemeID != 0 {
		v, err := storesettings.ThemeValues(sh.ctx, int(sh.ThemeID))
		if err != nil {
			return "", err
		}
		theme = v
	}
	b, err := settings.ThemeOverridesJSON(settings.Defs, sh.snap, theme)
	return string(b), err
}

// customHTMLJSON is custom_html_json: the theme's after_header and footer
// fields. Disgo serves the baseline theme only (ADR 0008), which has none.
func (sh *Shell) customHTMLJSON() string {
	if sh.ThemeID == 0 {
		return "{}"
	}
	return `{"top":"","footer":""}`
}

// bannerJSON is banner_json: the banner topic's first post, unless it sits
// in a missing or read-restricted category; {} while login is required.
func (sh *Shell) bannerJSON() (string, error) {
	if sh.Settings.Bool("login_required") {
		return "{}", nil
	}
	b, err := store.BannerTopic(sh.ctx)
	if err != nil || b == nil || (b.CategoryID != nil && !b.CategoryExists) || b.ReadRestricted {
		return "{}", err
	}
	slug := b.Slug
	if strings.TrimSpace(slug) == "" {
		slug = "topic"
	}
	enc, err := rbjson.Encode(rbjson.Object{
		{Key: "html", Val: b.Cooked}, {Key: "key", Val: b.ID},
		{Key: "url", Val: sh.BaseURL + "/t/" + slug + "/" + itoa(b.ID)},
	}, false)
	return string(enc), err
}

// customEmojiJSON is custom_emoji: EmojiSerializer over Emoji.custom.
func (sh *Shell) customEmojiJSON() (string, error) {
	rows, err := store.CustomEmojis(sh.ctx)
	if err != nil || len(rows) == 0 {
		return "[]", err
	}
	out := make([]rbjson.Object, len(rows))
	for i, e := range rows {
		group := "default"
		if e.Group != nil && *e.Group != "" {
			group = *e.Group
		}
		var by any
		if e.CreatedBy != nil {
			by = *e.CreatedBy
		}
		out[i] = rbjson.Object{{Key: "name", Val: e.Name}, {Key: "url", Val: e.URL}, {Key: "group", Val: group}, {Key: "created_by", Val: by}}
	}
	b, err := rbjson.Encode(out, false)
	return string(b), err
}

// activatedThemesJSON is activated_themes_json for the default theme: its
// name and no settings (the baseline theme has none; ADR 0008).
func (sh *Shell) activatedThemesJSON() string {
	if sh.ThemeID == 0 {
		return "{}"
	}
	b, _ := rbjson.Encode(rbjson.Object{{Key: itoa(sh.ThemeID), Val: rbjson.Object{
		{Key: "name", Val: sh.themeName}, {Key: "settings", Val: rbjson.Object{}},
	}}}, true)
	return string(b)
}
