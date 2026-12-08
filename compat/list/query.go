// Derived from Discourse app/controllers/list_controller.rb (the filter and top_<period> actions, construct_url_with, page_params) and lib/topic_query.rb (default_results, latest_results, list_top_for, remove_muted_categories, apply_shared_drafts) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/anoncache"
	"app/domain/category"
	"app/domain/rbconv"
	"app/domain/topicquery"
	"app/store/topics"
)

// nowFunc and topPeriodFull are swapped by nothing but kept as seams for
// the time-relative filters (before, bumped_before) and the period check.
var (
	nowFunc       = time.Now
	topPeriodFull = topics.TopPeriodFull
)

// urlOptions are list_opts as construct_url_with merges them: the
// request's options with the action's, in a stable order.
type urlOptions []topicquery.Param

func (u *urlOptions) set(key, value string) {
	for i := range *u {
		if (*u)[i].Key == key {
			(*u)[i] = topicquery.Param{Key: key, Value: value}
			return
		}
	}
	*u = append(*u, topicquery.Param{Key: key, Value: value})
}

func (u *urlOptions) remove(key string) {
	out := (*u)[:0]
	for _, p := range *u {
		if p.Key != key {
			out = append(out, p)
		}
	}
	*u = out
}

func (u urlOptions) get(key string) (string, bool) {
	for _, p := range u {
		if p.Key == key && p.Values == nil {
			return p.Value, true
		}
	}
	return "", false
}

// listCategoryID is get_category_id(options[:category]): the action's
// category, else the category option (an id, or a top-level slug).
func (h *handler) listCategoryID(opts urlOptions) int64 {
	if h.category != nil {
		return h.category.ID
	}
	v, ok := opts.get("category")
	if !ok || strings.TrimSpace(v) == "" {
		return 0
	}
	if id := rbconv.ToI(v); id != 0 {
		return id
	}
	for _, c := range h.cats.All {
		if c.Slug == v && c.ParentCategoryID == 0 {
			return c.ID
		}
	}
	return 0
}

// baseQuery is default_results for the options: the anonymous visitor's
// visible, allowed topics, the category and the request's filters.
func (h *handler) baseQuery(opts urlOptions, perPage int) topics.ListQuery {
	q := topics.ListQuery{
		AllowedCategoryIDs: h.allowedCategoryIDs(), NoSubcategories: h.a.none || h.opts.NoSubcategories,
		ShowDefinitions: h.s.Bool("show_category_definitions_in_topic_lists"), Visible: true,
		UncategorizedID: h.s.Int("uncategorized_category_id"), PerPage: perPage, Page: h.opts.Page,
		Before: h.opts.Before, BumpedBefore: h.opts.BumpedBefore, Status: h.opts.Status,
		MinPosts: h.opts.MinPosts, MaxPosts: h.opts.MaxPosts, TopicIDs: h.opts.TopicIDs, Now: nowFunc(),
	}
	if id := h.listCategoryID(opts); id != 0 {
		q.CategoryID, q.CategoryIDs = id, h.cats.SubcategoryIDs(id, int(h.s.Int("max_category_nesting")))
	}
	if topicquery.ValidSearchTerm(h.opts.Search, int(h.s.Int("min_search_term_length"))) {
		q.Search, q.TSConfig = h.opts.Search, topicquery.TSConfig(h.s.String("default_locale"))
		q.Unaccent = h.s.Bool("search_ignore_accents")
	}
	// watching_first_post_filter is none without a user; other states need one.
	q.None = h.opts.State == "watching_first_post"
	h.removeMuted(&q)
	return q
}

// removeMuted is remove_muted_categories for an anonymous visitor.
func (h *handler) removeMuted(q *topics.ListQuery) {
	if h.s.Bool("mute_all_categories_by_default") {
		var ids []int64
		for _, name := range []string{"default_categories_watching", "default_categories_tracking",
			"default_categories_watching_first_post", "default_categories_normal"} {
			for _, v := range strings.Split(h.s.String(name), "|") {
				if v != "" {
					ids = append(ids, rbconv.ToI(v))
				}
			}
		}
		if q.CategoryID != 0 && !containsID(ids, q.CategoryID) {
			ids = append(ids, q.CategoryID)
		}
		q.OnlyCategoryIDs = ids
		return
	}
	for _, v := range strings.Split(h.s.String("default_categories_muted"), "|") {
		if id := rbconv.ToI(v); v != "" && id != q.CategoryID {
			q.MutedCategoryIDs = append(q.MutedCategoryIDs, id)
		}
	}
}

func containsID(ids []int64, id int64) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// latest is the latest filter action (list_controller.rb:58-125) with
// TopicQuery#list_latest.
func (h *handler) latest() (*web.Response, error) {
	q, opts, err := h.latestQuery()
	if err != nil {
		return nil, err
	}
	return h.respond(q, opts, "latest", "")
}

// latestQuery is TopicQuery#list_latest's query for the request's options.
func (h *handler) latestQuery() (topics.ListQuery, urlOptions, error) {
	if err := h.ensureCategories(); err != nil {
		return topics.ListQuery{}, nil, err
	}
	opts := urlOptions(append([]topicquery.Param(nil), h.opts.Params()...))
	if h.category != nil {
		opts.set("category", strconv.FormatInt(h.category.ID, 10))
	}
	if h.a.none {
		opts.set("no_subcategories", "true")
	}
	if _, ok := opts.get("category"); !ok && !h.s.Bool("show_category_definitions_in_topic_lists") {
		opts.set("no_definitions", "true")
	}
	perPage := h.opts.PerPage
	if perPage == 0 {
		perPage = topicquery.DefaultPerPage
	}
	q := h.baseQuery(opts, perPage)
	_, q.NoDefinitions = opts.get("no_definitions")
	q.Order = h.ordering(q.CategoryID)
	q.Pinning = topicquery.AppliesPinning(h.opts.Order)
	if v := h.s.String("shared_drafts_category"); v != "" && !h.g.CanSeeSharedDraft() { // apply_shared_drafts
		q.SharedDraftsCategoryID = rbconv.ToI(v)
	}
	return q, opts, nil
}

// ordering is apply_ordering for the latest list: the request's order, or
// the category's default sort order.
func (h *handler) ordering(categoryID int64) topicquery.Ordering {
	order, ascending := h.opts.Order, h.opts.Ascending
	if order == "" && categoryID != 0 {
		if c := h.byID(categoryID); c != nil && c.SortOrder != nil && *c.SortOrder != "" {
			order, ascending = *c.SortOrder, "false"
			if c.SortAscending != nil && *c.SortAscending {
				ascending = "true"
			}
		}
	}
	return topicquery.Order(order, ascending, false)
}

// top is top_<period> with TopicQuery#list_top_for.
func (h *handler) top(period string) (*web.Response, error) {
	q, opts, err := h.topQuery(period)
	if err != nil {
		return nil, err
	}
	return h.respond(q, opts, "top", period)
}

// topQuery is TopicQuery#list_top_for(period)'s query for the request's options.
func (h *handler) topQuery(period string) (topics.ListQuery, urlOptions, error) {
	if err := h.ensureCategories(); err != nil {
		return topics.ListQuery{}, nil, err
	}
	opts := urlOptions(append([]topicquery.Param(nil), h.opts.Params()...))
	if h.category != nil {
		opts.set("category", strconv.FormatInt(h.category.ID, 10))
	}
	if h.a.none {
		opts.set("no_subcategories", "true")
	}
	perPage := h.opts.PerPage
	if perPage == 0 {
		perPage = int(h.s.Int("topics_per_period_in_top_page"))
		opts.set("per_page", strconv.Itoa(perPage))
	}
	q := h.baseQuery(opts, perPage)
	q.TopPeriod = period
	return q, opts, nil
}

// respond loads the list and answers it (respond_with_list).
func (h *handler) respond(q topics.ListQuery, opts urlOptions, filter, period string) (*web.Response, error) {
	anoncache.ExpiresIn(h.r, time.Minute)
	l, err := h.load(q, opts, filter, period)
	if err != nil {
		return nil, err
	}
	if h.json {
		return h.respondJSON(l)
	}
	return h.respondHTML(l)
}

// load runs the list query and looks up what the list serializes.
func (h *handler) load(q topics.ListQuery, opts urlOptions, filter, period string) (*topicList, error) {
	ctx := h.r.Context()
	if q.Search != "" { // TopicQuery's before_first_keyword_search
		if err := h.rateLimitSearch(); err != nil {
			return nil, err
		}
	}
	rows, err := topics.List(ctx, q)
	if err != nil {
		return nil, err
	}
	l := &topicList{filter: filter, forPeriod: period, perPage: q.PerPage, topics: rows, categoryID: q.CategoryID}
	if err := topics.Extras(ctx, l.topics); err != nil {
		return nil, err
	}
	l.topics = h.visible(l.topics)
	if err := l.load(ctx, h.s.String("default_locale")); err != nil {
		return nil, err
	}
	l.moreTopicsURL = h.pageURL(opts, h.opts.Page+1)
	prev := 0
	if h.opts.Page > 1 {
		prev = h.opts.Page - 1
	}
	l.prevTopicsURL = h.pageURL(opts, prev)
	return l, nil
}

// visible drops any topic the guardian would not list. The SQL already
// applies the reference's filters; this keeps a gap in them from leaking.
func (h *handler) visible(list []topics.ListTopic) []topics.ListTopic {
	byID := h.cats.Map
	out := list[:0]
	for i := range list {
		var c *category.Category
		if list[i].CategoryID != nil {
			if cat, ok := byID[*list[i].CategoryID]; ok {
				c = &cat
			}
		}
		if h.g.CanDiscoverTopic(list[i].Facts(c)) {
			out = append(out, list[i])
		}
	}
	return out
}

// pageURL is construct_url_with: the action's path with the list options
// and page (0 drops it), as JSON then without the ".json" before a query.
func (h *handler) pageURL(opts urlOptions, page int) string {
	u := append(urlOptions(nil), opts...)
	if h.category != nil {
		u.remove("category") // page_params carries the slug path
	}
	if q := h.r.URL.Query(); q.Get("period") != "" {
		u.set("period", q.Get("period"))
	}
	if page > 0 {
		u.set("page", strconv.Itoa(page))
	} else {
		u.remove("page")
	}
	path := h.actionPath() + ".json"
	if qs := topicquery.QueryString(u); qs != "" {
		path += "?" + qs
	}
	return strings.Replace(path, ".json?", "?", 1)
}

// actionPath is "#{action_name}_path" without a format.
func (h *handler) actionPath() string {
	if h.category == nil {
		return "/" + h.a.name
	}
	base := h.categoryURL(h.category)
	suffix := strings.TrimPrefix(h.a.name, "category_")
	if s, ok := strings.CutPrefix(suffix, "none_"); ok {
		base, suffix = base+"/none", s
	}
	if suffix == "default" {
		return base
	}
	return base + "/l/" + suffix
}
