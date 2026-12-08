package ported_test

import (
	"strings"
	"testing"
)

// spec/requests/topics_controller_spec.rb, the anonymous examples of #show,
// #posts and #post_ids (the M1 actions); every other describe is a
// logged-in or non-M1 action.

// topicsForum is the spec's fab!s the anonymous examples read: a topic
// with a post by post_author1, an unlisted topic, a message, users and a
// staff-only category.
type topicsFixture struct {
	*forum
	author1, author2, user int64
	main, invisible, pm    int64
	staffCategory          int64
}

func topicsForum(t *testing.T) *topicsFixture {
	f := newForum(t)
	x := &topicsFixture{forum: f}
	x.user = f.user("user", userOpts{})
	x.author1 = f.user("post_author1", userOpts{})
	x.author2 = f.user("post_author2", userOpts{})
	x.staffCategory = f.category("Staff cat", categoryOpts{readGroup: 3})
	f.setting("personal_message_enabled_groups", "0")
	x.main = f.topic(topicOpts{user: x.author1, title: "The topic of the topics spec"})
	x.invisible = f.topic(topicOpts{user: x.author1, title: "An invisible topic in the spec", visible: ptr(false)})
	x.pm = f.topic(topicOpts{user: x.author1, title: "A private message of the spec", archetype: "private_message"})
	return x
}

func (x *topicsFixture) url(id int64) string {
	slug, err := selectOne[string](x.forum, `select coalesce(slug, '') from topics where id = ?`, id)
	if err != nil {
		x.t.Fatal(err)
	}
	return "/t/" + slug + "/" + itoa(id)
}

func count(t *testing.T, f *forum, table string) int64 {
	t.Helper()
	n, err := selectOne[int64](f, `select count(*) from `+table)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowServesACachedTopicUntilItsTTL(t *testing.T) {
	t.Skip("sets GlobalSetting anon_cache_store_threshold: global settings overrides are not modelled; the anonymous cache's store/true cycle is covered by tests/feature/anoncache_test.go")
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowNotAllowed(t *testing.T) {
	t.Skip(loggedIn + " (2 examples)")
}

// "shows a descriptive error message containing the group name"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowAllowedToAGroupNamesTheGroup(t *testing.T) {
	x := topicsForum(t)
	g := x.group("joinable")
	x.exec(`update groups set public_admission = true where id = ?`, g)
	cat := x.category("Group cat", categoryOpts{readGroup: g})
	topic := x.topic(topicOpts{category: cat, user: x.author1})
	x.setting("detailed_404", "true")
	r := x.getJSON("/t/" + itoa(topic) + ".json").AssertStatus(403)
	extras := dig(decode(t, r), "extras")
	if dig(extras, "title") != "Access denied" { // js.errors.reasons.forbidden
		t.Errorf("extras.title %v", dig(extras, "title"))
	}
	h, _ := dig(extras, "html").(string)
	if !strings.Contains(h, "You need to request membership to the &#39;joinable&#39; group to see this topic.") && !strings.Contains(h, "You need to request membership to the 'joinable' group to see this topic.") || !strings.Contains(h, "Join Group") {
		t.Errorf("extras.html %q", truncate(h))
	}
	body := x.browser("/t/" + itoa(topic)).AssertStatus(403).Body
	if !strings.Contains(htmlTitle(body), "Access denied") {
		t.Errorf("title %q", htmlTitle(body))
	}
}

// "correctly renders canonicals"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRendersCanonicals(t *testing.T) {
	x := topicsForum(t)
	r := x.browser("/t/"+itoa(x.main)+"?slug=the-topic-of-the-topics-spec").AssertOK().AssertHeader("Cache-Control", "no-cache, no-store")
	if n := len(canonicalRe.FindAllString(r.Body, -1)); n != 1 {
		t.Fatalf("%d canonical links", n)
	}
}

// "returns 301 even if slug does not match URL"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRedirectsAWrongSlug(t *testing.T) {
	x := topicsForum(t)
	x.getJSON("/t/" + itoa(x.invisible) + ".json?slug=an-invisible-topic-in-the-spec").AssertOK()
	x.getJSON("/t/" + itoa(x.main) + ".json?slug=just-guessing").AssertStatus(301)
	x.getJSON("/t/the-topic-of-the-topics-spec.json").AssertStatus(301)
}

// "returns the public topic without recording a view or an incoming link"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowJSONRecordsNoViewOrIncomingLink(t *testing.T) {
	x := topicsForum(t)
	views, links := count(t, x.forum, "topic_views"), count(t, x.forum, "incoming_links")
	r := x.getJSON(x.url(x.main) + ".json").AssertOK()
	if r.Header.Get("X-Robots-Tag") != "" || r.Header.Get("Discourse-Readonly") != "" {
		t.Fatalf("X-Robots-Tag %q, Discourse-Readonly %q", r.Header.Get("X-Robots-Tag"), r.Header.Get("Discourse-Readonly"))
	}
	if count(t, x.forum, "topic_views") != views || count(t, x.forum, "incoming_links") != links {
		t.Fatal("a view or an incoming link was recorded")
	}
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowTagsAndTopicLinks(t *testing.T) {
	t.Skip("tags (M6) and topic links (TopicLink rows are written by posting, M3): 6 examples")
}

// "keeps the preview params when redirecting a short topic URL"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowKeepsPreviewParamsOnRedirect(t *testing.T) {
	x := topicsForum(t)
	r := x.browser("/t/" + itoa(x.main) + "?preview_theme_id=9999&preview_base_font=lora&preview_heading_font=roboto&preview_component_ids=12,13").AssertStatus(301)
	want := x.url(x.main) + "?preview_theme_id=9999&preview_base_font=lora&preview_heading_font=roboto&preview_component_ids=12%2C13"
	if got := location(t, r); got != want {
		t.Fatalf("Location %q, want %q", got, want)
	}
}

// "shows a blank-slug topic without redirecting"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowBlankSlugTopic(t *testing.T) {
	x := topicsForum(t)
	x.exec(`update topics set title = '', slug = null where id = ?`, x.main)
	x.browser("/t/" + itoa(x.main)).AssertOK()
}

// "with paginated posts": the reference stubs a chunk size of 2; Disgo's
// chunk is TopicView's 20, so the topic holds enough posts for the pages.
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowPaginatedPostsRedirects(t *testing.T) {
	x := topicsForum(t)
	paginated := x.topic(topicOpts{user: x.author1, title: "A paginated topic of the spec"})
	for range 40 {
		x.post(paginated, x.author1, "a paginated reply", postOpts{})
	}
	u := x.url(paginated)
	t.Run("redirects over-range pages to the last page, preserving the locale", func(t *testing.T) {
		if got := location(t, x.browser(u+"?page=5")); got != u+"?page=3" {
			t.Fatalf("Location %q", got)
		}
		if got := location(t, x.browser(u+"?page=5&tl=ja")); got != u+"?page=3&tl=ja" {
			t.Fatalf("Location %q", got)
		}
	})
	t.Run("omits page one from redirects, preserving the locale", func(t *testing.T) {
		tu := x.url(x.main)
		if got := location(t, x.getJSON(tu+".json?page=2")); got != tu+".json" {
			t.Fatalf("Location %q", got)
		}
		if got := location(t, x.browser(tu+"?page=2&tl=ja")); got != tu+"?tl=ja" {
			t.Fatalf("Location %q", got)
		}
	})
	t.Run("uses the viewer-visible post count to find the last page", func(t *testing.T) { t.Skip(loggedIn) })
}

// "redirects slug-only URLs, retaining only valid navigation parameters"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRedirectsSlugOnlyURLs(t *testing.T) {
	x := topicsForum(t)
	u := x.url(x.main)
	for path, want := range map[string]string{
		"":                         u,
		"?post_number=42":          u + "/42",
		"?post_number=42&page=123": u + "/42?page=123",
		"?post_number=42&page[]=2": u + "/42?page=1",
		"?silly_param=hehe":        u,
	} {
		if got := location(t, x.browser("/t/the-topic-of-the-topics-spec"+path)); got != want {
			t.Errorf("%s: Location %q, want %q", path, got, want)
		}
	}
}

// "resolves numeric-looking slugs before looking up a topic ID"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowResolvesNumericLookingSlugs(t *testing.T) {
	x := topicsForum(t)
	dest := x.topic(topicOpts{user: x.author1, title: "The destination topic"})
	x.exec(`update topics set slug = ? where id = ?`, itoa(dest)+"-reasons-discourse-is-awesome", x.main)
	if got := location(t, x.browser("/t/"+itoa(dest)+"-reasons-discourse-is-awesome")); got != x.url(x.main) {
		t.Fatalf("Location %q, want %q", got, x.url(x.main))
	}
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRejectsArraysAsTopicIDs(t *testing.T) {
	t.Skip("requests /t/:id/summary, which is not routed (M1-followups Topic routes not ported)")
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowNestedRepliesDefault(t *testing.T) {
	t.Skip("nested replies are not ported (M1-followups Topic view extras); 3 examples, one logged in")
}

// "returns not found for unknown slugs, missing IDs, and IDs beyond database limits"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowNotFound(t *testing.T) {
	x := topicsForum(t)
	for _, p := range []string{"/t/nope-nope.json", "/t/made-up-topic-slug/123456.json", "/t/made-up-topic-slug/5014217323220164041.json"} {
		if r := x.getJSON(p); r.Status != 404 {
			t.Errorf("%s: status %d", p, r.Status)
		}
	}
}

// "doesn't use print mode when print equals false"
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowPrintFalseIsNotPrintMode(t *testing.T) {
	x := topicsForum(t)
	x.setting("max_prints_per_hour_per_user", "0")
	x.getJSON(x.url(x.main) + ".json?print=false").AssertOK()
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowQueryCountsLocalizationAndBadges(t *testing.T) {
	t.Skip("SQL query counts, content localization and plugin badges: 6 examples (query counts are tracked by the bench profiles)")
}

// "keeps the locale param when redirecting to the correct slug",
// "omits page zero ...", "encodes the locale param ..."
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRedirectQueryParams(t *testing.T) {
	x := topicsForum(t)
	u := x.url(x.main)
	id := itoa(x.main)
	for path, want := range map[string]string{
		"/t/the-topic-of-the-topics-spec?tl=ja": u + "?tl=ja",
		"/t/wrong-slug/" + id + "?tl=ja":        u + "?tl=ja",
		"/t/wrong-slug/" + id + "?page=0":       u,
		"/t/wrong-slug/" + id + "?tl=en%EF%BC%8C%E4%BD%86%E4%BB%96%E4%BB%AC%E7%9A%84%E8%A7%A3%E5%86%B3%E6%96%B9%E6%A1%88": u + "?tl=en%EF%BC%8C%E4%BD%86%E4%BB%96%E4%BB%AC%E7%9A%84%E8%A7%A3%E5%86%B3%E6%96%B9%E6%A1%88",
	} {
		r := x.browser(path)
		if got := location(t, r); r.Status != 301 || got != want {
			t.Errorf("%s: %d Location %q, want %q", path, r.Status, got, want)
		}
	}
}

// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowRedirectModifier(t *testing.T) {
	t.Skip("plugin modifiers: the plugin API arrives with the plugin milestones (M9+)")
}

// "returns a 404 when slug and topic id do not match a topic" (a nil slug exists)
//
// parity:spec:spec/requests/topics_controller_spec.rb
func TestTopicsController_ShowNilSlugTopicDoesNotMatch(t *testing.T) {
	x := topicsForum(t)
	x.exec(`update topics set slug = null where id = ?`, x.invisible)
	x.getJSON("/t/made-up-topic-slug/123123.json").AssertStatus(404)
}
