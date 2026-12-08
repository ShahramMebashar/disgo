// Derived from Discourse app/controllers/categories_controller.rb (index, categories_and_latest, categories_and_top, fetch_category_list, topics_per_page, preload_topic_list, fetch_topic_list), app/models/category_list.rb and config/routes.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package categories ports Discourse's CategoriesController for anonymous
// visitors: the categories page (JSON and HTML with the categories_list
// preload), a parent's subcategories, and the categories with the latest
// or top topics.
package categories

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/anoncache"
	compatcategory "app/compat/category"
	"app/compat/exceptions"
	"app/compat/layout"
	"app/compat/list"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/category"
	"app/domain/categorylist"
	"app/domain/guardian"
	"app/domain/rbconv"
	"app/domain/settings"
	"app/store/categories"
	"app/store/topics"
)

// handler is one request to a categories action.
type handler struct {
	r     *web.Request
	route string
	s     *settings.Settings
	g     *guardian.Guardian
	json  bool
	cats  *categories.Lists
	// parentID is params[:parent_category_id] or the slug path's category.
	parentID int64
	parent   *category.Category
	// featured are the featured topics loadFeatured kept, by id.
	featured map[int64]*topics.FeaturedTopic
}

// Index is categories#index: /categories(.json).
func Index(r *web.Request) *web.Response { return serve(r, "index", "", "") }

// unportedActions are the categories/<name> routes config/routes.rb
// matches before categories/:parent_category_id.
var unportedActions = []string{"find", "types", "hierarchical_search"}

// Parent is categories#index routed as categories/:parent_category_id.
func Parent(r *web.Request) *web.Response {
	parent, _ := strings.CutSuffix(r.PathValue("parent"), ".json")
	if slices.Contains(unportedActions, parent) {
		return exceptions.NotFound(r)
	}
	return serve(r, "index", parent, "")
}

// Subcategories is categories#index routed as
// c/*category_slug_path_with_id/subcategories.
func Subcategories(r *web.Request, slugPath string) *web.Response {
	return serve(r, "index", "", slugPath)
}

// CategoriesAndLatest is categories#categories_and_latest.
func CategoriesAndLatest(r *web.Request) *web.Response {
	return serve(r, "categories_and_latest", "", "")
}

// CategoriesAndTop is categories#categories_and_top.
func CategoriesAndTop(r *web.Request) *web.Response { return serve(r, "categories_and_top", "", "") }

func serve(r *web.Request, action, parentParam, slugPath string) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	h := &handler{r: r, route: "categories/" + action, s: s, g: guardian.New(guardian.Anonymous(s), s),
		json: request.FormatJSON(r)}
	if h.g.LoginRequired() { // redirect_to_login_if_required: format.json? || xhr?
		if h.json || request.XHR(r) {
			return exceptions.Respond(r, exceptions.Options{Route: h.route, NotLoggedIn: true})
		}
		return compatsite.RedirectToLogin(r)
	}
	anoncache.ExpiresIn(r, time.Minute) // discourse_expires_in 1.minute
	if h.cats, err = categories.ForLists(r.Context()); err != nil {
		return web.Fail(err)
	}
	h.findParent(parentParam, slugPath)
	l, err := h.categoryList()
	if err != nil {
		return web.Fail(err)
	}
	switch action {
	case "categories_and_latest":
		return h.andTopics(l, "latest")
	case "categories_and_top":
		return h.andTopics(l, "top")
	}
	if h.json {
		return h.respondJSON(l)
	}
	return h.respondHTML(l)
}

// findParent is fetch_category_list's parent_category: by slug or id from
// params[:parent_category_id], else by the slug path.
func (h *handler) findParent(parentParam, slugPath string) {
	if parentParam == "" {
		parentParam = h.r.URL.Query().Get("parent_category_id")
	}
	var c *categories.ListCategory
	switch {
	case strings.TrimSpace(parentParam) != "":
		if c = h.cats.FindBySlug(parentParam); c == nil {
			c = h.cats.ByID(rbconv.ToI(parentParam))
		}
	case slugPath != "":
		c = h.cats.FindBySlugPathWithID(slugPath, int(h.s.Int("max_category_nesting")))
	}
	if c != nil {
		h.parentID, h.parent = c.ID, h.cats.Full(c.ID)
	}
}

// pageStyles are the page styles whose category list includes topics.
var (
	desktopTopicStyles = []string{"categories_with_featured_topics", "subcategories_with_featured_topics",
		"categories_boxes_with_topics", "categories_with_top_topics"}
	mobileTopicStyles = []string{"categories_with_featured_topics", "categories_boxes_with_topics",
		"subcategories_with_featured_topics"}
)

// categoryList is fetch_category_list: CategoryList.new(guardian, options).
func (h *handler) categoryList() (*categorylist.List, error) {
	q := h.r.URL.Query()
	desktop, mobile := h.s.String("desktop_category_page_style"), h.s.String("mobile_category_page_style")
	_, includeTopics := q["include_topics"] // any value is truthy
	includeTopics = includeTopics || (h.parent != nil && h.parent.SubcategoryListStyle != nil &&
		strings.HasSuffix(*h.parent.SubcategoryListStyle, "with_featured_topics")) ||
		slices.Contains(desktopTopicStyles, desktop) || slices.Contains(mobileTopicStyles, mobile)
	page := 1
	if q.Has("page") {
		page = int(rbconv.ToI(q.Get("page")))
	}
	o := categorylist.Options{
		ParentCategoryID: h.parentID, IncludeTopics: includeTopics, Page: page,
		IncludeSubcategories: desktop == "subcategories_with_featured_topics" || mobile == "subcategories_with_featured_topics" ||
			q.Get("include_subcategories") == "true",
		AllowUncategorized: h.s.Bool("allow_uncategorized_topics"), UncategorizedID: h.s.Int("uncategorized_category_id"),
		Levels: categorylist.AnonymousLevels(ids(h.s, "default_categories_watching"), ids(h.s, "default_categories_tracking"),
			ids(h.s, "default_categories_watching_first_post"), ids(h.s, "default_categories_normal"),
			ids(h.s, "default_categories_muted")),
		DefaultLevel: categorylist.LevelRegular,
	}
	if h.s.Bool("mute_all_categories_by_default") {
		o.DefaultLevel = categorylist.LevelMuted
	}
	ctx := h.r.Context()
	orderedIDs, err := categories.Ordered(ctx, h.g, h.parentID, h.s.Bool("fixed_category_positions"))
	if err != nil {
		return nil, err
	}
	ordered := make([]category.Category, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		if c := h.cats.Full(id); c != nil {
			ordered = append(ordered, *c)
		}
	}
	all := make([]category.Category, 0, len(h.cats.All))
	for _, c := range h.cats.All {
		if full := h.cats.Full(c.ID); full != nil {
			all = append(all, *full)
		}
	}
	return categorylist.Build(h.g, o, ordered, all, h.loadFeatured)
}

// loadFeatured runs relevant_topics_query and keeps the rows for the
// serializer, then answers the visible topic ids per category.
func (h *handler) loadFeatured(categoryIDs []int64) (map[int64][]int64, error) {
	rows, err := topics.Featured(h.r.Context(), h.g, categoryIDs)
	if err != nil {
		return nil, err
	}
	h.featured = map[int64]*topics.FeaturedTopic{}
	out := map[int64][]int64{}
	for i := range rows {
		t := &rows[i]
		var c *category.Category
		if t.CategoryID != nil {
			if cat, ok := h.cats.Map[*t.CategoryID]; ok {
				c = &cat
			}
		}
		// The SQL applies the reference's filters; this keeps a gap in them from leaking.
		if !h.g.CanDiscoverTopic(t.Facts(c)) {
			continue
		}
		h.featured[t.ID] = t
		out[t.FeaturedCategoryID] = append(out[t.FeaturedCategoryID], t.ID)
	}
	return out, nil
}

func ids(s *settings.Settings, name string) []int64 {
	var out []int64
	for _, v := range strings.Split(s.String(name), "|") {
		if v != "" {
			out = append(out, rbconv.ToI(v))
		}
	}
	return out
}

// serializer looks up the listed topics' last posters (one query) for the
// category list serializers.
func (h *handler) serializer(l *categorylist.List) (*serializer, error) {
	var userIDs []int64
	var walk func([]*categorylist.Item)
	walk = func(items []*categorylist.Item) {
		for _, it := range items {
			for _, id := range it.TopicIDs {
				if t := h.featured[id]; t != nil && t.LastPostUserID != nil && !slices.Contains(userIDs, *t.LastPostUserID) {
					userIDs = append(userIDs, *t.LastPostUserID)
				}
			}
			walk(it.SubcategoryList)
		}
	}
	walk(l.Categories)
	posters, err := topics.Posters(h.r.Context(), userIDs)
	if err != nil {
		return nil, err
	}
	return &serializer{category: compatcategory.Context{Settings: h.s, Locale: h.s.String("default_locale")},
		topics: list.NewSerializer(h.r, h.s), featured: h.featured, posters: posters}, nil
}

// topicsPerPage is CategoriesController#topics_per_page.
func (h *handler) topicsPerPage() int {
	if n := int(h.s.Int("categories_topics")); n > 0 {
		return n
	}
	count := 0
	for _, c := range h.cats.All {
		if c.ParentCategoryID == 0 && h.g.CanSeeCategory(c.Category) {
			count++
		}
	}
	return min(max(int(1.5*float64(count)), 5), 100)
}

// topicList is fetch_topic_list for a page style (categories_and_<filter>_topics
// and categories_and_latest_topics_created_date); nil for other styles and
// for hot, which is not ported yet.
func (h *handler) topicList(style string) (*list.TopicList, *web.Response) {
	order := ""
	if h.s.String("desktop_category_page_style") == "categories_and_latest_topics_created_date" {
		order = "created"
	}
	switch style {
	case "categories_and_latest_topics", "categories_and_latest_topics_created_date":
		return list.CategoryTopics(h.r, h.s, h.cats, h.route, "latest", h.topicsPerPage(), order, list.MoreURL("latest", order))
	case "categories_and_top_topics":
		return list.CategoryTopics(h.r, h.s, h.cats, h.route, "top", h.topicsPerPage(), order, list.MoreURL("top", ""))
	}
	return nil, nil
}

// andTopics is categories_and_topics: the category list and the filter's
// topic list in one document, always JSON.
func (h *handler) andTopics(l *categorylist.List, filter string) *web.Response {
	t, res := h.topicList("categories_and_" + filter + "_topics")
	if res != nil {
		return res
	}
	z, err := h.serializer(l)
	if err != nil {
		return web.Fail(err)
	}
	body, err := z.andTopicsJSON(l, t)
	if err != nil {
		return web.Fail(err)
	}
	return h.jsonResponse(body)
}

func (h *handler) respondJSON(l *categorylist.List) *web.Response {
	z, err := h.serializer(l)
	if err != nil {
		return web.Fail(err)
	}
	body, err := z.listJSON(l)
	if err != nil {
		return web.Fail(err)
	}
	return h.jsonResponse(body)
}

func (h *handler) jsonResponse(body []byte) *web.Response {
	res := web.Text(string(body))
	for _, hd := range layout.DefaultHeaders(h.route) {
		res = res.WithHeader(hd[0], hd[1])
	}
	res = res.WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	return request.Finish(res, h.s)
}
