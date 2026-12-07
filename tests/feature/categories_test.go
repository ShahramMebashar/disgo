package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/domain/guardian"
	"app/domain/settings"
	"app/store/categories"
	"app/tests"
)

func TestSecuredHidesReadRestrictedCategoriesFromAnon(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	seedSiteCategories(t, ctx)
	s := settings.New(settings.Defs, nil, nil)
	cond, args := categories.Secured(guardian.New(guardian.Anonymous(s), s))
	ids, err := db.Select[int64](ctx, `select id from categories where `+cond+` order by id`, args...)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids, []int64{1, 4}) {
		t.Fatalf("secured ids %v, want [1 4]", ids)
	}
}

// seedCategoryList is the list forum plus what the category page reads:
// category_featured_topics ranks (an unlisted and a deleted topic among
// them), the category stats columns, and a public category with a hostile
// name and description whose featured topic is the newest.
func seedCategoryList(t *testing.T, ctx context.Context) {
	t.Helper()
	seedLists(t, ctx)
	mustExec(t, ctx, `insert into categories (id, name, name_lower, slug, user_id, position, color, description, topic_id, read_restricted, created_at, updated_at) values
		(6, '<b>Hostile</b> & "q"', 'hostile', 'hostile', -1, 5, 'AB9364', '<p>Bold</p></noscript><script>alert(1)</script>', null, false, now(), now())`)
	mustExec(t, ctx, `insert into topics (id, title, fancy_title, slug, user_id, last_post_user_id, category_id, archetype, posts_count,
			created_at, updated_at, bumped_at, last_posted_at, visible) values
		(19, 'Newest hostile topic', 'Newest hostile topic', 'newest-hostile', 3, 2, 6, 'regular', 2, now() - interval '1 day', now(), now() - interval '30 seconds', now() - interval '30 seconds', true)`)
	mustExec(t, ctx, `insert into posts (id, user_id, topic_id, post_number, raw, cooked, created_at, updated_at, sort_order, last_version_at)
		values (19, 3, 19, 1, 'raw', '<p>raw</p>', now(), now(), 1, now())`)
	mustExec(t, ctx, `insert into category_featured_topics (category_id, topic_id, rank, created_at, updated_at) values
		(4, 12, 0, now(), now()), (4, 13, 1, now(), now()), (4, 11, 2, now(), now()), (4, 10, 3, now(), now()),
		(4, 16, 4, now(), now()), (4, 3, 5, now(), now()), (5, 17, 0, now(), now()), (3, 15, 0, now(), now()), (6, 19, 0, now(), now())`)
	mustExec(t, ctx, `update categories set topic_count = 5, topics_day = 1, topics_week = 2, topics_month = 3, topics_year = 4 where id = 4`)
	mustExec(t, ctx, `update categories set topic_count = 1, topics_day = 1, topics_week = 1, topics_month = 1, topics_year = 1 where id = 5`)
	mustExec(t, ctx, `update categories set topic_count = 9, topics_week = 9 where id = 3`)
}

type categoryListJSON struct {
	CategoryList struct {
		CanCreateCategory bool `json:"can_create_category"`
		Categories        []categoryJSON
	} `json:"category_list"`
}

type categoryJSON struct {
	ID                int64
	Name              string
	NotificationLevel *int    `json:"notification_level"`
	HasChildren       *bool   `json:"has_children"`
	SubcategoryCount  *int    `json:"subcategory_count"`
	SubcategoryIDs    []int64 `json:"subcategory_ids"`
	TopicsWeek        int     `json:"topics_week"`
	TopicsAllTime     int     `json:"topics_all_time"`
	Topics            []struct {
		ID         int64
		LastPoster struct{ Username string } `json:"last_poster"`
	}
	SubcategoryList []categoryJSON `json:"subcategory_list"`
}

func getCategories(t *testing.T, c *laraveltest.Client, path string) (categoryListJSON, string) {
	t.Helper()
	r := c.Get(path)
	r.AssertStatus(http.StatusOK)
	var l categoryListJSON
	if err := json.Unmarshal([]byte(r.Body), &l); err != nil {
		t.Fatalf("%s: %v\n%s", path, err, r.Body)
	}
	return l, r.Body
}

func (l categoryListJSON) ids() []int64 {
	var ids []int64
	for _, c := range l.CategoryList.Categories {
		ids = append(ids, c.ID)
	}
	return ids
}

func featuredIDs(c categoryJSON) []int64 {
	var ids []int64
	for _, tp := range c.Topics {
		ids = append(ids, tp.ID)
	}
	return ids
}

// parity:action:categories#index
// parity:route:GET /categories.:format
// parity:serializer:category_list_serializer
// parity:serializer:category_detailed_serializer
func TestCategoriesListsVisibleCategoriesWithFeaturedTopics(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	l, body := getCategories(t, c, "/categories.json")
	// Newest featured topic first; no staff category, no uncategorized
	// (allow_uncategorized_topics off), the subcategory folded into its parent.
	if got := l.ids(); !slices.Equal(got, []int64{6, 4}) {
		t.Fatalf("category ids %v", got)
	}
	g := l.CategoryList.Categories[1]
	if got := featuredIDs(g); !slices.Equal(got, []int64{11, 10, 16}) {
		t.Fatalf("featured %v (unlisted, deleted dropped; trimmed to num_featured_topics)", got)
	}
	assertGeneral(t, g)
	if g.Topics[2].LastPoster.Username != "bob" {
		t.Fatalf("last poster %+v", g.Topics[2])
	}
	if !strings.HasPrefix(body, `{"category_list":{"can_create_category":false,"can_create_topic":false,"categories":[{"id":6,"name":"<b>Hostile</b> & \"q\"",`) {
		t.Fatalf("head %.200s", body)
	}
	if !strings.Contains(body, `"topics_day":2,"topics_week":3,"topics_month":4,"topics_year":5,"topics_all_time":6,"subcategory_ids":[5],"uploaded_logo":null,`) {
		t.Fatalf("stats %s", body)
	}
	if h := l.CategoryList.Categories[0]; h.HasChildren == nil || *h.HasChildren || h.SubcategoryCount != nil || h.SubcategoryIDs == nil {
		t.Fatalf("hostile %+v", h)
	}
}

func assertGeneral(t *testing.T, g categoryJSON) {
	t.Helper()
	if g.TopicsWeek != 3 || g.TopicsAllTime != 6 || !slices.Equal(g.SubcategoryIDs, []int64{5}) ||
		g.HasChildren == nil || !*g.HasChildren || g.SubcategoryCount == nil || *g.SubcategoryCount != 1 ||
		g.NotificationLevel == nil || *g.NotificationLevel != 1 || g.SubcategoryList != nil {
		t.Fatalf("general %+v", g)
	}
}

func TestCategoriesIncludeSubcategoriesAndPages(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	l, _ := getCategories(t, c, "/categories.json?include_subcategories=true")
	if sub := l.CategoryList.Categories[1].SubcategoryList; len(sub) != 1 || sub[0].ID != 5 || !slices.Equal(featuredIDs(sub[0]), []int64{17}) {
		t.Fatalf("subcategory_list %+v", sub)
	}
	if l, _ = getCategories(t, c, "/categories.json?page=2"); len(l.CategoryList.Categories) != 0 {
		t.Fatalf("page 2 %v", l.ids())
	}
}

// parity:route:GET /c/*category_slug_path_with_id/subcategories
func TestCategoriesSubcategoriesOfAParent(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	for _, path := range []string{"/c/general/4/subcategories.json", "/c/general/subcategories.json", "/categories.json?parent_category_id=4"} {
		l, body := getCategories(t, c, path)
		if got := l.ids(); !slices.Equal(got, []int64{5}) || !strings.Contains(body, `"subcategory_ids":null`) {
			t.Fatalf("%s: %v %s", path, got, body)
		}
		if got := featuredIDs(l.CategoryList.Categories[0]); !slices.Equal(got, []int64{17}) {
			t.Fatalf("%s featured %v", path, got)
		}
	}
	// A hidden parent has no visible subcategories; an unknown one lists every category.
	if l, _ := getCategories(t, c, "/c/staff/3/subcategories.json"); len(l.CategoryList.Categories) != 0 {
		t.Fatalf("staff %v", l.ids())
	}
	if l, _ := getCategories(t, c, "/c/nope/99/subcategories.json"); !slices.Equal(l.ids(), []int64{6, 4}) {
		t.Fatalf("unknown parent %v", l.ids())
	}
}

// parity:action:categories#categories_and_latest
// parity:route:GET /categories_and_latest
func TestCategoriesAndLatest(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	r := c.Get("/categories_and_latest.json")
	r.AssertStatus(http.StatusOK)
	if got := r.Header.Get("X-Discourse-Route"); got != "categories/categories_and_latest" {
		t.Fatalf("route %q", got)
	}
	// Three visible top-level categories: 1.5 × 3 topics, at least 5.
	var l struct {
		CategoryList json.RawMessage `json:"category_list"`
		TopicList    struct {
			MoreTopicsURL string `json:"more_topics_url"`
			PerPage       int    `json:"per_page"`
			Topics        []struct{ ID int64 }
		} `json:"topic_list"`
		Users []struct{ ID int64 } `json:"users"`
	}
	if err := json.Unmarshal([]byte(r.Body), &l); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, tp := range l.TopicList.Topics {
		ids = append(ids, tp.ID)
	}
	if !slices.Equal(ids, []int64{10, 19, 16, 17, 18}) || l.TopicList.PerPage != 5 || l.TopicList.MoreTopicsURL != "/latest" {
		t.Fatalf("topic_list %v %+v", ids, l.TopicList)
	}
	if !strings.HasPrefix(r.Body, `{"category_list":{"can_create_category":false,`) ||
		!strings.Contains(r.Body, `]},"topic_list":{"can_create_topic":false,"filter":"latest","more_topics_url":"/latest","per_page":5,"top_tags":[],"topics":[`) ||
		!strings.Contains(r.Body, `"users":[{"id":1,"username":"admin1",`) || !strings.HasSuffix(r.Body, `"primary_groups":[]}`) {
		t.Fatalf("body %s", r.Body)
	}
	c.Get("/categories_and_latest.json?page=abc").AssertStatus(http.StatusBadRequest)
}

// parity:action:categories#categories_and_top
// parity:route:GET /categories_and_top
func TestCategoriesAndTop(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	mustExec(t, c.Context(), `insert into top_topics (topic_id, yearly_score, all_score) values (16, 5, 5), (17, 0, 9)`)
	r := c.Get("/categories_and_top.json")
	r.AssertStatus(http.StatusOK)
	if !strings.Contains(r.Body, `"topic_list":{"can_create_topic":false,"filter":"top","per_page":5,"top_tags":[],"topics":[{"fancy_title":"&lt;script&gt;alert(1)&lt;/script&gt; in a title :wave:","id":16,`) {
		t.Fatalf("body %s", r.Body)
	}
}

// parity:route:GET /categories
func TestCategoriesHTMLPreloadsCategoryList(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	seedFoundationTheme(t, c.Context())
	html := c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html")
	r := html.Get("/categories")
	r.AssertStatus(http.StatusOK)
	keys, values := preloadKeys(t, r.Body)
	if keys[0] != "categories_list" || !slices.Equal(keys[1:], anonPreloadKeys) {
		t.Fatalf("preload keys %v", keys)
	}
	if !strings.HasPrefix(values["categories_list"], `{"category_list":{"can_create_category":false,`) {
		t.Fatalf("categories_list %.200s", values["categories_list"])
	}
	body := r.Body
	for _, want := range []string{"<title>Categories - Disgo</title>",
		"<span itemprop='name'>&lt;b&gt;Hostile&lt;/b&gt; &amp; &quot;q&quot;</span>",
		"<div itemprop='description'><p>Bold</p>&lt;/noscript><script>alert(1)</script></div>",
		"<meta itemprop='url' content='/c/general/4'>", "<div title='5 Topics'>5</div>"} {
		if !strings.Contains(body, want) {
			t.Errorf("HTML lacks %s", want)
		}
	}
	if got := r.Header.Get("X-Discourse-Route"); got != "categories/index" {
		t.Fatalf("route %q", got)
	}

	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('desktop_category_page_style', 7, 'categories_and_latest_topics', now(), now())`)
	keys, values = preloadKeys(t, html.Get("/categories").Body)
	if !slices.Equal(keys[:2], []string{"categories_list", "topic_list"}) || !strings.Contains(values["topic_list"], `"more_topics_url":"/latest"`) {
		t.Fatalf("preload keys %v", keys)
	}
}

func TestCategoriesLoginRequired(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('login_required', 5, 't', now(), now())`)
	c.Get("/categories.json").AssertStatus(http.StatusForbidden)
	c.Get("/categories_and_latest.json").AssertStatus(http.StatusForbidden)
	c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/categories").AssertStatus(http.StatusFound)
}

// parity:route:GET /categories/:parent_category_id
func TestCategoriesParentByIDOrSlug(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	for _, path := range []string{"/categories/4.json", "/categories/general.json"} {
		if l, _ := getCategories(t, c, path); !slices.Equal(l.ids(), []int64{5}) {
			t.Fatalf("%s: %v", path, l.ids())
		}
	}
	c.Get("/categories/find.json").AssertStatus(http.StatusNotFound)
}

// A public subcategory of a restricted parent folds out of the top level
// like every subcategory, so /categories lists neither; the parent's
// children route lists it, and its topics stay listable.
func TestCategoriesPublicChildOfRestrictedParent(t *testing.T) {
	c := siteTest(t)
	seedCategoryList(t, c.Context())
	mustExec(t, c.Context(), `insert into categories (id, name, name_lower, slug, user_id, position, color, parent_category_id, read_restricted, created_at, updated_at)
		values (7, 'Public Under Staff', 'public under staff', 'public-under-staff', -1, 6, '12A89D', 3, false, now(), now())`)
	mustExec(t, c.Context(), `update topics set category_id = 7 where id = 15`)
	if l, _ := getCategories(t, c, "/categories.json"); !slices.Equal(l.ids(), []int64{6, 4}) {
		t.Fatalf("categories %v", l.ids())
	}
	if l, _ := getCategories(t, c, "/categories/3.json"); !slices.Equal(l.ids(), []int64{7}) {
		t.Fatalf("children of the restricted parent %v", l.ids())
	}
	if got := topicIDs(getList(t, c, "/latest.json")); !slices.Contains(got, 15) {
		t.Fatalf("latest %v lacks the public child's topic", got)
	}
}
