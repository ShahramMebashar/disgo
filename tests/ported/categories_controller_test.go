package ported_test

import (
	"strings"
	"testing"
)

// spec/requests/categories_controller_spec.rb, the anonymous examples of
// #index (the M1 action; /categories_and_latest is its sibling route).

// The spec's let!: an admin and a category.
func categoriesForum(t *testing.T) (*forum, int64) {
	f := newForum(t)
	return f, f.category("Category one", categoryOpts{})
}

func categoryByID(list any, id int64) map[string]any {
	a, _ := list.([]any)
	for _, x := range a {
		m, _ := x.(map[string]any)
		if n, _ := m["id"].(float64); int64(n) == id {
			return m
		}
	}
	return nil
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_CrawlerViewSubfolderURLs(t *testing.T) {
	t.Skip("subfolder installs are not supported before M11 (deployment)")
}

// "properly preloads topic list"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_PreloadsTheTopicList(t *testing.T) {
	f, _ := categoriesForum(t)
	f.setting("desktop_category_page_style", "categories_and_latest_topics")
	f.setting("categories_topics", "5")
	for range 5 {
		f.topic(topicOpts{})
	}
	body := f.c.WithHeader("User-Agent", browserUA).Get("/categories").AssertOK().Body
	pre := preloaded(t, body)
	if !strings.Contains(pre["topic_list"], `"more_topics_url":"/latest"`) {
		t.Fatalf("topic_list preload %q lacks more_topics_url /latest", truncate(pre["topic_list"]))
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_ChargesTheSearchLimitOnlyForTopicListLayouts(t *testing.T) {
	t.Skip("rate_limit_search!: with search (M6; M1-followups List options)")
}

// "does not build a topic list for crawlers"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_DoesNotBuildATopicListForCrawlers(t *testing.T) {
	f, _ := categoriesForum(t)
	f.setting("desktop_category_page_style", "categories_and_latest_topics")
	f.setting("categories_topics", "5")
	for range 5 {
		f.topic(topicOpts{title: "Featured crawler topic"})
	}
	body := f.c.WithHeader("User-Agent", "Googlebot").Get("/categories").AssertOK().Body
	if !strings.Contains(body, `<body class="crawler`) {
		t.Fatal("no body.crawler")
	}
	if strings.Contains(body, `data-preloaded`) {
		t.Fatal("the crawler view preloads data (a topic list was built)")
	}
}

// "Shows correct title if category list is set for homepage"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_TitleWhenCategoriesIsTheHomepage(t *testing.T) {
	f, _ := categoriesForum(t)
	f.setting("top_menu", "categories|latest")
	if title := htmlTitle(f.c.WithHeader("User-Agent", browserUA).Get("/").AssertOK().Body); title != siteTitle {
		t.Fatalf("title %q, want %q", title, siteTitle)
	}
	f.setting("short_site_description", "Official community")
	if title := htmlTitle(f.c.WithHeader("User-Agent", browserUA).Get("/").AssertOK().Body); title != siteTitle+" - Official community" {
		t.Fatalf("title %q", title)
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_LegacyCategoryPathsRedirect(t *testing.T) {
	t.Skip("the legacy /category/*path redirects and permalinks are not M1 routes (M1-followups Feeds and permalinks)")
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_RightResponseForANormalUser(t *testing.T) {
	t.Skip(loggedIn)
}

// "omits invisible topics with stale featured rows"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_OmitsInvisibleTopicsWithStaleFeaturedRows(t *testing.T) {
	f, cat := categoriesForum(t)
	topic := f.topic(topicOpts{category: cat})
	f.exec(`insert into category_featured_topics (category_id, topic_id, rank, created_at, updated_at) values (?, ?, 0, now(), now())`, cat, topic)
	f.exec(`update topics set visible = false where id = ?`, topic)
	j := decode(t, f.get("/categories.json?include_topics=true").AssertOK())
	c := categoryByID(dig(j, "category_list", "categories"), cat)
	if c == nil {
		t.Fatal("category missing")
	}
	if _, ok := c["topics"]; ok {
		t.Fatalf("topics present: %v", c["topics"])
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_NoSubcategoriesWithoutPermission(t *testing.T) {
	t.Skip(loggedIn)
}

// "excludes private subcategory counts for anonymous users"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_ExcludesPrivateSubcategoryCountsForAnonymousUsers(t *testing.T) {
	f, cat := categoriesForum(t)
	priv := f.category("Private sub", categoryOpts{parent: cat, readGroup: 1}) // admins
	for range 7 {
		f.topic(topicOpts{category: priv})
	}
	j := decode(t, f.get("/categories.json").AssertOK())
	c := categoryByID(dig(j, "category_list", "categories"), cat)
	if c == nil {
		t.Fatal("category missing")
	}
	for _, id := range ids(c["subcategory_ids"]) {
		if id == priv {
			t.Fatal("subcategory_ids include the private subcategory")
		}
	}
	if sub, _ := c["subcategory_ids"].([]any); len(sub) > 0 {
		for _, x := range sub {
			if n, _ := x.(float64); int64(n) == priv {
				t.Fatal("subcategory_ids include the private subcategory")
			}
		}
	}
	for _, k := range []string{"topics_all_time", "topics_year", "topics_month", "topics_week", "topics_day"} {
		if c[k] != float64(0) {
			t.Errorf("%s = %v, want 0", k, c[k])
		}
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_SubcategoryResponseWithPermission(t *testing.T) {
	t.Skip(loggedIn)
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_NoSubcategoriesWithoutQueryParam(t *testing.T) {
	t.Skip(loggedIn)
}

// "includes topics for categories, subcategories and subsubcategories when requested"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_IncludesTopicsOfNestedCategoriesWhenRequested(t *testing.T) {
	f, cat := categoriesForum(t)
	f.setting("max_category_nesting", "3")
	sub := f.category("Sub", categoryOpts{parent: cat})
	subsub := f.category("Subsub", categoryOpts{parent: sub})
	t1 := f.topic(topicOpts{category: cat})
	t2 := f.topic(topicOpts{category: sub})
	t3 := f.topic(topicOpts{category: subsub})
	f.featureTopics()
	j := decode(t, f.get("/categories.json?include_subcategories=true&include_topics=true").AssertOK())
	c := categoryByID(dig(j, "category_list", "categories"), cat)
	if got := ids(c["topics"]); !sameIDs(got, []int64{t1, t2, t3}) {
		t.Fatalf("category topics %v, want %v", got, []int64{t1, t2, t3})
	}
	s := dig(c, "subcategory_list", 0)
	if got := ids(dig(s, "topics")); !sameIDs(got, []int64{t2, t3}) {
		t.Fatalf("subcategory topics %v", got)
	}
	if got := ids(dig(s, "subcategory_list", 0, "topics")); !sameIDs(got, []int64{t3}) {
		t.Fatalf("subsubcategory topics %v", got)
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_TopicsFilteredByTag(t *testing.T) {
	t.Skip("tags: M6 (three examples: categories, subcategories, subsubcategories)")
}

func categoriesAndLatestForum(t *testing.T) (*forum, int64, [3]int64) {
	f := newForum(t)
	cat := f.category("Latest cat", categoryOpts{})
	t1 := f.topic(topicOpts{category: cat, minutesAgo: 0})
	f.exec(`update topics set created_at = now() - interval '5 days' where id = ?`, t1)
	t2 := f.topic(topicOpts{category: cat, minutesAgo: 2 * 24 * 60})
	t3 := f.topic(topicOpts{category: cat, minutesAgo: 24 * 60})
	return f, cat, [3]int64{t1, t2, t3}
}

func latestIDs(t *testing.T, f *forum) []int64 {
	t.Helper()
	return ids(dig(decode(t, f.get("/categories_and_latest.json").AssertOK()), "topic_list", "topics"))
}

// "sorts topics by the default bump date"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_CategoriesAndLatestSortsByBumpDate(t *testing.T) {
	f, _, tp := categoriesAndLatestForum(t)
	f.setting("desktop_category_page_style", "categories_and_latest_topics")
	got := latestIDs(t, f)
	want := []int64{tp[0], tp[2], tp[1]}
	if len(got) < 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("topics %v, want %v first", got, want)
	}
}

// "does not include the sort parameter in more_topics_url"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_CategoriesAndLatestMoreURLHasNoSort(t *testing.T) {
	f, cat, _ := categoriesAndLatestForum(t)
	f.setting("desktop_category_page_style", "categories_and_latest_topics")
	f.setting("categories_topics", "5")
	for range 5 {
		f.topic(topicOpts{category: cat, minutesAgo: 24 * 60})
	}
	more, _ := dig(decode(t, f.get("/categories_and_latest.json").AssertOK()), "topic_list", "more_topics_url").(string)
	if !strings.HasPrefix(more, "/latest") || strings.Contains(more, "sort") {
		t.Fatalf("more_topics_url %q", more)
	}
}

// "sorts topics by crated at date"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_CategoriesAndLatestSortsByCreatedDate(t *testing.T) {
	f, _, tp := categoriesAndLatestForum(t)
	f.setting("desktop_category_page_style", "categories_and_latest_topics_created_date")
	got := latestIDs(t, f)
	want := []int64{tp[2], tp[1], tp[0]}
	if len(got) < 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("topics %v, want %v first", got, want)
	}
}

// "includes the sort parameter in more_topics_url"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_CategoriesAndLatestMoreURLHasSortCreated(t *testing.T) {
	f, cat, _ := categoriesAndLatestForum(t)
	f.setting("desktop_category_page_style", "categories_and_latest_topics_created_date")
	f.setting("categories_topics", "5")
	for range 5 {
		f.topic(topicOpts{category: cat, minutesAgo: 24 * 60})
	}
	more, _ := dig(decode(t, f.get("/categories_and_latest.json").AssertOK()), "topic_list", "more_topics_url").(string)
	if !strings.HasPrefix(more, "/latest") || !strings.Contains(more, "sort=created") {
		t.Fatalf("more_topics_url %q", more)
	}
}

// "includes subcategories and topics by default when view is subcategories_with_featured_topics"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_SubcategoriesWithFeaturedTopicsIncludesBoth(t *testing.T) {
	f, cat := categoriesForum(t)
	f.setting("max_category_nesting", "3")
	sub := f.category("Sub", categoryOpts{parent: cat})
	t1 := f.topic(topicOpts{category: cat})
	f.featureTopics()
	f.setting("desktop_category_page_style", "subcategories_with_featured_topics")
	c := categoryByID(dig(decode(t, f.get("/categories.json").AssertOK()), "category_list", "categories"), cat)
	if got := ids(c["topics"]); !sameIDs(got, []int64{t1}) {
		t.Fatalf("topics %v, want [%d]", got, t1)
	}
	if got := dig(c, "subcategory_list", 0, "id"); got != float64(sub) {
		t.Fatalf("subcategory_list[0].id %v, want %d", got, sub)
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_NoMoreQueriesWithMoreCategories(t *testing.T) {
	t.Skip("lazy_load_categories_groups: not ported (M1-followups lazy_load_categories_groups)")
}

// "does not result in N+1 queries problem with multiple topics"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_NoNPlusOneWithMultipleTopics(t *testing.T) {
	t.Skip("counts SQL queries per request: Disgo's query counts are tracked by the bench profiles (X-Disgo-DB-Queries), not per spec")
}

// "does not show uncategorized unless allow_uncategorized_topics"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_HidesUncategorizedUnlessAllowed(t *testing.T) {
	f, _ := categoriesForum(t)
	f.setting("desktop_category_page_style", "categories_boxes_with_topics")
	f.topic(topicOpts{category: 1})
	f.featureTopics()
	f.setting("allow_uncategorized_topics", "false")
	for _, id := range ids(dig(decode(t, f.get("/categories.json").AssertOK()), "category_list", "categories")) {
		if id == 1 {
			t.Fatal("uncategorized listed")
		}
	}
}

// "lists the subcategories of a parent that has no subcategory list style"
//
// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_ListsSubcategoriesOfAParentWithoutListStyle(t *testing.T) {
	f, cat := categoriesForum(t)
	f.exec(`update categories set subcategory_list_style = null where id = ?`, cat)
	sub := f.category("Sub", categoryOpts{parent: cat})
	got := ids(dig(decode(t, f.get("/categories.json?parent_category_id="+itoa(cat)).AssertOK()), "category_list", "categories"))
	if len(got) != 1 || got[0] != sub {
		t.Fatalf("categories %v, want [%d]", got, sub)
	}
}

// parity:spec:spec/requests/categories_controller_spec.rb
func TestCategoriesController_Pagination(t *testing.T) {
	t.Skip(loggedIn + " (the with-page examples sign in an admin; CategoryList pagination is also unported: M1-followups Categories page gaps)")
}
