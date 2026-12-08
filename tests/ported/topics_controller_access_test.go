package ported_test

import (
	"strings"
	"testing"
)

// The "with permission errors" contexts an anonymous visitor reaches.
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowPermissionErrors(t *testing.T) {
	type topics struct{ normal, secure, private, deleted, deletedSecure, deletedPrivate, accessible int64 }
	setup := func(t *testing.T) (*topicsFixture, topics) {
		x := topicsForum(t)
		allowed := x.group("allowed_group")
		accessible := x.group("accessible_group")
		x.exec(`update groups set public_admission = true where id = ?`, accessible)
		secureCat := x.category("Secure cat", categoryOpts{readGroup: allowed})
		accessibleCat := x.category("Accessible cat", categoryOpts{readGroup: accessible})
		var tp topics
		tp.normal = x.topic(topicOpts{user: x.author1, title: "A normal topic of the access spec"})
		tp.secure = x.topic(topicOpts{user: x.author1, category: secureCat, title: "A secure topic of the access spec"})
		tp.private = x.topic(topicOpts{user: x.author1, archetype: "private_message", title: "A private topic of the access spec"})
		tp.deleted = x.topic(topicOpts{user: x.author1, deleted: true, title: "A deleted topic of the access spec"})
		tp.deletedSecure = x.topic(topicOpts{user: x.author1, category: secureCat, deleted: true, title: "A deleted secure topic of the spec"})
		tp.deletedPrivate = x.topic(topicOpts{user: x.author1, archetype: "private_message", deleted: true, title: "A deleted private topic of the spec"})
		tp.accessible = x.topic(topicOpts{user: x.author1, category: accessibleCat, title: "A secure accessible topic of the spec"})
		return x, tp
	}
	check := func(t *testing.T, x *topicsFixture, tp topics, json bool, want [8]int) {
		t.Helper()
		format := ""
		get := x.browser
		if json {
			format, get = ".json", x.getJSON
		}
		got := [8]int{}
		for i, id := range []int64{tp.normal, tp.secure, tp.private, tp.deleted, tp.deletedSecure, tp.deletedPrivate, tp.accessible} {
			got[i] = get(x.url(id) + format).Status
		}
		got[7] = get("/t/garbage-slug/" + itoa(tp.accessible+10000) + format).Status
		if got != want {
			t.Errorf("statuses (normal, secure, private, deleted, deleted secure, deleted private, accessible, nonexistent) %v, want %v", got, want)
		}
		secureWant := want[1]
		if secureWant == 200 {
			secureWant = 301
		}
		if s := get("/t/a-secure-topic-of-the-access-spec" + format).Status; s != secureWant {
			t.Errorf("secure slug only: %d, want %d", s, secureWant)
		}
	}
	t.Run("without detailed error pages, when anonymous", func(t *testing.T) {
		x, tp := setup(t)
		x.setting("detailed_404", "false")
		check(t, x, tp, false, [8]int{200, 404, 404, 404, 404, 404, 404, 404})
	})
	t.Run("without detailed error pages, when anonymous with login required", func(t *testing.T) {
		x, tp := setup(t)
		x.setting("detailed_404", "false")
		x.setting("login_required", "true")
		check(t, x, tp, false, [8]int{302, 302, 302, 302, 302, 302, 302, 302})
	})
	t.Run("without detailed error pages, when anonymous with login required, requesting json", func(t *testing.T) {
		x, tp := setup(t)
		x.setting("detailed_404", "false")
		x.setting("login_required", "true")
		check(t, x, tp, true, [8]int{403, 403, 403, 403, 403, 403, 403, 403})
	})
	t.Run("with detailed error pages, when anonymous", func(t *testing.T) {
		x, tp := setup(t)
		x.setting("detailed_404", "true")
		check(t, x, tp, true, [8]int{200, 403, 403, 410, 403, 403, 403, 404})
	})
	t.Run("with detailed error pages, when anonymous with login required", func(t *testing.T) {
		x, tp := setup(t)
		x.setting("detailed_404", "true")
		x.setting("login_required", "true")
		check(t, x, tp, false, [8]int{302, 302, 302, 302, 302, 302, 302, 302})
	})
	t.Run("signed-in viewers (normal, allowed, moderator, admin; both error modes)", func(t *testing.T) { t.Skip(loggedIn + " (8 contexts)") })
}

// "records a view to invalid post_number", "records incoming links"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRecordsIncomingLinks(t *testing.T) {
	x := topicsForum(t)
	before := count(t, x.forum, "incoming_links")
	x.browser(x.url(x.main) + "/4294967296?u=user").AssertOK()
	if count(t, x.forum, "incoming_links") != before+1 {
		t.Fatal("no incoming link for an invalid post_number")
	}
	x.browser(x.url(x.main) + "?u=user")
	if count(t, x.forum, "incoming_links") != before+2 {
		t.Fatal("no incoming link")
	}
}

// "with print": disabled, enabled, no param
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowPrint(t *testing.T) {
	x := topicsForum(t)
	x.setting("max_prints_per_hour_per_user", "0")
	x.get(x.url(x.main) + "/print").AssertStatus(403)
	x.setting("max_prints_per_hour_per_user", "10")
	// "Rails Testing" passes as a browser only in the reference's test
	// environment (CrawlerDetection.to_matcher); a browser stands in.
	body := x.browser(x.url(x.main) + "/print").AssertOK().Body
	if !strings.Contains(body, `<body class="crawler`) || strings.Contains(body, `<meta name="fragment"`) {
		t.Fatal("the print view is not the crawler layout without the fragment meta")
	}
	body = x.browser(x.url(x.main)).AssertOK().Body
	if !strings.Contains(body, `data-discourse-entrypoint="discourse"`) || !strings.Contains(body, `<meta name="fragment"`) {
		t.Fatal("no param: not the application layout with the fragment meta")
	}
	t.Run("with restricted tags", func(t *testing.T) { t.Skip("tags: M6") })
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowVisitTrackingAndPromotion(t *testing.T) {
	t.Skip(loggedIn + " (the referer of a redirected visit needs the redirect's session; visits and promotions track users)")
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowFiltersPermalinksReplyTrees(t *testing.T) {
	t.Skip("filter=summary, permalinks and nested reply trees: M1-followups (Topic view filters, Topic 404s skip permalinks); 7 examples")
}

// "when 'login required' site setting has been enabled", not logged in
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowLoginRequired(t *testing.T) {
	x := topicsForum(t)
	x.setting("login_required", "true")
	if got := location(t, x.browser(x.url(x.main))); got != "/login" {
		t.Fatalf("Location %q, want /login", got)
	}
	x.getJSON(x.url(x.main) + ".json").AssertStatus(403)
	t.Run("api keys", func(t *testing.T) { t.Skip("API keys: M7 (2 examples)") })
	t.Run("when the user is logged in", func(t *testing.T) { t.Skip(loggedIn) })
}

// "is included for unlisted topics", "is included when allow_index_in_robots_txt is set to false"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowXRobotsTag(t *testing.T) {
	x := topicsForum(t)
	x.getJSON(x.url(x.invisible)+".json").AssertHeader("X-Robots-Tag", "noindex")
	x.setting("allow_index_in_robots_txt", "false")
	x.getJSON(x.url(x.main)+".json").AssertHeader("X-Robots-Tag", "noindex, nofollow")
	t.Run("topic_noindex modifier", func(t *testing.T) { t.Skip("plugin modifiers (M9+): 3 examples") })
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowVeryLongLinkAndUserStatus(t *testing.T) {
	t.Skip("topic links (M3) and user status (M1-followups Profile gaps): 4 examples")
}

// "uses escaped fragments only when the feature is enabled"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowEscapedFragments(t *testing.T) {
	x := topicsForum(t)
	u := x.url(x.main)
	x.setting("enable_escaped_fragments", "false")
	body := x.get(u + "?_escaped_fragment_=true").AssertOK().Body
	if !strings.Contains(body, `data-discourse-entrypoint="discourse"`) || strings.Contains(body, `<meta name="fragment"`) {
		t.Fatal("disabled: want the application layout without the fragment meta")
	}
	x.setting("enable_escaped_fragments", "true")
	body = x.get(u).AssertOK().Body
	if !strings.Contains(body, `data-discourse-entrypoint="discourse"`) || !strings.Contains(body, `<meta name="fragment"`) {
		t.Fatal("enabled: want the fragment meta")
	}
	body = x.browser(u + "?_escaped_fragment_=true").AssertOK().Body // see TestTopicsController_ShowPrint
	if !strings.Contains(body, `<body class="crawler`) || strings.Contains(body, `<meta name="fragment"`) {
		t.Fatal("escaped fragment: want the crawler layout without the fragment meta")
	}
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowClearNotificationsAndReadOnly(t *testing.T) {
	t.Skip(loggedIn + " (clear_notifications) and read-only mode (admin, M7): 3 examples")
}

const botUA = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"

// "when the first post is hidden": the three anonymous examples
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowHiddenFirstPostDoesNotLeak(t *testing.T) {
	x := topicsForum(t)
	hidden := x.topic(topicOpts{user: x.author1, title: "A topic whose first post is hidden", raw: "this is the secret hidden body text"})
	x.post(hidden, x.author1, "this reply is perfectly visible", postOpts{})
	x.exec(`update topics set excerpt = 'this is the secret hidden body text' where id = ?`, hidden)
	x.exec(`update posts set hidden = true, hidden_at = now(), hidden_reason_id = 1 where topic_id = ? and post_number = 1`, hidden)
	u := x.url(hidden)
	if body := x.c.WithHeader("User-Agent", botUA).Get(u).AssertOK().Body; strings.Contains(body, "secret hidden body") {
		t.Error("crawler meta description leaks the hidden first post")
	}
	body := x.c.WithHeader("User-Agent", botUA).Get(u + "/2").AssertOK().Body
	if strings.Contains(body, "secret hidden body") || !strings.Contains(body, "this reply is perfectly visible") {
		t.Error("crawler view of the reply leaks the first post or misses the reply")
	}
	if body := x.get(u + "/2").AssertOK().Body; strings.Contains(body, "secret hidden body") {
		t.Error("HTML description of the reply leaks the hidden first post")
	}
	t.Run("includes the first post excerpt for a viewer who can see hidden posts", func(t *testing.T) { t.Skip(loggedIn) })
}

// "keeps the visible first post excerpt but not the hidden reply in crawler metadata"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowHiddenReplyCrawlerMetadata(t *testing.T) {
	x := topicsForum(t)
	tp := x.topic(topicOpts{user: x.author1, title: "A topic whose reply is hidden", raw: "the first post visible body text"})
	x.post(tp, x.author1, "this is the secret hidden reply text", postOpts{hidden: true})
	x.exec(`update topics set excerpt = 'the first post visible body text' where id = ?`, tp)
	body := x.c.WithHeader("User-Agent", botUA).Get(x.url(tp) + "/2").AssertOK().Body
	if strings.Contains(body, "secret hidden reply") {
		t.Error("the hidden reply is in the page")
	}
	if !strings.Contains(metaContent(body, `name="description"`), "the first post visible body text") {
		t.Errorf("description %q", metaContent(body, `name="description"`))
	}
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowImageOnlyTopicAndChunks(t *testing.T) {
	t.Skip("image uploads and CDN URLs (upload store, M3); suggested topics per chunk with 1000+ posts and lazy-loaded categories: 4 examples")
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_AccessErrorsWithDetailed404Disabled(t *testing.T) {
	t.Skip(loggedIn)
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_PostIDs(t *testing.T) {
	t.Skip("asserts filter=summary and a custom TopicView filter: M1-followups (Topic view filters)")
}

// "returns the first post, optionally with raw and suggested topics"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_PostsFirstPostRawAndSuggested(t *testing.T) {
	x := topicsForum(t)
	topic := x.topic(topicOpts{user: x.author1, title: "The posts topic of the spec"})
	first := firstPost(x.forum, topic)
	x.topic(topicOpts{user: x.author2, title: "Another topic for suggestions"})
	j := decode(t, x.getJSON("/t/"+itoa(topic)+"/posts.json").AssertOK())
	if dig(j, "post_stream", "posts", 0, "id") != float64(first) || j["suggested_topics"] != nil {
		t.Fatalf("first post %v, suggested %v", dig(j, "post_stream", "posts", 0, "id"), j["suggested_topics"])
	}
	if j := decode(t, x.getJSON("/t/"+itoa(topic)+"/posts.json?include_suggested=true").AssertOK()); j["suggested_topics"] == nil {
		t.Fatal("no suggested_topics")
	}
	j = decode(t, x.getJSON("/t/"+itoa(topic)+"/posts.json?include_raw=true&post_id[]="+itoa(first)).AssertOK())
	if dig(j, "post_stream", "posts", 0, "raw") != "This is the first post of a test topic." {
		t.Fatalf("raw %v", dig(j, "post_stream", "posts", 0, "raw"))
	}
}

// "omits reply-to user names when names are disabled"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_PostsOmitReplyToNamesWhenNamesAreDisabled(t *testing.T) {
	x := topicsForum(t)
	x.setting("enable_names", "false")
	x.exec(`update users set name = 'Hidden Reply Target' where id = ?`, x.author1)
	topic := x.topic(topicOpts{user: x.author1, title: "The reply names topic"})
	reply := x.post(topic, x.author2, "a reply to the first post", postOpts{})
	x.exec(`update posts set reply_to_post_number = 1, reply_to_user_id = ? where id = ?`, x.author1, reply)
	r := x.getJSON("/t/" + itoa(topic) + "/posts.json?post_ids[]=" + itoa(reply)).AssertOK()
	var to any
	for _, p := range dig(decode(t, r), "post_stream", "posts").([]any) {
		if dig(p, "id") == float64(reply) {
			to = dig(p, "reply_to_user")
		}
	}
	if dig(to, "id") != float64(x.author1) || dig(to, "username") != "post_author1" {
		t.Fatalf("reply_to_user %v", to)
	}
	if m, _ := to.(map[string]any); m != nil {
		if _, ok := m["name"]; ok {
			t.Fatal("reply_to_user has a name")
		}
	}
	if strings.Contains(r.Body, "Hidden Reply Target") {
		t.Fatal("the name is in the body")
	}
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_PostsSummaryFilterAndLocalization(t *testing.T) {
	t.Skip("filter=summary (M1-followups Topic view filters) and content localization: 2 examples")
}
