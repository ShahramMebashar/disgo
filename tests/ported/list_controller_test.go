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
