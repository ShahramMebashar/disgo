package ported_test

import (
	"net/url"
	"strings"
	"testing"
)

// "returns top topics" (categories and X)
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoriesAndTopReturnsTopTopics(t *testing.T) {
	f, _, _ := listForum(t)
	top := f.topic(topicOpts{})
	f.exec(`update topics set like_count = 1000, posts_count = 100 where id = ?`, top)
	f.exec(`insert into top_topics (topic_id, yearly_score, monthly_score, weekly_score, daily_score, quarterly_score, all_score,
			yearly_posts_count, yearly_likes_count, yearly_views_count, yearly_op_likes_count)
		values (?, 1000, 1000, 1000, 1000, 1000, 1000, 100, 1000, 0, 0)`, top)
	if n := len(listTopics(t, f.get("/categories_and_top.json").AssertOK()).([]any)); n != 1 {
		t.Fatalf("categories_and_top: %d topics, want 1", n)
	}
	if n := len(listTopics(t, f.get("/categories_and_latest.json").AssertOK()).([]any)); n != 2 {
		t.Fatalf("categories_and_latest: %d topics, want 2", n)
	}
}

// "returns topics from subcategories when no_subcategories=false"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryLatestIncludesSubcategories(t *testing.T) {
	f, _, _ := listForum(t)
	cat := f.category("Parent cat", categoryOpts{})
	sub := f.category("Sub cat", categoryOpts{parent: cat})
	f.topic(topicOpts{category: sub})
	r := f.get("/c/parent-cat/" + itoa(cat) + "/l/latest.json?no_subcategories=false").AssertOK()
	if n := len(listTopics(t, r).([]any)); n != 2 {
		t.Fatalf("%d topics, want 2 (the parent's definition and the subcategory's topic)", n)
	}
}

// "has no title for the default URL"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CrawlerTitleDefaultURL(t *testing.T) {
	f, _, _ := listForum(t)
	body := f.get("/latest?_escaped_fragment_=true").AssertOK().Body
	if !strings.Contains(body, "Latest posts") { // rss_description.posts
		t.Fatal("no rss_description.posts")
	}
	if strings.Contains(body, "latest topics") { // js.filters.with_topics, filter: latest
		t.Fatal("the default URL has a filter title")
	}
}

// "has a title for non-default URLs"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CrawlerTitleNonDefaultURL(t *testing.T) {
	f, _, _ := listForum(t)
	if body := f.get("/top?_escaped_fragment_=true").AssertOK().Body; !strings.Contains(body, "top topics") {
		t.Fatalf("no js.filters.with_topics for top")
	}
}

// "advertises the feed for anonymous filters with a feed route"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CrawlerAdvertisesTheFeed(t *testing.T) {
	f, _, _ := listForum(t)
	if body := f.get("/latest?_escaped_fragment_=true").AssertOK().Body; !strings.Contains(body, "latest.rss") {
		t.Fatal("no latest.rss link")
	}
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CrawlerOmitsTheFeedWithoutAFeedRoute(t *testing.T) {
	t.Skip(loggedIn)
}

// "renders the crawler homepage without error for each reachable filter"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CrawlerHomepageForEachFilter(t *testing.T) {
	f, _, _ := listForum(t)
	f.topic(topicOpts{title: "The crawler homepage topic"})
	f.setting("has_login_hint", "false")
	f.setting("top_menu", "latest|new|bookmarks|categories")
	t.Run("hot", func(t *testing.T) { t.Skip("the hot list is not routed: M1-followups (List options)") })
	for _, filter := range []string{"latest", "categories", "top", "new", "bookmarks"} {
		f.setting("default_homepage", filter)
		r := f.get("/?_escaped_fragment_=true")
		if r.Status != 200 {
			t.Errorf("default_homepage=%s: status %d", filter, r.Status)
		}
		if strings.Contains(r.Body, "finish-installation") {
			t.Errorf("default_homepage=%s: finish-installation", filter)
		}
	}
}

// "falls back to an anon-visible list when the homepage is a user-scoped filter"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CrawlerHomepageFallsBackFromAUserScopedFilter(t *testing.T) {
	f, _, _ := listForum(t)
	f.topic(topicOpts{title: "The crawler homepage topic"})
	f.setting("has_login_hint", "false")
	f.setting("top_menu", "latest|new|bookmarks|categories")
	f.setting("default_homepage", "bookmarks")
	if body := f.get("/?_escaped_fragment_=true").AssertOK().Body; !strings.Contains(body, "The crawler homepage topic") {
		t.Fatal("the homepage topic is not listed")
	}
}

// "renders top", "renders top with a period", "errors for invalid periods on top"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_Top(t *testing.T) {
	f, _, _ := listForum(t)
	f.browser("/top").AssertOK()
	f.browser("/top?period=weekly").AssertOK()
	f.browser("/top?period=decadely").AssertStatus(400)
}

// "uses value from params when present", "uses SiteSetting.topics_per_period_in_top_page ..."
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_TopPerPage(t *testing.T) {
	f, _, _ := listForum(t)
	if got := dig(decode(t, f.get("/top.json?per_page=5").AssertOK()), "topic_list", "per_page"); got != float64(5) {
		t.Fatalf("per_page %v, want 5", got)
	}
	f.setting("topics_per_period_in_top_page", "32")
	if got := dig(decode(t, f.get("/top.json").AssertOK()), "topic_list", "per_page"); got != float64(32) {
		t.Fatalf("per_page %v, want 32", got)
	}
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryDeletedTopics(t *testing.T) {
	t.Skip(loggedIn + " (category moderators and staff see deleted topics)")
}

// The "category" describe: access, slugs, nesting and redirects.
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryLists(t *testing.T) {
	f, _, _ := listForum(t)
	cat := f.category("Cat def", categoryOpts{})
	grp := f.group("cat_group")
	f.category("Private cat", categoryOpts{readGroup: grp})
	child := f.category("Child cat", categoryOpts{parent: cat})
	t.Run("without access to see the category responds with a 404 error", func(t *testing.T) {
		f.browser("/c/private-cat/l/latest").AssertStatus(404)
	})
	t.Run("with access to see the category returns the category list", func(t *testing.T) {
		f.browser("/c/cat-def/" + itoa(cat) + "/l/latest").AssertOK()
	})
	t.Run("with valid slug returns the child-category list", func(t *testing.T) {
		f.browser("/c/cat-def/child-cat/" + itoa(child) + "/l/latest").AssertOK()
	})
	t.Run("with invalid slug redirects", func(t *testing.T) {
		r := f.browser("/c/random_slug/another_random_slug/" + itoa(child) + "/l/latest")
		if got, want := location(t, r), "/c/cat-def/child-cat/"+itoa(child)+"/l/latest"; got != want {
			t.Fatalf("status %d, Location %q, want %q", r.Status, got, want)
		}
	})
	t.Run("when parent and child are requested returns the nested child-category list", func(t *testing.T) {
		f.browser("/c/cat-def/child-cat/" + itoa(child) + "/l/latest").AssertOK()
	})
	t.Run("when child is requested with the wrong parent responds with a 404 error", func(t *testing.T) {
		f.browser("/c/not-the-right-slug/child-cat/l/latest").AssertStatus(404)
	})
}

// "returns the encoded-slug category list"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryEncodedSlug(t *testing.T) {
	f, _, _ := listForum(t)
	f.setting("slug_generation_method", "encoded")
	cat := f.category("Tamil", categoryOpts{slug: "தமிழ்"})
	f.browser("/c/" + url.PathEscape("தமிழ்") + "/" + itoa(cat) + "/l/latest").AssertOK()
}

// "uses the correct category" (a name starting with another's id)
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryNameStartingWithAnID(t *testing.T) {
	f, _, _ := listForum(t)
	cat := f.category("First cat", categoryOpts{})
	other := f.category(itoa(cat)+" name", categoryOpts{slug: itoa(cat) + "-name"})
	r := f.get("/c/" + itoa(cat) + "-name/" + itoa(other) + "/l/latest.json").AssertOK()
	if got := dig(listTopics(t, r), 0, "category_id"); got != float64(other) {
		t.Fatalf("first topic's category %v, want %d", got, other)
	}
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryFeeds(t *testing.T) {
	t.Skip("the category RSS feed: M1-followups (Feeds and permalinks)")
}

// "category default views"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryDefaultViews(t *testing.T) {
	f, _, _ := listForum(t)
	cat := f.category("Views cat", categoryOpts{})
	base := "/c/views-cat/" + itoa(cat)
	list := func(path string) map[string]any {
		t.Helper()
		return dig(decode(t, f.get(base+path+".json").AssertOK()), "topic_list").(map[string]any)
	}
	t.Run("has a top default view", func(t *testing.T) {
		f.exec(`update categories set default_view = 'top', default_top_period = 'monthly' where id = ?`, cat)
		if got := list("")["for_period"]; got != "monthly" {
			t.Fatalf("for_period %v", got)
		}
	})
	t.Run("falls back to the site default period when default_top_period is an unsupported value", func(t *testing.T) {
		f.setting("top_page_default_timeframe", "monthly")
		f.exec(`update categories set default_view = 'top', default_top_period = 'user~''^d''AND all' where id = ?`, cat)
		if got := list("")["for_period"]; got != "monthly" {
			t.Fatalf("for_period %v", got)
		}
	})
	for _, v := range []string{"nil", "''", "latest"} {
		t.Run("has a default view of "+v, func(t *testing.T) {
			switch v {
			case "nil":
				f.exec(`update categories set default_view = null where id = ?`, cat)
			case "''":
				f.exec(`update categories set default_view = '' where id = ?`, cat)
			default:
				f.exec(`update categories set default_view = ? where id = ?`, v, cat)
			}
			if got, _ := list("")["for_period"].(string); got != "" {
				t.Fatalf("for_period %q, want blank", got)
			}
		})
	}
	t.Run("falls back to latest when the default view is not a filter this request can reach", func(t *testing.T) {
		for _, v := range []string{"destroy", "categories", "unread"} {
			f.exec(`update categories set default_view = ? where id = ?`, v, cat)
			if got := list("")["filter"]; got != "latest" {
				t.Fatalf("default_view %s: filter %v, want latest", v, got)
			}
		}
	})
	t.Run("honours a logged in only default view for logged in users", func(t *testing.T) { t.Skip(loggedIn) })
	t.Run("honours the default view when excluding subcategories", func(t *testing.T) {
		t.Skip("the hot list is not routed: M1-followups (List options)")
	})
}

// "renders canonical tag"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryCanonicalTag(t *testing.T) {
	f, _, _ := listForum(t)
	cat := f.category("Canon cat", categoryOpts{})
	base := "/c/canon-cat/" + itoa(cat)
	canonicals := func(path string) []string {
		t.Helper()
		body := f.browser(path).AssertOK().Body
		var out []string
		for _, m := range canonicalRe.FindAllStringSubmatch(body, -1) {
			out = append(out, m[1])
		}
		return out
	}
	for _, p := range []string{base, base + "/l/latest"} {
		if n := len(canonicals(p)); n != 1 {
			t.Errorf("%s: %d canonical links, want 1", p, n)
		}
	}
	url := "http://localhost" + base
	for p, want := range map[string]string{base + "?page=2&order=views": url + "?page=2", base + "/l/latest?page=2": url + "?page=2", base + "?page=0": url} {
		if got := canonicals(p); len(got) == 0 || got[0] != want {
			t.Errorf("%s: canonical %v, want %s", p, got, want)
		}
	}
}

// "for category default view" and "for category latest view"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryTitleAndDescription(t *testing.T) {
	f, _, _ := listForum(t)
	cat := f.category("Amazing Category", categoryOpts{})
	base := "/c/amazing-category/" + itoa(cat)
	t.Run("renders correct title", func(t *testing.T) {
		if got := htmlTitle(f.browser(base).AssertOK().Body); got != "Amazing Category - "+siteTitle {
			t.Fatalf("title %q", got)
		}
	})
	t.Run("renders og:description and twitter:description without HTML tags", func(t *testing.T) {
		f.exec(`update categories set description = 'This is <strong>bold</strong> and <em>italic</em> text' where id = ?`, cat)
		body := f.browser(base).AssertOK().Body
		for _, m := range []string{`<meta property="og:description" content="This is bold and italic text"`, `<meta name="twitter:description" content="This is bold and italic text"`} {
			if !strings.Contains(body, m) {
				t.Errorf("missing %s", m)
			}
		}
	})
	t.Run("escapes the description exactly once instead of double-escaping entities", func(t *testing.T) {
		f.exec(`update categories set description = '<p>Tom &amp; Jerry&rsquo;s adventures</p>' where id = ?`, cat)
		body := f.browser(base).AssertOK().Body
		for _, attr := range []string{`name="description"`, `property="og:description"`} {
			if got := metaContent(body, attr); got != "Tom & Jerry’s adventures" {
				t.Errorf("%s content %q", attr, got)
			}
		}
	})
	t.Run("renders correct title for the category latest view", func(t *testing.T) {
		f.setting("short_site_description", "Best community")
		if got := htmlTitle(f.browser(base + "/l/latest").AssertOK().Body); got != "Amazing Category - "+siteTitle {
			t.Fatalf("title %q", got)
		}
	})
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_BestPeriodsFor(t *testing.T) {
	t.Skip("best_periods_for is a class method for the logged-in top page's period choice (TopicQuery#top_for_period with a user): M2")
}

// "set_category"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_SetCategory(t *testing.T) {
	f, _, _ := listForum(t)
	f.setting("max_category_nesting", "3")
	cat := f.category("Set cat", categoryOpts{})
	sub := f.category("Set sub", categoryOpts{parent: cat})
	subsub := f.category("Set subsub", categoryOpts{parent: sub})
	full := "/c/set-cat/set-sub/set-subsub/" + itoa(subsub)
	t.Run("redirects to URL with the updated slug", func(t *testing.T) {
		r := f.browser("/c/hello/world/bye/" + itoa(subsub)).AssertStatus(301)
		if got := location(t, r); got != full {
			t.Fatalf("Location %q, want %q", got, full)
		}
		f.browser(full).AssertOK()
	})
	t.Run("redirects to the canonical slug without altering query parameters", func(t *testing.T) {
		r := f.get("/c/" + itoa(cat) + ".json?page=" + itoa(cat)).AssertStatus(301)
		if got, want := location(t, r), "/c/set-cat/"+itoa(cat)+".json?page="+itoa(cat); got != want {
			t.Fatalf("Location %q, want %q", got, want)
		}
	})
	t.Run("redirects to URL with correct case slug", func(t *testing.T) {
		f.exec(`update categories set slug = 'hello' where id = ?`, cat)
		r := f.browser("/c/Hello/" + itoa(cat))
		if got, want := location(t, r), "/c/hello/"+itoa(cat); got != want {
			t.Fatalf("status %d, Location %q, want %q", r.Status, got, want)
		}
		f.browser("/c/hello/" + itoa(cat)).AssertOK()
		f.exec(`update categories set slug = 'set-cat' where id = ?`, cat)
	})
	t.Run("does not disclose restricted topic titles through category route permalink fallbacks", func(t *testing.T) {
		grp := f.group("perm_group")
		priv := f.category("Perm private", categoryOpts{readGroup: grp})
		f.topic(topicOpts{category: priv, title: "Restricted list fallback topic title"})
		r := f.browser("/c/old-category/999").AssertStatus(404)
		if r.Header.Get("Location") != "" || strings.Contains(r.Body, "Restricted list fallback topic title") {
			t.Fatal("the restricted topic is disclosed")
		}
	})
	t.Run("with subfolder", func(t *testing.T) {
		t.Skip("subfolder installs are not supported before M11 (deployment)")
	})
	t.Run("when redirect raises an unsafe redirect error", func(t *testing.T) {
		t.Skip("stubs redirect_to to raise; Disgo's redirect has no unsafe-redirect failure mode")
	})
	t.Run("when provided slug is gibberish redirects to the proper category", func(t *testing.T) {
		r := f.browser("/c/summit'%22()&%25%3Czzz%3E%3CScRiPt%20%3EqlJ2(9585)%3C%2FScRiPt%3E/" + itoa(cat)).AssertStatus(301)
		if got, want := location(t, r), "/c/set-cat/"+itoa(cat); got != want {
			t.Fatalf("Location %q, want %q", got, want)
		}
	})
}

// "with encoded slugs" and "with lowercase encoded slugs": "does not
// create a redirect loop"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_SetCategoryEncodedSlugsDoNotLoop(t *testing.T) {
	for name, slug := range map[string]string{"encoded": url.QueryEscape("systèmes"), "lowercase encoded": strings.ToLower(url.QueryEscape("systèmes"))} {
		t.Run(name, func(t *testing.T) {
			f, _, _ := listForum(t)
			enc := f.category("Encoded", categoryOpts{slug: slug})
			f.browser("/c/syst%C3%A8mes/" + itoa(enc)).AssertOK()
		})
	}
}

// "with encoded non-ASCII slugs" (Simplified Chinese, Traditional Chinese,
// Japanese names; an outdated parent slug).
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_SetCategoryEncodedNonASCIISlugs(t *testing.T) {
	for _, names := range [][2]string{{"产品", "问题"}, {"產品", "問題"}, {"製品", "質問"}} {
		t.Run(names[0]+"→"+names[1], func(t *testing.T) {
			f, _, _ := listForum(t)
			f.setting("slug_generation_method", "encoded")
			oldSlug := url.QueryEscape(names[0])
			newSlug := url.QueryEscape(names[1])
			cat := f.category(names[0], categoryOpts{slug: newSlug})
			id := itoa(cat)
			r := f.browser("/c/" + oldSlug + "/" + id).AssertStatus(301)
			if got, want := location(t, r), "/c/"+newSlug+"/"+id; !strings.EqualFold(got, want) {
				t.Fatalf("outdated slug: Location %q, want %q", got, want)
			}
			f.browser(location(t, r)).AssertOK()
			r = f.browser("/c/" + newSlug).AssertStatus(301)
			if got, want := location(t, r), "/c/"+newSlug+"/"+id; !strings.EqualFold(got, want) {
				t.Fatalf("slug without id: Location %q, want %q", got, want)
			}
			r = f.browser("/c/" + oldSlug + "/" + id + "/l/latest?page=2").AssertStatus(301)
			if got, want := location(t, r), "/c/"+newSlug+"/"+id+"/l/latest?page=2"; !strings.EqualFold(got, want) {
				t.Fatalf("filter and query: Location %q, want %q", got, want)
			}
			r = f.get("/c/" + oldSlug + "/" + id + ".json").AssertStatus(301)
			if got, want := location(t, r), "/c/"+newSlug+"/"+id+".json"; !strings.EqualFold(got, want) {
				t.Fatalf("format: Location %q, want %q", got, want)
			}
		})
	}
	t.Run("redirects an outdated parent slug for a subcategory", func(t *testing.T) {
		f, _, _ := listForum(t)
		f.setting("slug_generation_method", "encoded")
		parentSlug := url.QueryEscape("新製品")
		parent := f.category("製品", categoryOpts{slug: parentSlug})
		subSlug := url.QueryEscape("質問")
		sub := f.category("質問", categoryOpts{slug: subSlug, parent: parent})
		r := f.browser("/c/" + url.QueryEscape("製品") + "/" + subSlug + "/" + itoa(sub) + "/none").AssertStatus(301)
		if got, want := location(t, r), "/c/"+parentSlug+"/"+subSlug+"/"+itoa(sub)+"/none"; !strings.EqualFold(got, want) {
			t.Fatalf("Location %q, want %q", got, want)
		}
	})
	t.Run("keeps the subfolder", func(t *testing.T) { t.Skip("subfolder installs are not supported before M11 (deployment)") })
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_CategoryNoindexModifier(t *testing.T) {
	t.Skip("plugin modifiers (category_noindex): the plugin API arrives with the plugin milestones (M9+)")
}
