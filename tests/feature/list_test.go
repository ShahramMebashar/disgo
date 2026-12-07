package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
)

// seedLists stores an anon-like forum: a public category with a public
// subcategory, a staff-only category, users, and topics covering the
// list edge cases (pinned globally and in a category, unlisted, deleted,
// private message, restricted, category definitions).
func seedLists(t *testing.T, ctx context.Context) {
	t.Helper()
	mustExec(t, ctx, `insert into users (id, username, username_lower, name, trust_level, admin, moderator, active, created_at, updated_at) values
		(-1, 'system', 'system', 'system', 4, true, true, true, now(), now()),
		(1, 'admin1', 'admin1', null, 4, true, false, true, now(), now()),
		(2, 'alice', 'alice', 'Alice A', 2, false, false, true, now(), now()),
		(3, 'bob', 'bob', null, 1, false, false, true, now(), now())`)
	mustExec(t, ctx, `insert into categories (id, name, name_lower, slug, user_id, position, color, description, topic_id, parent_category_id, read_restricted, created_at, updated_at) values
		(1, 'Uncategorized', 'uncategorized', 'uncategorized', -1, 0, '0088CC', null, null, null, false, now(), now()),
		(3, 'Staff', 'staff', 'staff', -1, 2, 'E45735', '<p>Private staff category.</p>', 2, null, true, now(), now()),
		(4, 'General', 'general', 'general', -1, 3, '25AAE2', '<p>Create topics here that don’t fit.</p>', 3, null, false, now(), now()),
		(5, 'General Sub', 'general sub', 'general-sub', -1, 4, '0088CC', '<p>A public subcategory.</p>', 4, 4, false, now(), now())`)
	mustExec(t, ctx, `insert into category_groups (category_id, group_id, permission_type, created_at, updated_at) values (3, 3, 1, now(), now())`)
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('uncategorized_category_id', 3, '1', now(), now())`)
	// id, title, category, user, last poster, bumped (minutes ago), pinned_at, pinned_globally, visible, deleted, archetype
	mustExec(t, ctx, `insert into topics (id, title, fancy_title, slug, user_id, last_post_user_id, category_id, archetype, posts_count,
			created_at, updated_at, bumped_at, last_posted_at, pinned_at, pinned_globally, visible, deleted_at, excerpt) values
		(2, 'About the Staff category', 'About the Staff category', 'about-the-staff-category', -1, -1, 3, 'regular', 1, now() - interval '9 days', now(), now() - interval '9 days', now() - interval '9 days', null, false, true, null, null),
		(3, 'About the General category', 'About the General category', 'about-the-general-category', -1, -1, 4, 'regular', 1, now() - interval '9 days', now(), now() - interval '9 days', now() - interval '9 days', null, false, true, null, null),
		(4, 'About the General Sub category', 'About the General Sub category', 'about-the-general-sub-category', -1, -1, 5, 'regular', 1, now() - interval '9 days', now(), now() - interval '9 days', now() - interval '9 days', null, false, true, null, null),
		(10, 'Globally pinned announcement', 'Globally pinned announcement', 'globally-pinned', 1, 1, 4, 'regular', 1, now() - interval '5 days', now(), now() - interval '5 days', now() - interval '5 days', now() - interval '5 days', true, true, null, 'Pinned for everyone'),
		(11, 'Pinned in General', 'Pinned in General', 'pinned-in-general', 2, 2, 4, 'regular', 1, now() - interval '4 days', now(), now() - interval '4 days', now() - interval '4 days', now() - interval '4 days', false, true, null, 'Pinned in its category'),
		(12, 'An unlisted topic', 'An unlisted topic', 'unlisted', 2, 2, 4, 'regular', 1, now() - interval '3 days', now(), now() - interval '1 minute', now(), null, false, false, null, null),
		(13, 'A deleted topic', 'A deleted topic', 'deleted', 3, 3, 4, 'regular', 1, now() - interval '3 days', now(), now() - interval '2 minutes', now(), null, false, true, now(), null),
		(14, 'A private message', 'A private message', 'pm', 2, 2, null, 'private_message', 1, now() - interval '3 days', now(), now() - interval '3 minutes', now(), null, false, true, null, null),
		(15, 'Staff only discussion', 'Staff only discussion', 'staff-only', 1, 1, 3, 'regular', 1, now() - interval '3 days', now(), now() - interval '4 minutes', now(), null, false, true, null, null),
		(16, '<script>alert(1)</script> in a title :wave:', '&lt;script&gt;alert(1)&lt;/script&gt; in a title :wave:', 'script-title', 2, 3, 4, 'regular', 2, now() - interval '2 days', now(), now() - interval '10 minutes', now() - interval '10 minutes', null, false, true, null, null),
		(17, 'A topic in the subcategory', 'A topic in the subcategory', 'sub-topic', 3, 3, 5, 'regular', 1, now() - interval '2 days', now(), now() - interval '20 minutes', now() - interval '20 minutes', null, false, true, null, null),
		(18, 'An uncategorized topic', 'An uncategorized topic', 'uncategorized-topic', 3, 3, 1, 'regular', 1, now() - interval '2 days', now(), now() - interval '30 minutes', now() - interval '30 minutes', null, false, true, null, null)`)
	mustExec(t, ctx, `insert into posts (id, user_id, topic_id, post_number, raw, cooked, created_at, updated_at, like_count, sort_order, last_version_at)
		select id, user_id, id, 1, 'raw', '<p>raw</p>', created_at, now(), 2, 1, now() from topics`)
}

func listClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := siteTest(t)
	seedLists(t, c.Context())
	return c
}

type listJSON struct {
	Users []struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	} `json:"users"`
	TopicList struct {
		Filter        string `json:"filter"`
		MoreTopicsURL string `json:"more_topics_url"`
		ForPeriod     string `json:"for_period"`
		PerPage       int    `json:"per_page"`
		Topics        []struct {
			ID           int64  `json:"id"`
			FancyTitle   string `json:"fancy_title"`
			UnicodeTitle string `json:"unicode_title"`
			Pinned       bool   `json:"pinned"`
			Excerpt      *string
			Posters      []struct {
				Extras      *string `json:"extras"`
				Description string  `json:"description"`
				UserID      int64   `json:"user_id"`
			} `json:"posters"`
			OpLikeCount *int `json:"op_like_count"`
		} `json:"topics"`
	} `json:"topic_list"`
}

func getList(t *testing.T, c *laraveltest.Client, path string) listJSON {
	t.Helper()
	r := c.Get(path)
	r.AssertStatus(http.StatusOK)
	var l listJSON
	if err := json.Unmarshal([]byte(r.Body), &l); err != nil {
		t.Fatalf("%s: %v\n%s", path, err, r.Body)
	}
	return l
}

func topicIDs(l listJSON) []int64 {
	ids := make([]int64, len(l.TopicList.Topics))
	for i, tp := range l.TopicList.Topics {
		ids[i] = tp.ID
	}
	return ids
}

// parity:action:list#latest
// parity:route:GET /latest.:format
// parity:serializer:topic_list_serializer
// parity:serializer:topic_list_item_serializer
func TestLatestListsVisibleTopicsWithGloballyPinnedFirst(t *testing.T) {
	c := listClient(t)
	l := getList(t, c, "/latest.json")
	// Pinned globally first; no unlisted, deleted, PM, staff-only topics or
	// category definitions (no_definitions).
	if got, want := topicIDs(l), []int64{10, 16, 17, 18, 11}; !slices.Equal(got, want) {
		t.Fatalf("latest ids %v, want %v", got, want)
	}
	if l.TopicList.Filter != "latest" || l.TopicList.PerPage != 30 || l.TopicList.MoreTopicsURL != "" {
		t.Fatalf("topic_list %+v", l.TopicList)
	}
	first := l.TopicList.Topics[0]
	if !first.Pinned || first.Excerpt == nil || *first.Excerpt != "Pinned for everyone" || first.OpLikeCount == nil || *first.OpLikeCount != 2 {
		t.Fatalf("pinned topic %+v", first)
	}
	if p := first.Posters; len(p) != 1 || p[0].Description != "Original Poster, Most Recent Poster" || *p[0].Extras != "latest single" {
		t.Fatalf("posters %+v", p)
	}
}

// parity:serializer:listable_topic_serializer
// parity:serializer:topic_poster_serializer
// parity:serializer:poster_serializer
// parity:serializer:basic_user_serializer
func TestLatestSerializesTitlesAndPosters(t *testing.T) {
	c := listClient(t)
	body := c.Get("/latest.json").Body
	l := getList(t, c, "/latest.json")
	tp := l.TopicList.Topics[1]
	if tp.ID != 16 || tp.FancyTitle != "&lt;script&gt;alert(1)&lt;/script&gt; in a title :wave:" ||
		tp.UnicodeTitle != "<script>alert(1)</script> in a title \U0001F44B" {
		t.Fatalf("titles %+v", tp)
	}
	// alice created, bob posted last: two posters, the last one latest.
	if p := tp.Posters; len(p) != 2 || p[0].UserID != 2 || p[0].Description != "Original Poster" ||
		p[1].UserID != 3 || p[1].Description != "Most Recent Poster" || *p[1].Extras != "latest" {
		t.Fatalf("posters %+v", p)
	}
	if !strings.HasPrefix(body, `{"users":[{"id":1,"username":"admin1","name":null,"avatar_template":`) {
		t.Fatalf("users root %.200s", body)
	}
	if !strings.Contains(body, `"username":"alice","name":"Alice A"`) || !strings.Contains(body, `"admin":true,"trust_level":4}`) {
		t.Fatalf("poster users %s", body)
	}
	if !strings.Contains(body, `"primary_groups":[],"flair_groups":[],"topic_list":{"can_create_topic":false,"filter":"latest","per_page":30,"top_tags":[],"topics":[`) {
		t.Fatalf("topic_list head %s", body)
	}
}

// parity:serializer:basic_topic_serializer
func TestLatestPagesUnpinnedTopicsAfterPinned(t *testing.T) {
	c := listClient(t)
	l := getList(t, c, "/latest.json?per_page=2")
	if got := topicIDs(l); !slices.Equal(got, []int64{10, 16}) || l.TopicList.MoreTopicsURL != "/latest?no_definitions=true&page=1&per_page=2" {
		t.Fatalf("page 0 %v %q", got, l.TopicList.MoreTopicsURL)
	}
	// Page 1 starts at 1*2 - 1 pinned topic: the second unpinned topic.
	if got := topicIDs(getList(t, c, "/latest.json?per_page=2&page=1")); !slices.Equal(got, []int64{17, 18}) {
		t.Fatalf("page 1 %v", got)
	}
	// No pinning for other orders: oldest first.
	if got := topicIDs(getList(t, c, "/latest.json?order=created&ascending=true")); len(got) != 5 || !slices.Equal(got[:2], []int64{10, 11}) {
		t.Fatalf("created asc %v", got)
	}
}

func TestLatestInvalidParameters400(t *testing.T) {
	c := listClient(t)
	r := c.Get("/latest.json?page=abc")
	r.AssertStatus(http.StatusBadRequest)
	if r.Body != `{"errors":["You supplied invalid parameters to the request: page"],"error_type":"invalid_parameters"}` {
		t.Fatalf("body %s", r.Body)
	}
	r = c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/latest?per_page=0")
	r.AssertStatus(http.StatusBadRequest)
	if !strings.Contains(r.Body, "You supplied invalid parameters to the request: per_page") {
		t.Fatal("HTML 400 page lacks the message")
	}
}

// parity:action:list#category_default
// parity:route:GET /c/*category_slug_path_with_id.:format
func TestCategoryDefaultIncludesSubcategoriesAndCategoryPins(t *testing.T) {
	c := listClient(t)
	l := getList(t, c, "/c/general/4.json")
	// Pinned in the category first (newest pin first), then by activity; the subcategory's
	// topic but not its definition; the category's own definition topic.
	if got, want := topicIDs(l), []int64{11, 10, 16, 17, 3}; !slices.Equal(got, want) {
		t.Fatalf("category ids %v, want %v", got, want)
	}
}

// parity:action:list#category_latest
// parity:route:GET /c/*category_slug_path_with_id/l/latest
func TestCategoryLatestPaging(t *testing.T) {
	c := listClient(t)
	l := getList(t, c, "/c/general/4/l/latest.json?per_page=2")
	if l.TopicList.MoreTopicsURL != "/c/general/4/l/latest?page=1&per_page=2" {
		t.Fatalf("more_topics_url %q", l.TopicList.MoreTopicsURL)
	}
}

// parity:action:list#category_none_latest
func TestCategoryNoneExcludesSubcategories(t *testing.T) {
	c := listClient(t)
	l := getList(t, c, "/c/general/4/none/l/latest.json")
	if got, want := topicIDs(l), []int64{11, 10, 16, 3}; !slices.Equal(got, want) {
		t.Fatalf("none ids %v, want %v", got, want)
	}
}

func TestCategoryRestrictedMissingAndWrongSlug(t *testing.T) {
	c := listClient(t)
	c.Get("/c/staff/3.json").AssertStatus(http.StatusNotFound)
	c.Get("/c/999.json").AssertStatus(http.StatusNotFound)
	c.Get("/c/nope.json").AssertStatus(http.StatusNotFound)
	r := c.Get("/c/wrong/4/l/latest.json?page=1")
	r.AssertStatus(http.StatusMovedPermanently)
	if loc := r.Header.Get("Location"); !strings.HasSuffix(loc, "/c/general/4/l/latest.json?page=1") {
		t.Fatalf("Location %q", loc)
	}
	r = c.Get("/c/general-sub/5.json")
	r.AssertStatus(http.StatusMovedPermanently)
	if loc := r.Header.Get("Location"); !strings.HasSuffix(loc, "/c/general/general-sub/5.json") {
		t.Fatalf("Location %q", loc)
	}
	getList(t, c, "/c/general/general-sub/5.json")
}

// parity:action:list#top
// parity:route:GET /top.:format
func TestTopListsScoredTopicsForThePeriod(t *testing.T) {
	c := listClient(t)
	mustExec(t, c.Context(), `insert into top_topics (topic_id, all_score, yearly_score) values (16, 5, 0), (17, 9, 0), (15, 50, 0), (12, 99, 0)`)
	l := getList(t, c, "/top.json")
	// No yearly page fills up, so the yearly default stays.
	if l.TopicList.ForPeriod != "yearly" || len(l.TopicList.Topics) != 0 || l.TopicList.PerPage != 50 {
		t.Fatalf("top %+v", l.TopicList)
	}
	l = getList(t, c, "/top.json?period=all")
	if got := topicIDs(l); !slices.Equal(got, []int64{17, 16}) || l.TopicList.ForPeriod != "all" {
		t.Fatalf("top all %v %q", got, l.TopicList.ForPeriod)
	}
	r := c.Get("/top.json?period=bogus")
	r.AssertStatus(http.StatusBadRequest)
	r = c.Get("/top/weekly.json")
	r.AssertStatus(http.StatusMovedPermanently)
	if loc := r.Header.Get("Location"); !strings.HasSuffix(loc, "/top.json?period=weekly") {
		t.Fatalf("Location %q", loc)
	}
}

// parity:action:list#new
// parity:route:GET /new.:format
// parity:route:GET /new
func TestNewRefusesAnonymousVisitors(t *testing.T) {
	c := listClient(t)
	r := c.Get("/new.json")
	r.AssertStatus(http.StatusForbidden)
	if r.Body != `{"errors":["You need to be logged in to do that."],"error_type":"not_logged_in"}` {
		t.Fatalf("body %s", r.Body)
	}
	c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/new").AssertStatus(http.StatusNotFound)
	c.Get("/c/general/4/l/unread.json").AssertStatus(http.StatusForbidden)
}

func TestLatestLoginRequired(t *testing.T) {
	c := listClient(t)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('login_required', 5, 't', now(), now())`)
	c.Get("/latest.json").AssertStatus(http.StatusForbidden)
	r := c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/latest")
	r.AssertStatus(http.StatusFound)
}

// parity:route:GET /latest
// parity:route:GET /
func TestLatestHTMLPreloadsTopicList(t *testing.T) {
	c := listClient(t)
	seedFoundationTheme(t, c.Context())
	r := c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/latest")
	r.AssertStatus(http.StatusOK)
	keys, values := preloadKeys(t, r.Body)
	if keys[0] != "topic_list" || !slices.Equal(keys[1:], anonPreloadKeys) {
		t.Fatalf("preload keys %v", keys)
	}
	if !strings.Contains(values["topic_list"], `"filter":"latest"`) {
		t.Fatalf("topic_list preload %.200s", values["topic_list"])
	}
	body := r.Body
	for _, want := range []string{`<link rel="alternate" type="application/rss+xml" title="Latest topics" href="http://localhost/latest.rss" />`,
		`&lt;script&gt;alert(1)&lt;/script&gt; in a title :wave:</a>`, `class='category-name'>General</span>`} {
		if !strings.Contains(body, want) {
			t.Errorf("HTML lacks %s", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)") {
		t.Error("unescaped title in HTML")
	}
	r = c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/c/general/4")
	r.AssertStatus(http.StatusOK)
	if !strings.Contains(r.Body, "<title>General - ") {
		t.Fatalf("category title missing")
	}
}

// default_results' keyword search (with_post_keywords): a valid term keeps
// the topics with a matching visible post; a term shorter than
// min_search_term_length filters nothing.
func TestLatestSearchFiltersByPostKeywords(t *testing.T) {
	c := listClient(t)
	mustExec(t, c.Context(), `insert into post_search_data (post_id, search_data, raw_data, locale, version, private_message)
		select id, to_tsvector('english', case when id = 16 then 'zebra crossing' else 'ordinary words' end), '', 'en', 1, false from posts`)
	// rate_limit_search! would refuse the third search within a second.
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('rate_limit_search_anon_user_per_second', 3, '100', now(), now())`)
	if got := topicIDs(getList(t, c, "/latest.json?search=zebra")); !slices.Equal(got, []int64{16}) {
		t.Fatalf("search=zebra %v", got)
	}
	if got := topicIDs(getList(t, c, "/latest.json?search=zzzqqqnotfound")); len(got) != 0 {
		t.Fatalf("search miss %v", got)
	}
	if got := topicIDs(getList(t, c, "/latest.json?search=it%27s+a%5Cb")); len(got) != 0 {
		t.Fatalf("quoted search %v", got)
	}
	if got := topicIDs(getList(t, c, "/latest.json?search=ze")); len(got) != 5 {
		t.Fatalf("short term filters %v", got)
	}
}

// state=watching_first_post lists nothing for an anonymous visitor
// (TopicQuery.watching_first_post_filter is none without a user).
func TestLatestStateWatchingFirstPostIsEmptyForAnonymous(t *testing.T) {
	c := listClient(t)
	if got := topicIDs(getList(t, c, "/latest.json?state=watching_first_post")); len(got) != 0 {
		t.Fatalf("state %v", got)
	}
	if got := topicIDs(getList(t, c, "/latest.json?state=watching")); len(got) != 5 {
		t.Fatalf("other states have no anonymous effect: %v", got)
	}
}

// set_category checks visibility before the slug: a wrong slug for a
// restricted category is a 404 without a redirect.
func TestCategoryWrongSlugRestrictedIs404(t *testing.T) {
	c := listClient(t)
	r := c.Get("/c/wrong/3.json")
	r.AssertStatus(http.StatusNotFound)
	if loc := r.Header.Get("Location"); loc != "" {
		t.Fatalf("Location %q leaks the restricted slug", loc)
	}
}

// rate_limit_search!: an anonymous visitor's keyword searches are limited
// per IP; the refusal is the rate_limit JSON error with Retry-After.
//
// parity:action:list#latest
func TestLatestSearchRateLimited(t *testing.T) {
	c := listClient(t)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values
		('rate_limit_search_anon_user_per_minute', 3, '2', now(), now()), ('rate_limit_search_anon_user_per_second', 3, '10', now(), now())`)
	c.Get("/latest.json?search=pinned").AssertOK()
	c.Get("/latest.json?search=topic").AssertOK()
	c.Get("/latest.json").AssertOK() // no keyword search, no limit
	r := c.Get("/latest.json?search=general").AssertStatus(http.StatusTooManyRequests).
		AssertHeader("Content-Type", "application/json; charset=utf-8").AssertHeader("X-Discourse-Route", "list/latest")
	if ra := r.Header.Get("Retry-After"); ra == "" || ra == "0" {
		t.Fatalf("Retry-After %q", ra)
	}
	var body struct {
		Errors    []string `json:"errors"`
		ErrorType string   `json:"error_type"`
		Extras    struct {
			WaitSeconds int    `json:"wait_seconds"`
			TimeLeft    string `json:"time_left"`
		} `json:"extras"`
	}
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.ErrorType != "rate_limit" || len(body.Errors) != 1 || !strings.Contains(body.Errors[0], "too many times") ||
		body.Extras.WaitSeconds < 55 || body.Extras.TimeLeft == "" {
		t.Fatalf("body %s", r.Body)
	}
	// A short search term is no keyword search, so it is not limited.
	c.Get("/latest.json?search=a").AssertOK()
}

// Reference curl -A Chrome http://localhost:9292/c/general/4: body_classes
// names the page's category by its slug path.
func TestCategoryListBodyClass(t *testing.T) {
	c := listClient(t)
	r := c.WithHeader("Accept", "text/html").Get("/c/general/general-sub/5").AssertOK()
	if !strings.Contains(r.Body, `<body class="category-general-general-sub">`) {
		t.Errorf("body class missing")
	}
	setSetting(t, c, "detailed_404", "t")
	r = c.WithHeader("Accept", "text/html").Get("/c/staff/3")
	r.AssertStatus(http.StatusForbidden)
	if !strings.Contains(r.Body, `<body class="category-staff">`) || !strings.Contains(r.Body, `id="data-preloaded"`) {
		t.Errorf("403 page: no category body class or not the application layout")
	}
}
