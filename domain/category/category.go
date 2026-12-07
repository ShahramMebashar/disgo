// Package category is Discourse's Category as the read side needs it: the
// categories row plus the associations SiteCategorySerializer embeds.
//
// Derived from Discourse (GPLv2): app/models/category.rb.
package category

// StyleTypes is Category's style_type enum (category.rb:317).
var StyleTypes = map[int]string{0: "square", 1: "icon", 2: "emoji"}

// Upload is the CategoryUploadSerializer view of an upload.
type Upload struct {
	ID     int64  `json:"id"`
	URL    string `json:"url"`
	Width  *int   `json:"width"`
	Height *int   `json:"height"`
}

// CustomField is one preloaded category custom field (Site.preloaded_category_custom_fields).
type CustomField struct {
	Name  string  `json:"name"`
	Value *string `json:"value"`
}

// RequiredTagGroup is one category_required_tag_groups row.
type RequiredTagGroup struct {
	MinCount int    `json:"min_count"`
	Name     string `json:"name"`
}

// Category is a categories row with the columns the serializers read, the
// slug of its definition topic and its preloaded associations. Nullable
// columns are pointers. ParentCategoryID is 0 for a top-level category.
type Category struct {
	ID                           int64   `json:"id"`
	Name                         string  `json:"name"`
	Color                        string  `json:"color"`
	TextColor                    string  `json:"text_color"`
	StyleType                    int     `json:"style_type"`
	Icon                         *string `json:"icon"`
	Emoji                        *string `json:"emoji"`
	Slug                         string  `json:"slug"`
	TopicCount                   int     `json:"topic_count"`
	PostCount                    int     `json:"post_count"`
	Position                     *int    `json:"position"`
	Description                  *string `json:"description"`
	TopicID                      *int64  `json:"topic_id"`
	TopicSlug                    *string `json:"topic_slug"`
	ReadRestricted               bool    `json:"read_restricted"`
	ParentCategoryID             int64   `json:"parent_category_id"`
	TopicTemplate                *string `json:"topic_template"`
	TopicTitlePlaceholder        *string `json:"topic_title_placeholder"`
	SortOrder                    *string `json:"sort_order"`
	SortAscending                *bool   `json:"sort_ascending"`
	ShowSubcategoryList          *bool   `json:"show_subcategory_list"`
	NumFeaturedTopics            *int    `json:"num_featured_topics"`
	DefaultView                  *string `json:"default_view"`
	SubcategoryListStyle         *string `json:"subcategory_list_style"`
	DefaultTopPeriod             *string `json:"default_top_period"`
	DefaultListFilter            *string `json:"default_list_filter"`
	MinimumRequiredTags          int     `json:"minimum_required_tags"`
	NavigateToFirstPostAfterRead bool    `json:"navigate_to_first_post_after_read"`
	AllowGlobalTags              bool    `json:"allow_global_tags"`
	ReadOnlyBanner               *string `json:"read_only_banner"`
	TopicFeaturedLinkAllowed     *bool   `json:"topic_featured_link_allowed"`
	// TopicsDay..TopicsYear are the stats columns the category_stats job keeps.
	TopicsDay   *int `json:"topics_day"`
	TopicsWeek  *int `json:"topics_week"`
	TopicsMonth *int `json:"topics_month"`
	TopicsYear  *int `json:"topics_year"`

	UploadedLogo           *Upload            `json:"uploaded_logo"`
	UploadedLogoDark       *Upload            `json:"uploaded_logo_dark"`
	UploadedBackground     *Upload            `json:"uploaded_background"`
	UploadedBackgroundDark *Upload            `json:"uploaded_background_dark"`
	FormTemplateIDs        []int64            `json:"form_template_ids"`
	RequiredTagGroups      []RequiredTagGroup `json:"required_tag_groups"`
	CustomFields           []CustomField      `json:"custom_fields"`
}

// Uncategorized is Category#uncategorized?.
func (c Category) Uncategorized(uncategorizedID int64) bool { return c.ID == uncategorizedID }
