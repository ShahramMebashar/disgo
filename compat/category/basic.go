// Derived from Discourse app/serializers/basic_category_serializer.rb, app/serializers/site_category_serializer.rb and app/serializers/concerns/basic_category_attributes.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package category ports Discourse's category serializers.
package category

import (
	"slices"

	"app/domain/category"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/settings"
)

// booleanCustomFields are the preloaded custom fields registered with
// register_category_custom_field_type(..., :boolean); the rest are strings.
var booleanCustomFields = []string{
	"has_chat_enabled", "create_as_post_voting_default", "only_post_voting_in_this_category", "enable_topic_voting",
}

// customFieldTrue is HasCustomFields::Helpers::CUSTOM_FIELD_TRUE.
var customFieldTrue = []string{"1", "t", "true", "T", "True", "TRUE"}

// Context is what the category serializers read besides the category.
type Context struct {
	Settings *settings.Settings
	// Locale is I18n.locale for the request.
	Locale string
}

func (x Context) uncategorized(c category.Category) bool {
	return c.Uncategorized(x.Settings.Int("uncategorized_category_id"))
}

// Site is SiteCategorySerializer with no scope, as Site.all_categories_cache
// serializes it: BasicCategorySerializer's attributes, then the site ones.
func Site(x Context, c category.Category) rbjson.Object {
	o := basic(x, c)
	if x.Settings.Bool("tagging_enabled") {
		o = append(o, rbjson.Member{Key: "allow_global_tags", Val: c.AllowGlobalTags})
	}
	o = append(o, rbjson.Member{Key: "read_only_banner", Val: str(c.ReadOnlyBanner)},
		rbjson.Member{Key: "form_template_ids", Val: c.FormTemplateIDs})
	if x.Settings.Bool("tagging_enabled") {
		groups := make([]any, len(c.RequiredTagGroups))
		for i, g := range c.RequiredTagGroups {
			groups[i] = rbjson.Object{{Key: "min_count", Val: g.MinCount}} // name only for can_edit_tags?
		}
		o = append(o, rbjson.Member{Key: "required_tag_groups", Val: groups})
	}
	o = append(o, rbjson.Member{Key: "category_types", Val: categoryTypes(x)})
	return append(o, Uploads(c)...)
}

// Uploads are BasicCategorySerializer's upload associations.
func Uploads(c category.Category) rbjson.Object {
	var o rbjson.Object
	for _, u := range []struct {
		key string
		up  *category.Upload
	}{{"uploaded_logo", c.UploadedLogo}, {"uploaded_logo_dark", c.UploadedLogoDark},
		{"uploaded_background", c.UploadedBackground}, {"uploaded_background_dark", c.UploadedBackgroundDark}} {
		o = append(o, rbjson.Member{Key: u.key, Val: upload(u.up)})
	}
	return o
}

// UserFields are what Category.preload_user_fields! sets on a category
// for the request's guardian (permission stays nil for anonymous visitors).
type UserFields struct {
	NotificationLevel int
	HasChildren       bool
	SubcategoryCount  int
}

// Basic is BasicCategorySerializer with BasicCategoryAttributes' name and
// description (the uncategorized category's come from default_locale) and
// the preloaded user fields.
func Basic(x Context, c category.Category, u UserFields) rbjson.Object {
	o := basicFor(x, c, true)
	o.Set("notification_level", u.NotificationLevel)
	o.Set("has_children", u.HasChildren)
	if u.HasChildren {
		o.Set("subcategory_count", u.SubcategoryCount)
	}
	return o
}

// basic is BasicCategorySerializer's attributes with SiteCategorySerializer's
// name, description, description_text and description_excerpt overrides.
// Content localization is not modelled: names and descriptions are the stored ones.
func basic(x Context, c category.Category) rbjson.Object { return basicFor(x, c, false) }

// basicFor is BasicCategorySerializer's attributes; attributes is
// BasicCategoryAttributes' category_name and category_description, else
// SiteCategorySerializer's name and description.
func basicFor(x Context, c category.Category, attributes bool) rbjson.Object {
	name, desc := any(c.Name), str(c.Description)
	text, excerpt := any(str(c.DescriptionText())), any(str(c.DescriptionExcerpt()))
	if x.uncategorized(c) {
		def := x.Settings.String("default_locale")
		uncategorized := i18n.T(def, "category.uncategorized_description", nil)
		text, excerpt = uncategorized, uncategorized
		if attributes {
			name, desc = i18n.T(def, "uncategorized_category_name", nil), uncategorized
		} else {
			name = i18n.T(x.Locale, "uncategorized_category_name", nil)
		}
	}
	o := rbjson.Object{
		{Key: "id", Val: c.ID}, {Key: "name", Val: name}, {Key: "color", Val: c.Color},
		{Key: "text_color", Val: c.TextColor}, {Key: "style_type", Val: category.StyleTypes[c.StyleType]},
		{Key: "icon", Val: str(c.Icon)}, {Key: "emoji", Val: str(c.Emoji)}, {Key: "slug", Val: c.Slug},
		{Key: "topic_count", Val: c.TopicCount}, {Key: "post_count", Val: c.PostCount},
		{Key: "position", Val: intp(c.Position)}, {Key: "description", Val: desc},
		{Key: "description_text", Val: text}, {Key: "description_excerpt", Val: excerpt},
		{Key: "topic_url", Val: c.TopicURL()}, {Key: "read_restricted", Val: c.ReadRestricted},
		{Key: "permission", Val: nil},
	}
	if c.ParentCategoryID != 0 {
		o = append(o, rbjson.Member{Key: "parent_category_id", Val: c.ParentCategoryID})
	}
	return append(o,
		rbjson.Member{Key: "notification_level", Val: nil},
		rbjson.Member{Key: "topic_template", Val: str(c.TopicTemplate)},
		rbjson.Member{Key: "topic_title_placeholder", Val: str(c.TopicTitlePlaceholder)},
		rbjson.Member{Key: "has_children", Val: nil},
		rbjson.Member{Key: "subcategory_count", Val: nil},
		rbjson.Member{Key: "sort_order", Val: str(c.SortOrder)},
		rbjson.Member{Key: "sort_ascending", Val: boolp(c.SortAscending)},
		rbjson.Member{Key: "show_subcategory_list", Val: boolp(c.ShowSubcategoryList)},
		rbjson.Member{Key: "num_featured_topics", Val: intp(c.NumFeaturedTopics)},
		rbjson.Member{Key: "default_view", Val: str(c.DefaultView)},
		rbjson.Member{Key: "subcategory_list_style", Val: str(c.SubcategoryListStyle)},
		rbjson.Member{Key: "default_top_period", Val: str(c.DefaultTopPeriod)},
		rbjson.Member{Key: "default_list_filter", Val: str(c.DefaultListFilter)},
		rbjson.Member{Key: "minimum_required_tags", Val: c.MinimumRequiredTags},
		rbjson.Member{Key: "navigate_to_first_post_after_read", Val: c.NavigateToFirstPostAfterRead},
		rbjson.Member{Key: "custom_fields", Val: customFields(c.CustomFields)},
	)
}

// customFields is Category#preloaded_custom_fields, cast by field type.
// include_custom_fields? holds whenever fields are preloaded.
func customFields(fields []category.CustomField) rbjson.Object {
	o := rbjson.Object{}
	for _, f := range fields {
		var v any
		switch {
		case f.Value == nil:
		case slices.Contains(booleanCustomFields, f.Name):
			v = slices.Contains(customFieldTrue, *f.Value)
		default:
			v = *f.Value
		}
		o = append(o, rbjson.Member{Key: f.Name, Val: v})
	}
	return o
}

// categoryTypes is SiteCategorySerializer#category_types: {} unless
// enable_simplified_category_creation, else every registered type matching
// the category. Bundled plugin types (events, ideas, support) match only
// categories configured for them, which M1 does not model; Discussion
// matches every category.
func categoryTypes(x Context) rbjson.Object {
	if !x.Settings.Bool("enable_simplified_category_creation") {
		return rbjson.Object{}
	}
	return rbjson.Object{{Key: "discussion", Val: DiscussionType(x.Locale)}}
}

// DiscussionType is Categories::Types::Discussion.metadata.
func DiscussionType(locale string) rbjson.Object {
	name := i18n.TOr(locale, "category_types.discussion.name", "Discussion", nil)
	return rbjson.Object{
		{Key: "id", Val: "discussion"}, {Key: "name", Val: name},
		{Key: "title", Val: i18n.TOr(locale, "category_types.discussion.title", name, nil)},
		{Key: "description", Val: i18n.TOr(locale, "category_types.discussion.description", "", nil)},
		{Key: "icon", Val: "memo"}, {Key: "svg_icon", Val: "comment"},
		{Key: "available", Val: true}, {Key: "visible", Val: true},
		{Key: "configuration_schema", Val: rbjson.Object{}},
	}
}

func upload(u *category.Upload) any {
	if u == nil {
		return nil
	}
	return rbjson.Object{{Key: "id", Val: u.ID}, {Key: "url", Val: u.URL}, {Key: "width", Val: intp(u.Width)},
		{Key: "height", Val: intp(u.Height)}}
}

func str(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func intp(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func boolp(p *bool) any {
	if p == nil {
		return nil
	}
	return *p
}
