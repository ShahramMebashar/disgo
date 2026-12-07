// Derived from Discourse app/controllers/list_controller.rb (set_category, category_redirect_url), app/models/category.rb (find_by_slug_path_with_id, find_by_slug_path, subcategory_ids, url) and config/routes.rb (the c/*category_slug_path_with_id scope) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"

	compatcategory "app/compat/category"
	"app/compat/exceptions"
	"app/compat/layout"
	"app/domain/category"
	"app/store/categories"
)

var (
	nonePeriodRe = regexp.MustCompile(`^(.+)/none/l/top/(all|yearly|quarterly|monthly|weekly|daily)$`)
	periodRe     = regexp.MustCompile(`^(.+)/l/top/(all|yearly|quarterly|monthly|weekly|daily)$`)
	noneFilterRe = regexp.MustCompile(`^(.+)/none/l/([a-z]+)$`)
	filterRe     = regexp.MustCompile(`^(.+)/l/([a-z]+)$`)
	digitsRe     = regexp.MustCompile(`^\d+$`)
)

// Category is the c/*category_slug_path_with_id route scope: it matches
// the path's suffix in the order of config/routes.rb.
func Category(r *web.Request) *web.Response {
	rest, isJSON := strings.CutSuffix(r.PathValue("path"), ".json")
	if strings.HasSuffix(rest, ".rss") {
		return exceptions.NotFound(r) // list#category_feed is not ported yet
	}
	if p, ok := strings.CutSuffix(rest, "/none"); ok {
		return serve(r, action{name: "category_none_default", slugPath: p, none: true})
	}
	// The period routes redirect to the path the reference builds,
	// "/none/l/top?period=" and "/l/top?period=" from the site root.
	if m := nonePeriodRe.FindStringSubmatch(rest); m != nil {
		return redirect(r, "/none/l/top?period="+m[2])
	}
	if m := periodRe.FindStringSubmatch(rest); m != nil {
		return redirect(r, "/l/top?period="+m[2])
	}
	if m := noneFilterRe.FindStringSubmatch(rest); m != nil && slices.Contains(filters, m[2]) {
		return serve(r, action{name: "category_none_" + m[2], filter: m[2], slugPath: m[1], none: true})
	}
	if m := filterRe.FindStringSubmatch(rest); m != nil && slices.Contains(filters, m[2]) {
		return serve(r, action{name: "category_" + m[2], filter: m[2], slugPath: m[1]})
	}
	if p, ok := strings.CutSuffix(rest, "/all"); ok && !isJSON {
		return serve(r, action{name: "category_default", slugPath: p})
	}
	if strings.HasSuffix(rest, "/subcategories") || strings.HasSuffix(rest, "/all") {
		return exceptions.NotFound(r) // categories#index is Task 10; /all is HTML only
	}
	if rest == "" {
		return exceptions.NotFound(r)
	}
	return serve(r, action{name: "category_default", slugPath: rest})
}

// setCategory is set_category: the category the path names, a 404 (or
// 403 with detailed_404) when it is missing or hidden, a 301 to the
// canonical path when the slug is wrong. A category default action then
// takes its list filter from default_view.
func (h *handler) setCategory() *web.Response {
	var err error
	if h.cats, err = categories.ForLists(h.r.Context()); err != nil {
		return web.Fail(err)
	}
	c := h.findBySlugPathWithID(h.a.slugPath)
	if c == nil {
		return h.fail(exceptions.Options{}) // permalinks are not ported
	}
	if !h.g.CanSeeCategory(c.Category) {
		if h.s.Bool("detailed_404") {
			return h.fail(exceptions.Options{Status: http.StatusForbidden})
		}
		return h.fail(exceptions.Options{})
	}
	h.category = c
	if res := h.slugRedirect(c); res != nil {
		return res
	}
	if h.a.name == "category_default" || h.a.name == "category_none_default" {
		h.a.filter = "latest" // category_default_view
		if v := c.DefaultView; v != nil && slices.Contains(anonymousListFilters, *v) && *v != "hot" {
			h.a.filter = *v
		}
	}
	return nil
}

// slugRedirect is set_category's 301 to the canonical slug path (keeping
// the rest of the path and the query), nil when the slug is right.
func (h *handler) slugRedirect(c *categories.ListCategory) *web.Response {
	current := h.a.slugPath
	if h.s.String("slug_generation_method") == "encoded" {
		parts := strings.Split(current, "/")
		for i, p := range parts {
			parts[i] = url.QueryEscape(p)
		}
		current = strings.Join(parts, "/")
	}
	real := strings.TrimPrefix(h.categoryURL(c), "/c/")
	if unescape(current) == unescape(real) {
		return nil
	}
	rest, ok := strings.CutPrefix(h.r.URL.Path, "/c/"+h.a.slugPath)
	if !ok {
		rest = ""
	}
	target := "/c/" + real + rest
	if h.r.URL.RawQuery != "" {
		target += "?" + h.r.URL.RawQuery
	}
	res := redirect(h.r, target).WithHeader("Cache-Control", "no-cache, no-store")
	for _, hd := range layout.DefaultHeaders(h.a.route()) {
		res = res.WithHeader(hd[0], hd[1])
	}
	return res
}

// unescape is CGI.unescape.
func unescape(s string) string {
	u, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}
	return u
}

// findBySlugPathWithID is Category.find_by_slug_path_with_id.
func (h *handler) findBySlugPathWithID(path string) *categories.ListCategory {
	parts := strings.Split(path, "/")
	if last := parts[len(parts)-1]; digitsRe.MatchString(last) {
		id, _ := strconv.ParseInt(last, 10, 64)
		return h.byID(id)
	}
	if len(parts) == 0 || len(parts) > int(h.s.Int("max_category_nesting")) {
		return nil
	}
	var parent int64
	var found *categories.ListCategory
	for _, slug := range parts {
		slug = url.QueryEscape(strings.ToLower(slug))
		found = nil
		for i := range h.cats {
			c := &h.cats[i]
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

func (h *handler) byID(id int64) *categories.ListCategory {
	for i := range h.cats {
		if h.cats[i].ID == id {
			return &h.cats[i]
		}
	}
	return nil
}

func (h *handler) categoryMap() map[int64]category.Category {
	m := make(map[int64]category.Category, len(h.cats))
	for _, c := range h.cats {
		m[c.ID] = c.Category
	}
	return m
}

// categoryURL is Category#url.
func (h *handler) categoryURL(c *categories.ListCategory) string {
	return compatcategory.URL(c.Category, h.categoryMap())
}

// subcategoryIDs is Category.subcategory_ids: the category and its
// descendants down to max_category_nesting levels.
func (h *handler) subcategoryIDs(id int64) []int64 {
	ids := []int64{id}
	level := []int64{id}
	for depth := 1; depth < int(h.s.Int("max_category_nesting")) && len(level) > 0; depth++ {
		var next []int64
		for _, c := range h.cats {
			if slices.Contains(level, c.ParentCategoryID) && c.ParentCategoryID != 0 && !slices.Contains(ids, c.ID) {
				next = append(next, c.ID)
			}
		}
		ids, level = append(ids, next...), next
	}
	return ids
}

// allowedCategoryIDs is guardian.allowed_category_ids.
func (h *handler) allowedCategoryIDs() []int64 {
	all := make([]category.Category, len(h.cats))
	for i, c := range h.cats {
		all[i] = c.Category
	}
	return h.g.AllowedCategoryIDs(all)
}

// ensureCategories loads the categories for an uncategorized list.
func (h *handler) ensureCategories() error {
	if h.cats != nil {
		return nil
	}
	var err error
	h.cats, err = categories.ForLists(h.r.Context())
	return err
}
