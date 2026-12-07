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
	"go.laravel.com/redis"
)

// seedTopicView is the list forum plus a 25-post topic (20) in General:
// post 3 a whisper, 4 a small action, 5 hidden, 6 deleted, so 23 posts
// are visible (two pages); and a two-post topic (21).
func seedTopicView(t *testing.T, ctx context.Context) {
	t.Helper()
	seedLists(t, ctx)
	mustExec(t, ctx, `insert into topics (id, title, fancy_title, slug, user_id, last_post_user_id, category_id, archetype, posts_count,
			highest_post_number, word_count, created_at, updated_at, bumped_at, last_posted_at, visible, excerpt) values
		(20, 'A long topic', 'A long topic', 'long-topic', 2, 3, 4, 'regular', 23, 25, 1200, now() - interval '2 days', now(), now(), now(), true, 'The first post'),
		(21, 'A short topic', 'A short topic', 'short-topic', 3, 2, 4, 'regular', 2, 2, 20, now() - interval '1 day', now(), now(), now(), true, null)`)
	mustExec(t, ctx, `insert into posts (id, user_id, topic_id, post_number, raw, cooked, created_at, updated_at, sort_order, last_version_at,
			post_type, hidden, hidden_reason_id, deleted_at, action_code, like_count, reads)
		select 200 + n, case when n % 2 = 0 then 3 else 2 end, 20, n, 'raw ' || n,
			case when n = 4 then '' when n = 1 then '<p>The <strong>first</strong> post</p>' else '<p>reply ' || n || '</p>' end,
			now() - interval '2 days' + n * interval '1 minute', now(), n, now(),
			case when n = 3 then 4 when n = 4 then 3 else 1 end, n = 5, case when n = 5 then 1 end,
			case when n = 6 then now() end, case when n = 4 then 'closed.enabled' end, case when n = 2 then 3 else 0 end, 1
		from generate_series(1, 25) n`)
	mustExec(t, ctx, `insert into posts (id, user_id, topic_id, post_number, raw, cooked, created_at, updated_at, sort_order, last_version_at)
		values (300, 3, 21, 1, 'raw', '<p>short</p>', now(), now(), 1, now()), (301, 2, 21, 2, 'raw', '<p>reply</p>', now(), now(), 2, now())`)
}

func topicClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	c := siteTest(t)
	seedTopicView(t, c.Context())
	return c
}

type viewPost struct {
	ID           int64  `json:"id"`
	PostNumber   int    `json:"post_number"`
	PostType     int    `json:"post_type"`
	Cooked       string `json:"cooked"`
	CookedHidden bool   `json:"cooked_hidden"`
	ActionCode   string `json:"action_code"`
	Hidden       bool   `json:"hidden"`
	Read         *bool  `json:"read"`
	Username     string `json:"username"`
	PostURL      string `json:"post_url"`
	Actions      []struct {
		ID    int `json:"id"`
		Count int `json:"count"`
	} `json:"actions_summary"`
}

type viewJSON struct {
	PostStream struct {
		Posts  []viewPost `json:"posts"`
		Stream []int64    `json:"stream"`
	} `json:"post_stream"`
	TimelineLookup    [][2]int          `json:"timeline_lookup"`
	SuggestedTopics   []json.RawMessage `json:"suggested_topics"`
	ID                int64             `json:"id"`
	ChunkSize         int               `json:"chunk_size"`
	HighestPostNumber int               `json:"highest_post_number"`
	CurrentPostNumber int               `json:"current_post_number"`
	ParticipantCount  int               `json:"participant_count"`
	DraftKey          string            `json:"draft_key"`
	Details           struct {
		CanEdit      bool `json:"can_edit"`
		Participants []struct {
			Username  string `json:"username"`
			PostCount int    `json:"post_count"`
		} `json:"participants"`
		CreatedBy struct{ Username string } `json:"created_by"`
	} `json:"details"`
}

func getView(t *testing.T, c *laraveltest.Client, path string) (viewJSON, map[string]json.RawMessage) {
	t.Helper()
	r := c.Get(path)
	r.AssertStatus(http.StatusOK)
	var v viewJSON
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(r.Body), &v); err != nil {
		t.Fatalf("%s: %v\n%s", path, err, r.Body)
	}
	_ = json.Unmarshal([]byte(r.Body), &raw)
	return v, raw
}

func postNumbers(ps []viewPost) []int {
	out := make([]int, len(ps))
	for i, p := range ps {
		out[i] = p.PostNumber
	}
	return out
}

// parity:action:topics#show
// parity:route:GET /t/:topic_id.:format
// parity:serializer:topic_view_serializer
// parity:serializer:post_stream_serializer_mixin
// parity:serializer:topic_view_details_serializer
func TestTopicViewFirstChunkAndStream(t *testing.T) {
	c := topicClient(t)
	v, raw := getView(t, c, "/t/20.json")
	var want []int64
	for n := 1; n <= 25; n++ {
		if n != 3 && n != 6 { // the whisper and the deleted post
			want = append(want, int64(200+n))
		}
	}
	if !slices.Equal(v.PostStream.Stream, want) {
		t.Fatalf("stream %v, want %v", v.PostStream.Stream, want)
	}
	if got := postNumbers(v.PostStream.Posts); len(got) != 20 || got[2] != 4 || got[19] != 22 {
		t.Fatalf("first chunk %v", got)
	}
	if _, ok := raw["suggested_topics"]; ok {
		t.Fatal("a topic with a next page has no suggested topics")
	}
	assertViewAttributes(t, v)
}

func assertViewAttributes(t *testing.T, v viewJSON) {
	t.Helper()
	if v.ChunkSize != 20 || v.HighestPostNumber != 25 || v.CurrentPostNumber != 1 || v.DraftKey != "topic_20" {
		t.Fatalf("view %+v", v)
	}
	if v.Details.CanEdit || v.Details.CreatedBy.Username != "alice" || len(v.Details.Participants) != 2 || v.ParticipantCount != 2 {
		t.Fatalf("details %+v participant_count %d", v.Details, v.ParticipantCount)
	}
	if len(v.TimelineLookup) == 0 || v.TimelineLookup[0][0] != 1 {
		t.Fatalf("timeline %v", v.TimelineLookup)
	}
}

// parity:serializer:post_serializer
// parity:serializer:basic_post_serializer
func TestTopicViewPostSerializerAnonymous(t *testing.T) {
	c := topicClient(t)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values
		('public_user_custom_fields', 1, 'city', now(), now())`)
	mustExec(t, c.Context(), `insert into user_custom_fields (user_id, name, value, created_at, updated_at) values
		(2, 'city', 'Paris', now(), now()), (2, 'secret', 'x', now(), now())`)
	v, _ := getView(t, c, "/t/long-topic/20.json")
	r := c.Get("/t/long-topic/20.json")
	if !strings.Contains(r.Body, `"user_custom_fields":{"city":"Paris"}`) || strings.Contains(r.Body, "secret") {
		t.Fatalf("user custom fields: only public ones are serialized")
	}
	byNumber := map[int]viewPost{}
	for _, p := range v.PostStream.Posts {
		byNumber[p.PostNumber] = p
	}
	assertAnonymousPosts(t, byNumber)
}

func assertAnonymousPosts(t *testing.T, byNumber map[int]viewPost) {
	t.Helper()
	first := byNumber[1]
	if first.Cooked != "<p>The <strong>first</strong> post</p>" || first.Read == nil || !*first.Read ||
		first.PostURL != "/t/long-topic/20/1" || first.Username != "alice" {
		t.Fatalf("first post %+v", first)
	}
	hidden := byNumber[5]
	if !hidden.Hidden || !hidden.CookedHidden || !strings.Contains(hidden.Cooked, "flagged by the community") {
		t.Fatalf("hidden post %+v", hidden)
	}
	small := byNumber[4]
	if small.PostType != 3 || small.ActionCode != "closed.enabled" || small.Cooked != "" {
		t.Fatalf("small action %+v", small)
	}
	if liked := byNumber[2]; len(liked.Actions) != 1 || liked.Actions[0].ID != 2 || liked.Actions[0].Count != 3 {
		t.Fatalf("likes %+v", liked.Actions)
	}
}

// parity:route:GET /t/:slug/:topic_id.:format
// parity:route:GET /t/:slug/:topic_id/:post_number.:format
func TestTopicViewPagesAndPostNumber(t *testing.T) {
	c := topicClient(t)
	v, raw := getView(t, c, "/t/long-topic/20.json?page=2")
	if got := postNumbers(v.PostStream.Posts); !slices.Equal(got, []int{23, 24, 25}) {
		t.Fatalf("page 2 %v", got)
	}
	if _, ok := raw["suggested_topics"]; !ok {
		t.Fatal("the last page includes suggested topics")
	}
	v, _ = getView(t, c, "/t/long-topic/20/22.json")
	if got := postNumbers(v.PostStream.Posts); len(got) != 20 || got[0] != 5 || got[1] != 7 || v.CurrentPostNumber != 22 {
		t.Fatalf("near 22: %v (current %d)", got, v.CurrentPostNumber)
	}
}

// parity:route:GET /t/:id
// parity:route:GET /t/:topic_id
func TestTopicViewRedirects(t *testing.T) {
	c := topicClient(t).WithoutRedirects()
	for path, want := range map[string]string{
		"/t/20":                        "/t/long-topic/20",
		"/t/wrong/20.json?page=2":      "/t/long-topic/20.json?page=2",
		"/t/long-topic/20.json?page=9": "/t/long-topic/20.json?page=2",
		"/t/long-topic.json":           "/t/long-topic/20.json",
	} {
		r := c.WithHeader("Accept", "text/html").Get(path)
		r.AssertStatus(http.StatusMovedPermanently)
		if loc := r.Header.Get("Location"); !strings.HasSuffix(loc, want) {
			t.Errorf("%s: Location %q, want …%s", path, loc, want)
		}
	}
}

// parity:action:exceptions#not_found_body
func TestTopicViewHiddenTopicsAreNotFound(t *testing.T) {
	c := topicClient(t)
	for _, path := range []string{"/t/13.json", "/t/15.json", "/t/14.json", "/t/99999.json", "/t/nothing.json"} {
		r := c.Get(path)
		r.AssertStatus(http.StatusNotFound)
		var body struct {
			ErrorType string                `json:"error_type"`
			Extras    struct{ HTML string } `json:"extras"`
		}
		if err := json.Unmarshal([]byte(r.Body), &body); err != nil || body.ErrorType != "not_found" || body.Extras.HTML == "" {
			t.Errorf("%s: %s", path, r.Body)
		}
		if strings.Contains(r.Body, "csp_nonce_placeholder") {
			t.Errorf("%s: an unreplaced nonce placeholder", path)
		}
	}
	c.Get("/t/14/posts.json").AssertStatus(http.StatusForbidden) // a message asks for a login
	c.Get("/t/15/post_ids.json").AssertStatus(http.StatusNotFound)
	r := c.Get("/t/12.json") // unlisted: readable by link, not indexed
	r.AssertStatus(http.StatusOK)
	if got := r.Header.Get("X-Robots-Tag"); got != "noindex" {
		t.Errorf("unlisted X-Robots-Tag %q", got)
	}
}

// parity:action:topics#posts
// parity:route:GET /t/:topic_id/posts
// parity:serializer:topic_view_posts_serializer
// parity:serializer:suggested_topics_mixin
// parity:serializer:suggested_topic_serializer
func TestTopicPostsNeverLeakOtherPosts(t *testing.T) {
	c := topicClient(t)
	// 15: a staff-only topic's post, 14: a message's, 203: the whisper,
	// 206: the deleted reply, 300: another topic's; 205 is hidden but listed.
	r := c.Get("/t/20/posts.json?post_ids[]=15&post_ids[]=14&post_ids[]=203&post_ids[]=206&post_ids[]=300&post_ids[]=205&post_ids[]=207")
	r.AssertStatus(http.StatusOK)
	var v viewJSON
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(r.Body), &v); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal([]byte(r.Body), &raw)
	if got := postNumbers(v.PostStream.Posts); !slices.Equal(got, []int{5, 7}) {
		t.Fatalf("posts %v", got)
	}
	if _, ok := raw["suggested_topics"]; ok || v.ID != 20 {
		t.Fatalf("posts body %s", r.Body)
	}
	r = c.Get("/t/20/posts.json?post_ids[]=225&include_suggested=true")
	if !strings.Contains(r.Body, `"suggested_topics":[`) {
		t.Fatalf("include_suggested: %s", r.Body)
	}
}

// parity:action:topics#post_ids
// parity:route:GET /t/:topic_id/post_ids
func TestTopicPostIDsAfterAPostNumber(t *testing.T) {
	c := topicClient(t)
	r := c.Get("/t/20/post_ids.json?post_number=20")
	r.AssertStatus(http.StatusOK)
	if r.Body != `{"post_ids":[221,222,223,224,225]}` {
		t.Fatalf("post_ids %s", r.Body)
	}
}

// parity:route:GET /t/:slug/:topic_id
func TestTopicHTMLPreloadAndNoscript(t *testing.T) {
	c := topicClient(t)
	mustExec(t, c.Context(), `update posts set cooked = '<p>inline <em>html</em></p>' where id = 16`)
	r := c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").Get("/t/script-title/16")
	r.AssertStatus(http.StatusOK)
	body := r.Body
	if keys, values := preloadKeys(t, body); keys[0] != "topic_16" || !strings.Contains(values["topic_16"], `"fancy_title":"&lt;script&gt;`) {
		t.Fatalf("preload keys %v", keys)
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatal("the hostile title is not escaped")
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt; in a title 👋 - General - ") {
		t.Fatalf("title: %s", between(body, "<title>", "</title>"))
	}
	if !strings.Contains(body, "<p>inline <em>html</em></p>") {
		t.Fatal("cooked is written as stored in the noscript")
	}
}

func between(s, a, b string) string {
	_, rest, _ := strings.Cut(s, a)
	out, _, _ := strings.Cut(rest, b)
	return out
}

// parity:model:incoming_link
func TestTopicHTMLVisitFromAnotherSiteAddsIncomingLink(t *testing.T) {
	c := topicClient(t)
	c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html").WithHeader("Referer", "https://www.example.com/a/b?x=1").
		Get("/t/long-topic/20").AssertStatus(http.StatusOK)
	n, err := db.SelectOne[int](c.Context(), `select count(*) from incoming_links l join incoming_referers r on r.id = l.incoming_referer_id
		join incoming_domains d on d.id = r.incoming_domain_id where l.post_id = 201 and r.path = '/a/b' and d.name = 'www.example.com' and d.https`)
	if err != nil || n != 1 {
		t.Fatalf("incoming links %d (%v)", n, err)
	}
	c.Get("/t/long-topic/20.json").AssertStatus(http.StatusOK) // JSON visits are not tracked
	counts, err := db.SelectOne[int](c.Context(), `select incoming_link_count from topics where id = 20`)
	if err != nil || counts != 1 {
		t.Fatalf("topic incoming_link_count %d (%v)", counts, err)
	}
}

// A referer Ruby's URI.parse refuses (non-ASCII, spaces) writes nothing,
// and one whose host does not fit incoming_domains fails the deferred
// write in the reference: neither ever fails the page.
func TestTopicHTMLCraftedReferersNeverFailThePage(t *testing.T) {
	c := topicClient(t)
	browser := c.WithHeader("User-Agent", browserUA).WithHeader("Accept", "text/html")
	for _, ref := range []string{
		"https://" + strings.Repeat("a", 150) + ".example.com/x",
		"https://www.example.com/" + strings.Repeat("é", 900),
		"https://www.example.com/a b",
	} {
		browser.WithHeader("Referer", ref).Get("/t/long-topic/20").AssertStatus(http.StatusOK)
	}
	for _, table := range []string{"incoming_links", "incoming_referers", "incoming_domains"} {
		c.AssertDatabaseCount(table, 0)
	}
}

func TestTopicSuggestedNeverOffersRestrictedTopics(t *testing.T) {
	c := topicClient(t)
	ctx := c.Context()
	mustExec(t, ctx, `insert into categories (id, name, name_lower, slug, user_id, position, color, parent_category_id, read_restricted, created_at, updated_at)
		values (7, 'Secret Sub', 'secret sub', 'secret-sub', -1, 6, 'E45735', 4, true, now(), now())`)
	mustExec(t, ctx, `insert into category_groups (category_id, group_id, permission_type, created_at, updated_at) values (7, 3, 1, now(), now())`)
	mustExec(t, ctx, `insert into topics (id, title, fancy_title, slug, user_id, last_post_user_id, category_id, archetype, posts_count,
			created_at, updated_at, bumped_at, last_posted_at, visible) values
		(22, 'Secret topic', 'Secret topic', 'secret', 1, 1, 7, 'regular', 1, now(), now(), now(), now(), true)`)
	mustExec(t, ctx, `insert into posts (id, user_id, topic_id, post_number, raw, cooked, created_at, updated_at, sort_order, last_version_at)
		values (400, 1, 22, 1, 'raw', '<p>secret</p>', now(), now(), 1, now())`)
	// The cached random pools name the restricted topics too.
	if err := redis.From(ctx).RPush(ctx, "default:random_topic_cache_", 22, 15, 17).Err(); err != nil {
		t.Fatal(err)
	}
	if err := redis.From(ctx).RPush(ctx, "default:random_topic_cache_4", 22, 15, 17).Err(); err != nil {
		t.Fatal(err)
	}
	body := c.Get("/t/21.json").Body
	var v struct {
		Suggested []struct{ ID int64 } `json:"suggested_topics"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Suggested) == 0 {
		t.Fatalf("no suggested topics: %s", body)
	}
	for _, s := range v.Suggested {
		if s.ID == 22 || s.ID == 15 {
			t.Fatalf("restricted topic %d suggested", s.ID)
		}
	}
}

func TestTopicPrintDisabledIsForbidden(t *testing.T) {
	c := topicClient(t)
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values
		('max_prints_per_hour_per_user', 3, '0', now(), now())`)
	r := c.Get("/t/long-topic/20.json?print=true")
	r.AssertStatus(http.StatusForbidden)
	if !strings.Contains(r.Body, `"error_type":"invalid_access"`) {
		t.Fatalf("print: %s", r.Body)
	}
}

func TestTopicXHRAskingForHTMLGetsHTML(t *testing.T) {
	c := topicClient(t)
	r := c.WithHeader("X-Requested-With", "XMLHttpRequest").WithHeader("Accept", "text/html").Get("/t/long-topic/20")
	r.AssertStatus(http.StatusOK)
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("content type %q", r.Header.Get("Content-Type"))
	}
	r = c.WithHeader("X-Requested-With", "XMLHttpRequest").WithHeader("Accept", "application/json").Get("/t/long-topic/20")
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("XHR JSON content type %q", r.Header.Get("Content-Type"))
	}
}
