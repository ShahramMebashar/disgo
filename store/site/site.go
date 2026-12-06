// Package site reads the rows the site serializers need (groups, flags,
// themes, color schemes, sidebar sections, user fields) and keeps the
// anonymous site JSON cache in Redis.
//
// Derived from Discourse (GPLv2): app/models/site.rb,
// app/serializers/site_serializer.rb, app/models/{group,flag,theme,color_scheme,
// sidebar_section,user_field}.rb.
package site

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"

	"app/domain/colorscheme"
	"app/domain/user"
)

// Group is the part of a groups row SiteSerializer#groups reads.
type Group struct {
	ID           int64
	Name         string
	FullName     *string
	FlairIcon    *string
	FlairURL     *string `db:"flair_url"`
	FlairBgColor *string
	FlairColor   *string
	Automatic    bool
}

// VisibleGroups is Group.visible_groups(nil, "groups.name ASC",
// include_everyone: !granular, include_pseudogroups: true) for an anonymous
// visitor: public groups only.
func VisibleGroups(ctx context.Context, includeEveryone bool) ([]Group, error) {
	q := `select g.id, g.name, g.full_name, g.flair_icon, u.url as flair_url, g.flair_bg_color, g.flair_color, g.automatic
		from groups g left join uploads u on u.id = g.flair_upload_id where g.visibility_level = 0`
	if !includeEveryone {
		q += ` and g.id > 0`
	}
	return db.Select[Group](ctx, q+` order by g.name asc`)
}

// Flag is a flags row.
type Flag struct {
	ID             int64
	Name           *string
	NameKey        *string
	Description    *string
	AutoActionType bool
	AppliesTo      []string `db:"-"`
	AppliesToRaw   string   `db:"applies_to_raw"`
	Position       int
	Enabled        bool
	ScoreType      bool
	RequireMessage bool
	Used           bool
}

// Flags is Flag.unscoped.where(score_type: false).order(:position), with
// topicOnly restricting to flags that apply to Topic, and Flag.used_flag_ids.
func Flags(ctx context.Context, topicOnly bool) ([]Flag, error) {
	where := `not f.score_type`
	if topicOnly {
		where += ` and 'Topic' = any(f.applies_to)`
	}
	flags, err := db.Select[Flag](ctx, `select f.id, f.name, f.name_key, f.description, f.auto_action_type,
		array_to_json(f.applies_to)::text as applies_to_raw, f.position, f.enabled, f.score_type, f.require_message,
		(exists (select 1 from post_actions where post_action_type_id = f.id) or
		 exists (select 1 from reviewable_scores where reviewable_score_type = f.id)) as used
		from flags f where `+where+` order by f.position`)
	if err != nil {
		return nil, err
	}
	for i := range flags {
		flags[i].AppliesTo = parseStringArray(flags[i].AppliesToRaw)
	}
	return flags, nil
}

// Theme is a themes row as SiteSerializer#user_themes reads it.
type Theme struct {
	ID                    int64
	Name                  string
	ColorSchemeID         *int64
	DarkColorSchemeID     *int64
	OnlyThemeColorSchemes bool
}

// UserThemes is Theme.where("id = :default OR user_selectable").order("lower(name)").
func UserThemes(ctx context.Context, defaultThemeID int64) ([]Theme, error) {
	return db.Select[Theme](ctx, `select t.id, t.name, t.color_scheme_id, t.dark_color_scheme_id,
		exists (select 1 from theme_modifier_sets m where m.theme_id = t.id and m.only_theme_color_schemes) as only_theme_color_schemes
		from themes t where t.id = ? or t.user_selectable order by lower(t.name)`, defaultThemeID)
}

// DefaultTheme is Theme.find_default: nil when the default theme id has no row.
func DefaultTheme(ctx context.Context, defaultThemeID int64) (*Theme, error) {
	themes, err := db.Select[Theme](ctx, `select id, name, color_scheme_id, dark_color_scheme_id, false as only_theme_color_schemes
		from themes where id = ?`, defaultThemeID)
	if err != nil || len(themes) == 0 {
		return nil, err
	}
	return &themes[0], nil
}

type schemeRow struct {
	ID             int64
	Name           string
	BaseSchemeID   *int64
	ThemeID        *int64
	ThemeName      *string
	UserSelectable bool
}

const schemeColumns = `select s.id, s.name, s.base_scheme_id, s.theme_id, t.name as theme_name, s.user_selectable
	from color_schemes s left join themes t on t.id = s.theme_id`

// SelectableColorSchemes is SiteSerializer#user_color_schemes' query:
// user-selectable schemes or schemes of themes with only_theme_color_schemes,
// by name (ColorScheme's default scope drops remote copies).
func SelectableColorSchemes(ctx context.Context) ([]colorscheme.Scheme, error) {
	return schemes(ctx, schemeColumns+` where not s.remote_copy and (s.user_selectable or s.theme_id in
		(select theme_id from theme_modifier_sets where only_theme_color_schemes)) order by s.name`)
}

// ColorScheme is ColorScheme.find_by_id: nil for a nil or unknown id.
func ColorScheme(ctx context.Context, id *int64) (*colorscheme.Scheme, error) {
	if id == nil {
		return nil, nil
	}
	found, err := schemes(ctx, schemeColumns+` where not s.remote_copy and s.id = ?`, *id)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

func schemes(ctx context.Context, q string, args ...any) ([]colorscheme.Scheme, error) {
	rows, err := db.Select[schemeRow](ctx, q, args...)
	if err != nil || len(rows) == 0 {
		return []colorscheme.Scheme{}, err
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	type colorRow struct {
		ColorSchemeID int64 `db:"color_scheme_id"`
		Name, Hex     string
	}
	colors, err := db.Select[colorRow](ctx, `select color_scheme_id, name, hex from color_scheme_colors
		where color_scheme_id in (?) order by id`, db.In(ids))
	if err != nil {
		return nil, err
	}
	byScheme := map[int64][]colorscheme.Color{}
	for _, c := range colors {
		byScheme[c.ColorSchemeID] = append(byScheme[c.ColorSchemeID], colorscheme.Color{Name: c.Name, Hex: c.Hex})
	}
	out := make([]colorscheme.Scheme, len(rows))
	for i, r := range rows {
		out[i] = colorscheme.Scheme{ID: r.ID, Name: r.Name, BaseSchemeID: r.BaseSchemeID, ThemeID: r.ThemeID,
			ThemeName: r.ThemeName, UserSelectable: r.UserSelectable, Colors: byScheme[r.ID]}
	}
	return out, nil
}

// TopicFeaturedLinkAllowedCategoryIDs is
// Category.where(topic_featured_link_allowed: true).pluck(:id). Like the
// reference it has no ORDER BY, so ids come in heap order.
func TopicFeaturedLinkAllowedCategoryIDs(ctx context.Context) ([]int64, error) {
	ids, err := db.Select[int64](ctx, `select id from categories where topic_featured_link_allowed`)
	if ids == nil {
		ids = []int64{}
	}
	return ids, err
}

// TopicExists is Topic.exists?(id:) (Topic's default scope hides deleted topics).
func TopicExists(ctx context.Context, id int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists (select 1 from topics where id = ? and deleted_at is null)`, id)
}

// parseStringArray reads a JSON array of strings produced by array_to_json.
func parseStringArray(raw string) []string {
	out := []string{}
	_ = json.Unmarshal([]byte(raw), &out) // array_to_json always yields a JSON array
	return out
}

// SystemUser is the system user's avatar fields (Discourse.system_user).
func SystemUser(ctx context.Context) (user.Avatar, error) {
	rows, err := db.Select[user.Avatar](ctx, `select id, username, uploaded_avatar_id from users where id = ?`, user.SystemUserID)
	if err != nil || len(rows) == 0 {
		return user.Avatar{ID: user.SystemUserID, Username: "system"}, err
	}
	return rows[0], nil
}
