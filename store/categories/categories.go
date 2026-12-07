// Package categories loads categories with the associations
// SiteCategorySerializer embeds, and keeps Site.all_categories_cache.
//
// Derived from Discourse (GPLv2): app/models/site.rb (all_categories_cache),
// app/models/category.rb, app/models/concerns/has_custom_fields.rb.
package categories

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"

	"app/domain/category"
	"app/domain/guardian"
)

// PreloadedCustomFields is Site.preloaded_category_custom_fields, in the
// order the bundled plugins register them (they register even when disabled).
var PreloadedCustomFields = []string{
	"has_chat_enabled", "enable_unassigned_filter", "additional_assign_allowed_on_groups",
	"sort_topics_by_event_start_date", "disable_topic_resorting", "create_as_post_voting_default",
	"only_post_voting_in_this_category", "enable_accepted_answers", "notify_on_staff_accept_solved",
	"empty_box_on_unsolved", "enable_shared_issues", "enable_topic_voting",
}

// Secured is Category.secured(guardian) (category.rb:214-226): a condition
// over the categories table, with its bind args, for list queries. Like the
// reference it does not let admins through.
func Secured(g *guardian.Guardian) (string, []any) {
	if ids := g.SecureCategoryIDs(); len(ids) > 0 {
		return "(not categories.read_restricted or categories.id in (?))", []any{db.In(ids)}
	}
	return "not categories.read_restricted", nil
}

// cacheTTL is all_categories_cache's expires_in.
const cacheTTL = 30 * time.Minute

// CacheKey is Site.categories_cache_key; version also carries the source
// tables' fingerprint (store/site.DataVersion), so outside writes miss it.
func CacheKey(locale, version string) string { return "site_categories_" + locale + "_" + version }

// All is Site.all_categories_cache: every category ordered by position,
// cached for 30 minutes under CacheKey.
func All(ctx context.Context, locale, version string) ([]category.Category, error) {
	return cache.Remember(ctx, CacheKey(locale, version), cacheTTL, Load)
}

const categoriesSQL = `select c.id, c.name, c.color, c.text_color, c.style_type, c.icon, c.emoji, c.slug,
	c.topic_count, c.post_count, c.position, c.description, c.topic_id, t.slug as topic_slug, c.read_restricted,
	coalesce(c.parent_category_id, 0) as parent_category_id, c.topic_template, c.topic_title_placeholder,
	c.sort_order, c.sort_ascending, c.show_subcategory_list, c.num_featured_topics, c.default_view,
	c.subcategory_list_style, c.default_top_period, c.default_list_filter, c.minimum_required_tags,
	c.navigate_to_first_post_after_read, c.allow_global_tags, c.read_only_banner, c.topic_featured_link_allowed,
	c.uploaded_logo_id, c.uploaded_logo_dark_id, c.uploaded_background_id, c.uploaded_background_dark_id,
	c.topics_day, c.topics_week, c.topics_month, c.topics_year
	from categories c left join topics t on t.id = c.topic_id order by c.position`

type row struct {
	category.Category
	UploadedLogoID           *int64 `db:"uploaded_logo_id"`
	UploadedLogoDarkID       *int64 `db:"uploaded_logo_dark_id"`
	UploadedBackgroundID     *int64 `db:"uploaded_background_id"`
	UploadedBackgroundDarkID *int64 `db:"uploaded_background_dark_id"`
}

// Load reads every category with its uploads, form templates, required tag
// groups and preloaded custom fields, uncached.
func Load(ctx context.Context) ([]category.Category, error) {
	rows, err := db.Select[row](ctx, categoriesSQL)
	if err != nil {
		return nil, err
	}
	uploads, err := loadUploads(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := make([]category.Category, len(rows))
	index := make(map[int64]*category.Category, len(rows))
	for i, r := range rows {
		c := r.Category
		c.UploadedLogo, c.UploadedLogoDark = uploads[deref(r.UploadedLogoID)], uploads[deref(r.UploadedLogoDarkID)]
		c.UploadedBackground, c.UploadedBackgroundDark = uploads[deref(r.UploadedBackgroundID)], uploads[deref(r.UploadedBackgroundDarkID)]
		c.FormTemplateIDs, c.RequiredTagGroups = []int64{}, []category.RequiredTagGroup{}
		c.CustomFields = make([]category.CustomField, len(PreloadedCustomFields))
		for j, name := range PreloadedCustomFields {
			c.CustomFields[j] = category.CustomField{Name: name}
		}
		out[i] = c
		index[c.ID] = &out[i]
	}
	if len(out) == 0 {
		return out, nil
	}
	if err := loadFormTemplates(ctx, index); err != nil {
		return nil, err
	}
	if err := loadRequiredTagGroups(ctx, index); err != nil {
		return nil, err
	}
	return out, loadCustomFields(ctx, index)
}

func deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func loadUploads(ctx context.Context, rows []row) (map[int64]*category.Upload, error) {
	var ids []int64
	for _, r := range rows {
		for _, id := range []*int64{r.UploadedLogoID, r.UploadedLogoDarkID, r.UploadedBackgroundID, r.UploadedBackgroundDarkID} {
			if id != nil {
				ids = append(ids, *id)
			}
		}
	}
	out := map[int64]*category.Upload{}
	if len(ids) == 0 {
		return out, nil
	}
	ups, err := db.Select[category.Upload](ctx, `select id, url, width, height from uploads where id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for i := range ups {
		out[ups[i].ID] = &ups[i]
	}
	return out, nil
}

func loadFormTemplates(ctx context.Context, index map[int64]*category.Category) error {
	type ft struct {
		CategoryID     int64 `db:"category_id"`
		FormTemplateID int64 `db:"form_template_id"`
	}
	rows, err := db.Select[ft](ctx, `select category_id, form_template_id from category_form_templates order by form_template_id`)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if c := index[r.CategoryID]; c != nil {
			c.FormTemplateIDs = append(c.FormTemplateIDs, r.FormTemplateID)
		}
	}
	return nil
}

func loadRequiredTagGroups(ctx context.Context, index map[int64]*category.Category) error {
	type rtg struct {
		CategoryID int64   `db:"category_id"`
		MinCount   int     `db:"min_count"`
		Name       *string `db:"name"`
	}
	rows, err := db.Select[rtg](ctx, `select r.category_id, r.min_count, g.name from category_required_tag_groups r
		left join tag_groups g on g.id = r.tag_group_id order by r."order" asc`)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if c := index[r.CategoryID]; c != nil {
			g := category.RequiredTagGroup{MinCount: r.MinCount}
			if r.Name != nil {
				g.Name = *r.Name
			}
			c.RequiredTagGroups = append(c.RequiredTagGroups, g)
		}
	}
	return nil
}

// loadCustomFields is Category.preload_custom_fields: a field with a value
// is removed and re-added, so it moves to the end, as in the reference hash.
func loadCustomFields(ctx context.Context, index map[int64]*category.Category) error {
	type cf struct {
		CategoryID int64   `db:"category_id"`
		Name       string  `db:"name"`
		Value      *string `db:"value"`
	}
	rows, err := db.Select[cf](ctx, `select category_id, name, value from category_custom_fields where name in (?) order by id`,
		db.In(PreloadedCustomFields))
	if err != nil {
		return err
	}
	for _, r := range rows {
		c := index[r.CategoryID]
		if c == nil {
			continue
		}
		for i, f := range c.CustomFields {
			if f.Name == r.Name && f.Value == nil {
				c.CustomFields = append(append(c.CustomFields[:i:i], c.CustomFields[i+1:]...), category.CustomField{Name: r.Name, Value: r.Value})
				break
			}
		}
	}
	return nil
}
