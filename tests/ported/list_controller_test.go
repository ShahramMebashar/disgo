package ported_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/webtest"
)

// spec/requests/list_controller_spec.rb, the anonymous examples of the M1
// list actions (latest, top, the category lists, categories_and_X, the
// crawler views and set_category). The spec's other actions (filter,
// private messages, group topics, topics_by, read, the RSS feeds,
// user_topics_feed) are not M1 actions.

// listForum is the spec's top-level fab!s: a user, a topic of theirs, a
// group and an admin; top_menu "latest|new|categories".
func listForum(t *testing.T) (f *forum, user, topic int64) {
	f = newForum(t)
	user = f.user("listuser", userOpts{})
	topic = f.topic(topicOpts{user: user})
	f.group("AwesomeGroup")
	f.setting("top_menu", "latest|new|categories")
	return f, user, topic
}

func (f *forum) browser(path string) *webtest.Response {
	return f.c.WithHeader("User-Agent", browserUA).Get(path)
}

func (f *forum) crawler(path string) *webtest.Response {
	return f.c.WithHeader("User-Agent", "Googlebot").Get(path)
}

// location is the redirect target without the base URL.
func location(t *testing.T, r *webtest.Response) string {
	t.Helper()
	u, err := url.Parse(r.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if u.RawQuery != "" {
		return u.EscapedPath() + "?" + u.RawQuery
	}
	return u.EscapedPath()
}

func listTopics(t *testing.T, r *webtest.Response) any {
	t.Helper()
	return dig(decode(t, r), "topic_list", "topics")
}

// "does not expose the Klipy API key in anonymous preloaded site settings"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexDoesNotExposeTheKlipyAPIKey(t *testing.T) {
	f, _, _ := listForum(t)
	f.setting("klipy_api_key", "super-secret-klipy-key")
	body := f.browser("/latest").AssertOK().Body
	if strings.Contains(body, "super-secret-klipy-key") {
		t.Fatal("the key is in the page")
	}
	if strings.Contains(preloaded(t, body)["siteSettings"], `"klipy_api_key"`) {
		t.Fatal("siteSettings has klipy_api_key")
	}
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexRelistedHiddenFirstPostLocalizedExcerpt(t *testing.T) {
	t.Skip("content localization: M1-followups (Content localization)")
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexRelistedHiddenFirstPostMarkdown(t *testing.T) {
	t.Skip("the Markdown endpoints (/latest.md): M1-followups (Topic routes not ported)")
}

// hiddenFirstPost is the "excerpts were cached before the first post was
// hidden" context: a globally pinned topic with a cached excerpt whose
// first post is hidden.
func hiddenFirstPost(t *testing.T) (*forum, int64) {
	f, _, topic := listForum(t)
	f.setting("always_include_topic_excerpts", "true")
	f.exec(`update topics set excerpt = 'The cached excerpt of a hidden post', pinned_at = now() - interval '1 hour',
		pinned_globally = true, pinned_until = now() + interval '7 days' where id = ?`, topic)
	f.exec(`update posts set hidden = true, hidden_at = now() where topic_id = ? and post_number = 1`, topic)
	return f, topic
}

// "omits the cached excerpts from the JSON topic list" (without content
// localization; its second half needs it).
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexOmitsCachedExcerptsOfAHiddenFirstPost(t *testing.T) {
	f, topic := hiddenFirstPost(t)
	for _, x := range listTopics(t, f.get("/latest.json").AssertOK()).([]any) {
		m := x.(map[string]any)
		if m["id"] == float64(topic) && m["excerpt"] != nil {
			t.Fatalf("excerpt %v, want none", m["excerpt"])
		}
	}
}

// "omits the cached excerpt from the pinned crawler topic list"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexOmitsTheCachedExcerptFromTheCrawlerList(t *testing.T) {
	f, _ := hiddenFirstPost(t)
	body := f.get("/latest?_escaped_fragment_=true").AssertOK().Body
	if !strings.Contains(body, "This is a test topic number") {
		t.Fatal("topic title missing")
	}
	if strings.Contains(body, "The cached excerpt of a hidden post") {
		t.Fatal("the cached excerpt is listed")
	}
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexOmitsTheCachedExcerptFromTheMarkdownList(t *testing.T) {
	t.Skip("the Markdown endpoints (/latest.md): M1-followups (Topic routes not ported)")
}

// "when params are invalid": every malformed parameter answers 400.
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexRejectsInvalidParams(t *testing.T) {
	f, _, _ := listForum(t)
	for name, paths := range map[string][]string{
		"page is a negative integer string":        {"/latest?page=-1"},
		"page exceeds the maximum integer":         {"/latest?page=2147483648", "/latest?page=1111111111111111111111111111111111111111"},
		"before is not an integer string":          {"/latest?before[1]=haxx"},
		"bumped_before is not an integer string":   {"/latest?bumped_before[1]=haxx"},
		"topic_ids is not an integer string":       {"/latest?topic_ids[1]=haxx"},
		"category is not an integer string":        {"/latest?category[1]=haxx"},
		"order is not a string":                    {"/latest?order[1]=haxx"},
		"ascending is not a boolean string":        {"/latest?ascending=maybe"},
		"min_posts is not an integer string":       {"/latest?min_posts=bob"},
		"max_posts is not an integer string":       {"/latest?max_posts=bob"},
		"max_posts exceeds the maximum integer":    {"/latest?max_posts=1111111111111111111111111111111111111111"},
		"status is not a string":                   {"/latest?status%5Bsomehash%5D=something"},
		"the list filter is not a string":          {"/latest?filter%5Bsomehash%5D=something"},
		"state is not a string":                    {"/latest?state%5Bsomehash%5D=something"},
		"search is not a string":                   {"/latest?search%5Bsomehash%5D=something"},
		"q is not a string":                        {"/latest?q%5Bsomehash%5D=something"},
		"f is not a string":                        {"/latest?f%5Bsomehash%5D=something"},
		"subset is not a string":                   {"/latest?subset%5Bsomehash%5D=something"},
		"group_name is not a string":               {"/latest?group_name%5Bsomehash%5D=something"},
		"tags is neither an array nor a string":    {"/latest?tags[1]=hello"},
		"the user filter is not a string":          {"/latest?filter%5Bsomehash%5D=something"},
		"match_all_tags is not a boolean string":   {"/latest?match_all_tags=something"},
		"no_subcategories is not a boolean string": {"/latest?no_subcategories=something"},
		"no_tags is not a boolean string":          {"/latest?no_tags=something"},
		"exclude_tag is not a string":              {"/latest?exclude_tag%5Bsomehash%5D=something"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, p := range paths {
				f.browser(p).AssertStatus(400)
			}
		})
	}
}

// "returns 200 for legit requests"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexAcceptsLegitRequests(t *testing.T) {
	f, _, _ := listForum(t)
	for _, p := range []string{
		"/latest.json?no_definitions=true&no_subcategories=false&page=1&_=1534296100767",
		"/latest.json?max_posts=12", "/latest.json?min_posts=0", "/latest?page=0", "/latest?page=1",
		"/latest.json?page=1999", "/latest?search=", "/latest.json?topic_ids%5B%5D=14583&topic_ids%5B%5D=14584",
		"/latest.json?topic_ids=14583%2C14584", "/latest?tags[]=hello",
	} {
		if r := f.browser(p); r.Status != 200 {
			t.Errorf("%s: status %d", p, r.Status)
		}
	}
}

// "returns the requested list" for each anonymous filter but categories.
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexReturnsEachAnonymousFilter(t *testing.T) {
	f, _, _ := listForum(t)
	for _, filter := range []string{"latest", "top"} {
		f.browser("/" + filter).AssertOK()
	}
	t.Run("hot", func(t *testing.T) { t.Skip("the hot list is not routed: M1-followups (List options)") })
}

// "allows users to filter on a set of topic ids"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexFiltersOnTopicIDs(t *testing.T) {
	f, user, _ := listForum(t)
	p := f.topic(topicOpts{user: user})
	if got := len(listTopics(t, f.get("/latest.json?topic_ids="+itoa(p)).AssertOK()).([]any)); got != 1 {
		t.Fatalf("%d topics, want 1", got)
	}
}

// "leaves a search shorter than the minimum length unlimited"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexShortSearchIsNotRateLimited(t *testing.T) {
	f, _, _ := listForum(t)
	f.setting("rate_limit_search_anon_user_per_minute", "1")
	f.get("/latest.json?search=ke").AssertOK()
	f.get("/latest.json?search=ke").AssertOK()
}

// "does not reveal topics that only match non-visible post content"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexSearchIgnoresNonVisiblePosts(t *testing.T) {
	f, _, _ := listForum(t)
	visible := f.topic(topicOpts{raw: "The public prefix oracle content"})
	whisperTopic := f.topic(topicOpts{raw: "A public topic"})
	hiddenTopic := f.topic(topicOpts{raw: "Another public topic"})
	deletedTopic := f.topic(topicOpts{raw: "Yet another public topic"})
	whisper := f.post(whisperTopic, 1, "The staff prefix oracle content", postOpts{postType: 4})
	hidden := f.post(hiddenTopic, 1, "The flagged prefix oracle content", postOpts{hidden: true})
	deleted := f.post(deletedTopic, 1, "The deleted prefix oracle content", postOpts{})
	for _, p := range []struct {
		id  int64
		raw string
	}{{visible*0 + firstPost(f, visible), "The public prefix oracle content"}, {whisper, "The staff prefix oracle content"},
		{hidden, "The flagged prefix oracle content"}, {deleted, "The deleted prefix oracle content"}} {
		f.exec(`insert into post_search_data (post_id, search_data, raw_data, locale, version, private_message) values (?, to_tsvector('english', ?), ?, 'en', 5, false)`, p.id, p.raw, p.raw)
	}
	f.exec(`update posts set deleted_at = now() where id = ?`, deleted)
	r := f.get("/latest.json?search=prefix").AssertOK()
	if got := ids(listTopics(t, r)); !sameIDs(got, []int64{visible}) {
		t.Fatalf("topics %v, want [%d]", got, visible)
	}
	for _, s := range []string{"The staff prefix", "The flagged prefix", "The deleted prefix"} {
		if strings.Contains(r.Body, s) {
			t.Fatalf("body reveals %q", s)
		}
	}
}

func firstPost(f *forum, topic int64) int64 {
	f.t.Helper()
	id, err := selectOne[int64](f, `select id from posts where topic_id = ? and post_number = 1`, topic)
	if err != nil {
		f.t.Fatal(err)
	}
	return id
}

// "shows correct title if topic list is set for homepage"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexTitleWhenTheListIsTheHomepage(t *testing.T) {
	f, _, _ := listForum(t)
	if got := htmlTitle(f.browser("/latest").AssertOK().Body); got != siteTitle {
		t.Fatalf("title %q, want %q", got, siteTitle)
	}
	f.setting("short_site_description", "Best community")
	if got := htmlTitle(f.browser("/latest").AssertOK().Body); got != siteTitle+" - Best community" {
		t.Fatalf("title %q", got)
	}
}

// "returns structured data"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexReturnsStructuredData(t *testing.T) {
	f, _, topic := listForum(t)
	body := f.browser("/latest").AssertOK().Body
	i := strings.Index(body, `itemprop='itemListElement'`)
	if i < 0 {
		t.Fatal("no itemListElement")
	}
	item := body[i:]
	if !strings.Contains(item, `<meta itemprop='position' content='1'>`) {
		t.Fatal("first item has no position 1")
	}
	// Topic#url is absolute (Discourse.base_url).
	url := "http://localhost/t/this-is-a-test-topic-number-" + itoa(topic) + "/" + itoa(topic)
	if m := regexp.MustCompile(`itemprop='url' href='([^']*)'`).FindStringSubmatch(item); m == nil || m[1] != url {
		t.Fatalf("first item url %v, want %s", m, url)
	}
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexNoNPlusOneQueries(t *testing.T) {
	t.Skip("counts SQL queries (tags and primary groups): query counts are tracked by the bench profiles (X-Disgo-DB-Queries); tags: M6")
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexDoesNotShowHiddenTags(t *testing.T) {
	t.Skip("tags: M6")
}

// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexLazyLoadCategories(t *testing.T) {
	t.Skip("lazy_load_categories_groups: M1-followups (lazy_load_categories_groups)")
}

// "returns nothing from topic list on homepage for login required"
//
// parity:spec:spec/requests/list_controller_spec.rb
func TestListController_IndexLoginRequiredHomepageListsNothing(t *testing.T) {
	f, _, topic := listForum(t)
	f.setting("login_required", "true")
	f.setting("has_login_hint", "false")
	r := f.browser("/").AssertOK()
	if strings.Contains(r.Body, "This is a test topic number "+itoa(topic)) {
		t.Fatal("the topic is listed")
	}
}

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
