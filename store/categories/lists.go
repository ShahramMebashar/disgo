package categories

import (
	"context"

	"go.laravel.com/db"

	"app/domain/category"
)

const forListsSQL = `select c.id, c.name, c.color, c.slug, c.description, c.topic_id, c.read_restricted,
	coalesce(c.parent_category_id, 0) as parent_category_id, c.position, c.sort_order, c.sort_ascending,
	c.default_view, c.default_top_period, u.id as logo_id, u.url as logo_url, u.width as logo_width,
	u.height as logo_height, u.extension as logo_extension
	from categories c left join uploads u on u.id = c.uploaded_logo_id order by c.position, c.id`

// ListCategory is a category as topic lists read it: the row's list
// columns, its logo's extension and whether it has subcategories.
type ListCategory struct {
	category.Category
	// LogoExtension is the uploaded logo's extension ("" without a logo).
	LogoExtension string
	// HasChildren is Category#has_children?.
	HasChildren bool
}

type listRow struct {
	category.Category
	LogoID        *int64  `db:"logo_id"`
	LogoURL       *string `db:"logo_url"`
	LogoWidth     *int    `db:"logo_width"`
	LogoHeight    *int    `db:"logo_height"`
	LogoExtension *string `db:"logo_extension"`
}

// ForLists reads every category with the columns topic lists use, in one
// uncached query: lists are not cached, so neither is what filters them.
func ForLists(ctx context.Context) ([]ListCategory, error) {
	rows, err := db.Select[listRow](ctx, forListsSQL)
	if err != nil {
		return nil, err
	}
	parents := map[int64]bool{}
	for _, r := range rows {
		if r.ParentCategoryID != 0 {
			parents[r.ParentCategoryID] = true
		}
	}
	out := make([]ListCategory, len(rows))
	for i, r := range rows {
		c := ListCategory{Category: r.Category, HasChildren: parents[r.ID]}
		if r.LogoID != nil && r.LogoURL != nil {
			c.UploadedLogo = &category.Upload{ID: *r.LogoID, URL: *r.LogoURL, Width: r.LogoWidth, Height: r.LogoHeight}
			if r.LogoExtension != nil {
				c.LogoExtension = *r.LogoExtension
			}
		}
		out[i] = c
	}
	return out, nil
}
