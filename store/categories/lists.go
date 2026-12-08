package categories

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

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

// VersionSQL fingerprints every row Load and ForLists read: the categories
// rows hashed whole (a raw UPDATE need not touch updated_at), their
// definition topics' slugs, their uploads, custom fields, form templates,
// required tag groups and the tag groups those name. site.DataVersion embeds
// it, so categories.All and ForLists miss on the same writes.
const VersionSQL = `select md5(concat_ws('|',
	(select md5(coalesce(string_agg(c::text, ',' order by c.id), '')) from categories c),
	(select md5(coalesce(string_agg(concat_ws(':', t.id, t.slug), ',' order by t.id), ''))
		from topics t where t.id in (select topic_id from categories)),
	(select md5(coalesce(string_agg(u::text, ',' order by u.id), '')) from uploads u
		where u.id in (select unnest(array[uploaded_logo_id, uploaded_logo_dark_id, uploaded_background_id,
			uploaded_background_dark_id]) from categories)),
	(select md5(coalesce(string_agg(f::text, ',' order by f.id), '')) from category_custom_fields f),
	(select md5(coalesce(string_agg(x::text, ',' order by x.id), '')) from category_form_templates x),
	(select md5(coalesce(string_agg(r::text, ',' order by r.id), '')) from category_required_tag_groups r),
	(select md5(coalesce(string_agg(g::text, ',' order by g.id), '')) from tag_groups g)))`

// Version is the current VersionSQL fingerprint.
func Version(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, FingerprintTimeout)
	defer cancel()
	return db.SelectOne[string](ctx, VersionSQL)
}

// FingerprintTimeout bounds a fingerprint query and the reload behind it:
// a reload holds a mutex every request for the same data waits on, so a
// slow database fails those requests instead of stalling them all.
const FingerprintTimeout = 10 * time.Second

// Lists is every category as topic lists read it, ordered by position, with
// its lookups. It is shared between requests: callers must not modify it.
type Lists struct {
	All []ListCategory
	// Map is every category by id, for category URLs.
	Map   map[int64]category.Category
	plain []category.Category
	index map[int64]int
	// full is every category with all its associations (Load), by id.
	full map[int64]*category.Category
}

// Full is the category with id and every association Load reads, nil
// without one.
func (l *Lists) Full(id int64) *category.Category { return l.full[id] }

// ByID is the category with id, nil without one.
func (l *Lists) ByID(id int64) *ListCategory {
	if i, ok := l.index[id]; ok {
		return &l.All[i]
	}
	return nil
}

// SubcategoryIDs is Category.subcategory_ids: the category and its
// descendants down to maxNesting levels (max_category_nesting).
func (l *Lists) SubcategoryIDs(id int64, maxNesting int) []int64 {
	ids := []int64{id}
	level := []int64{id}
	for depth := 1; depth < maxNesting && len(level) > 0; depth++ {
		var next []int64
		for _, c := range l.All {
			if c.ParentCategoryID != 0 && slices.Contains(level, c.ParentCategoryID) && !slices.Contains(ids, c.ID) {
				next = append(next, c.ID)
			}
		}
		ids, level = append(ids, next...), next
	}
	return ids
}

var digitsRe = regexp.MustCompile(`^\d+$`)

// FindBySlugPathWithID is Category.find_by_slug_path_with_id: a path
// ending in an id names that category, else its slugs walk down from the
// top level (at most maxNesting of them).
func (l *Lists) FindBySlugPathWithID(path string, maxNesting int) *ListCategory {
	parts := strings.Split(path, "/")
	if last := parts[len(parts)-1]; digitsRe.MatchString(last) {
		id, _ := strconv.ParseInt(last, 10, 64)
		return l.ByID(id)
	}
	if len(parts) > maxNesting {
		return nil
	}
	return l.findBySlugPath(parts)
}

// findBySlugPath is Category.find_by_slug_path: each slug a child of the
// one before, from the top level.
func (l *Lists) findBySlugPath(parts []string) *ListCategory {
	var parent int64
	var found *ListCategory
	for _, slug := range parts {
		slug = url.QueryEscape(strings.ToLower(slug))
		found = nil
		for i := range l.All {
			c := &l.All[i]
			if c.ParentCategoryID != parent {
				continue
			}
			if c.Slug == slug || (strings.HasPrefix(slug, strconv.FormatInt(c.ID, 10)+"-category")) {
				found = c
				break
			}
		}
		if found == nil {
			return nil
		}
		parent = found.ID
	}
	return found
}

// FindBySlug is Category.find_by_slug(slug): the top-level category with the slug.
func (l *Lists) FindBySlug(slug string) *ListCategory { return l.findBySlugPath([]string{slug}) }

// Categories is All without the list extras.
func (l *Lists) Categories() []category.Category { return l.plain }

type cachedLists struct {
	version string
	lists   *Lists
}

var (
	listsCache  atomic.Pointer[cachedLists]
	listsReload sync.Mutex
)

// ForLists is every category with the columns topic lists use, shared
// between requests and reloaded when their fingerprint changes (the
// reference reads them per request; Disgo caches them as Site does).
func ForLists(ctx context.Context) (*Lists, error) {
	version, err := Version(ctx)
	if err != nil {
		return nil, err
	}
	if c := listsCache.Load(); c != nil && c.version == version {
		return c.lists, nil
	}
	listsReload.Lock()
	defer listsReload.Unlock()
	if c := listsCache.Load(); c != nil && c.version == version {
		return c.lists, nil
	}
	loadCtx, cancel := context.WithTimeout(ctx, FingerprintTimeout)
	defer cancel()
	l, err := loadLists(loadCtx)
	if err != nil {
		return nil, err
	}
	// The version was read before the load: a write racing it leaves a
	// stale version the next request notices.
	listsCache.Store(&cachedLists{version: version, lists: l})
	return l, nil
}

// ForgetLists drops the shared categories, so the next list loads them afresh.
func ForgetLists() { listsCache.Store(nil) }

func loadLists(ctx context.Context) (*Lists, error) {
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
	full, err := Load(ctx)
	if err != nil {
		return nil, err
	}
	l := &Lists{All: out, Map: make(map[int64]category.Category, len(out)), plain: make([]category.Category, len(out)),
		index: make(map[int64]int, len(out)), full: make(map[int64]*category.Category, len(full))}
	for i, c := range out {
		l.Map[c.ID], l.plain[i], l.index[c.ID] = c.Category, c.Category, i
	}
	for i := range full {
		l.full[full[i].ID] = &full[i]
	}
	return l, nil
}
