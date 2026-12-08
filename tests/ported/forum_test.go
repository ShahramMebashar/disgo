// Package ported_test holds Go ports of the reference's request specs
// (spec §9 "ported tests"): the anonymous examples of the controllers M1
// ports, one Go test per Ruby example, each asserting the status and fields
// the Ruby example asserts. An example that needs a signed-in user is
// skipped with "logged-in: M2"; one that needs an unported subsystem names
// the milestone that ports it.
package ported_test

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/redis"
	"go.laravel.com/webtest"

	"app/tests"
)

// forum is a fresh database with the rows the reference's fabricators make,
// written as SQL: the system user, an admin and the uncategorized category.
type forum struct {
	t   *testing.T
	c   *laraveltest.Client
	ctx context.Context
	ids map[string]int64
}

func newForum(t *testing.T) *forum {
	t.Helper()
	// Its own Redis databases: go test runs this package beside
	// tests/feature, whose tests keep state in 15 and 14, and newForum
	// flushes on every write.
	c := tests.New(t, laraveltest.Env(map[string]string{"REDIS_DB": "13", "REDIS_CACHE_DB": "12"}))
	ctx := c.Context()
	if err := redis.From(ctx).FlushDB(ctx).Err(); err != nil {
		t.Fatalf("redis: %v", err)
	}
	f := &forum{t: t, c: c, ctx: ctx, ids: map[string]int64{"users": 0, "categories": 1, "topics": 0, "posts": 0}}
	f.exec(`insert into users (id, username, username_lower, name, trust_level, admin, moderator, active, created_at, updated_at)
		values (-1, 'system', 'system', 'system', 4, true, true, true, now(), now())`)
	f.exec(`insert into categories (id, name, name_lower, slug, user_id, position, color, created_at, updated_at)
		values (1, 'Uncategorized', 'uncategorized', 'uncategorized', -1, 0, '0088CC', now(), now())`)
	f.setting("uncategorized_category_id", "1")
	f.user("admin1", userOpts{admin: true, trustLevel: 4})
	return f
}

// exec writes rows. Each Ruby example starts with an empty anonymous page
// cache; a Go test that writes between requests to one URL drops it too.
func (f *forum) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := db.Exec(f.ctx, query, args...); err != nil {
		f.t.Fatal(err)
	}
	if err := redis.From(f.ctx).FlushDB(f.ctx).Err(); err != nil {
		f.t.Fatal(err)
	}
}

func (f *forum) next(table string) int64 {
	f.ids[table]++
	return f.ids[table]
}

// setting is SiteSetting.<name> = value.
func (f *forum) setting(name, value string) {
	f.t.Helper()
	f.exec(`delete from site_settings where name = ?`, name)
	f.exec(`insert into site_settings (name, data_type, value, created_at, updated_at) values (?, 1, ?, now(), now())`, name, value)
}

type userOpts struct {
	name                       string
	trustLevel                 int
	admin, moderator, inactive bool
	staged, hideProfile        bool
	bio                        string
}

// user is Fabricate(:user): an active trust level 1 user with stats,
// options and a profile.
func (f *forum) user(username string, o userOpts) int64 {
	f.t.Helper()
	id := f.next("users")
	tl := o.trustLevel
	if tl == 0 && !o.admin {
		tl = 1
	}
	var name any
	if o.name != "" {
		name = o.name
	}
	f.exec(`insert into users (id, username, username_lower, name, trust_level, admin, moderator, active, staged, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, now() - interval '30 days', now())`,
		id, username, strings.ToLower(username), name, tl, o.admin, o.moderator, !o.inactive, o.staged)
	f.exec(`insert into user_stats (user_id, new_since) values (?, now())`, id)
	f.exec(`insert into user_options (user_id, hide_profile) values (?, ?)`, id, o.hideProfile)
	f.exec(`insert into user_profiles (user_id, bio_raw, bio_cooked, views) values (?, nullif(?, ''), nullif(?, ''), 0)`, id, o.bio, cookedBio(o.bio))
	return id
}

func cookedBio(raw string) string {
	if raw == "" {
		return ""
	}
	return "<p>" + raw + "</p>"
}

type categoryOpts struct {
	slug, description string
	parent            int64
	// readGroup restricts the category to one group (Fabricate(:private_category)).
	readGroup int64
}

// category is Fabricate(:category) with its definition topic.
func (f *forum) category(name string, o categoryOpts) int64 {
	f.t.Helper()
	id := f.next("categories")
	slug := o.slug
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	}
	var parent any
	if o.parent != 0 {
		parent = o.parent
	}
	f.exec(`insert into categories (id, name, name_lower, slug, user_id, position, color, description, parent_category_id, read_restricted, created_at, updated_at)
		values (?, ?, ?, ?, -1, ?, '0088CC', nullif(?, ''), ?, ?, now(), now())`,
		id, name, strings.ToLower(name), slug, id, o.description, parent, o.readGroup != 0)
	if o.readGroup != 0 {
		f.exec(`insert into category_groups (category_id, group_id, permission_type, created_at, updated_at) values (?, ?, 1, now(), now())`, id, o.readGroup)
	}
	def := f.topic(topicOpts{title: "About the " + name + " category", user: -1, category: id, raw: o.description})
	f.exec(`update categories set topic_id = ? where id = ?`, def, id)
	return id
}

type topicOpts struct {
	title, raw, slug  string
	user, category    int64
	archetype         string
	visible           *bool
	deleted, closed   bool
	pinnedGlobally    bool
	pinned            bool
	minutesAgo, views int
}

// topic is Fabricate(:topic_with_op): a topic and its first post.
func (f *forum) topic(o topicOpts) int64 {
	f.t.Helper()
	id := f.next("topics")
	if o.title == "" {
		o.title = fmt.Sprintf("This is a test topic number %d", id)
	}
	if o.slug == "" {
		o.slug = slugOf(o.title)
	}
	if o.user == 0 {
		o.user = 1
	}
	if o.archetype == "" {
		o.archetype = "regular"
	}
	var cat any
	if o.archetype != "private_message" {
		cat = int64(1)
		if o.category != 0 {
			cat = o.category
		}
	}
	visible := o.visible == nil || *o.visible
	f.exec(`insert into topics (id, title, fancy_title, slug, user_id, last_post_user_id, category_id, archetype, posts_count, highest_post_number,
			views, created_at, updated_at, bumped_at, last_posted_at, visible, closed, deleted_at, pinned_at, pinned_globally)
		values (?, ?, ?, ?, ?, ?, ?, ?, 1, 1, ?, now() - make_interval(mins => ?), now(), now() - make_interval(mins => ?), now() - make_interval(mins => ?),
			?, ?, case when ? then now() end, case when ? then now() end, ?)`,
		id, o.title, o.title, o.slug, o.user, o.user, cat, o.archetype, o.views, o.minutesAgo, o.minutesAgo, o.minutesAgo,
		visible, o.closed, o.deleted, o.pinned || o.pinnedGlobally, o.pinnedGlobally)
	raw := o.raw
	if raw == "" {
		raw = "This is the first post of a test topic."
	}
	f.post(id, o.user, raw, postOpts{})
	return id
}

type postOpts struct {
	postType int
	hidden   bool
	deleted  bool
}

// post is Fabricate(:post): the next post of the topic.
func (f *forum) post(topic, user int64, raw string, o postOpts) int64 {
	f.t.Helper()
	id := f.next("posts")
	pt := o.postType
	if pt == 0 {
		pt = 1
	}
	f.exec(`insert into posts (id, user_id, topic_id, post_number, raw, cooked, post_type, hidden, deleted_at, created_at, updated_at, sort_order, last_version_at)
		values (?, ?, ?, (select coalesce(max(post_number), 0) + 1 from posts where topic_id = ?), ?, ?, ?, ?, case when ? then now() end, now(), now(),
			(select coalesce(max(post_number), 0) + 1 from posts where topic_id = ?), now())`,
		id, user, topic, topic, raw, "<p>"+raw+"</p>", pt, o.hidden, o.deleted, topic)
	f.exec(`update topics set posts_count = (select count(*) from posts where topic_id = ? and deleted_at is null),
		highest_post_number = (select max(post_number) from posts where topic_id = ?) where id = ?`, topic, topic, topic)
	return id
}

func slugOf(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

func ptr[T any](v T) *T { return &v }

// get is an anonymous request; json asks for the JSON format the way the
// Ember app does.
func (f *forum) get(path string) *webtest.Response { return f.c.Get(path) }

func (f *forum) getJSON(path string) *webtest.Response {
	return f.c.WithHeader("Accept", "application/json").Get(path)
}

func decode(t *testing.T, r *webtest.Response) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Body), &m); err != nil {
		t.Fatalf("decode %q: %v", truncate(r.Body), err)
	}
	return m
}

func truncate(s string) string {
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}

// dig walks a decoded JSON value by object keys and array indexes.
func dig(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			a, _ := v.([]any)
			if k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}

// pluck is parsed_body[...].pluck(key) for a list of objects.
func pluck(v any, key string) []any {
	a, _ := v.([]any)
	out := make([]any, 0, len(a))
	for _, x := range a {
		m, _ := x.(map[string]any)
		out = append(out, m[key])
	}
	return out
}

// ids are pluck("id") as int64s.
func ids(v any) []int64 {
	var out []int64
	for _, x := range pluck(v, "id") {
		n, _ := x.(float64)
		out = append(out, int64(n))
	}
	return out
}

func sameIDs(got, want []int64) bool {
	if len(got) != len(want) {
		return false
	}
	seen := map[int64]int{}
	for _, g := range got {
		seen[g]++
	}
	for _, w := range want {
		seen[w]--
		if seen[w] < 0 {
			return false
		}
	}
	return true
}

const loggedIn = "logged-in: M2"

// featureTopics is CategoryFeaturedTopic.feature_topics: each category
// features its own and its descendants' listed topics, newest bump first
// (category definitions excluded).
func (f *forum) featureTopics() {
	f.t.Helper()
	f.exec(`delete from category_featured_topics`)
	f.exec(`insert into category_featured_topics (category_id, topic_id, rank, created_at, updated_at)
		with recursive tree(root, id) as (
			select id, id from categories
			union all
			select tree.root, c.id from categories c join tree on c.parent_category_id = tree.id
		)
		select tree.root, t.id, row_number() over (partition by tree.root order by t.bumped_at desc) - 1, now(), now()
		from tree join topics t on t.category_id = tree.id
		where t.visible and t.deleted_at is null and t.archetype = 'regular'
			and t.id not in (select topic_id from categories where topic_id is not null)`)
}

// group is Fabricate(:group).
func (f *forum) group(name string) int64 {
	f.t.Helper()
	id, err := db.SelectOne[int64](f.ctx, `insert into groups (name, created_at, updated_at) values (?, now(), now()) returning id`, name)
	if err != nil {
		f.t.Fatal(err)
	}
	return id
}

// browserUA is a desktop browser: crawlers get the crawler layout.
const browserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

// siteTitle is the default title setting: the reference's "Discourse"
// under the rebrand map (oracle/rebrand.yaml).
const siteTitle = "Disgo"

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

var titleRe = regexp.MustCompile(`(?s)<title>(.*?)</title>`)

func htmlTitle(body string) string {
	m := titleRe.FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return html.UnescapeString(strings.TrimSpace(m[1]))
}

var preloadRe = regexp.MustCompile(`(?s)<script[^>]*id="data-preloaded"[^>]*>(.*?)</script>`)

// preloaded is the layout's data-preloaded payload: key to JSON text.
func preloaded(t *testing.T, body string) map[string]string {
	t.Helper()
	m := preloadRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no data-preloaded script")
	}
	var out map[string]string
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &out); err != nil {
		t.Fatalf("preload: %v", err)
	}
	return out
}

func selectOne[T any](f *forum, query string, args ...any) (T, error) {
	return db.SelectOne[T](f.ctx, query, args...)
}

var canonicalRe = regexp.MustCompile(`<link rel="canonical" href="([^"]*)"`)

// metaContent is the decoded content of the first <meta> with attr.
func metaContent(body, attr string) string {
	re := regexp.MustCompile(`<meta ` + regexp.QuoteMeta(attr) + ` content="([^"]*)"`)
	m := re.FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return html.UnescapeString(m[1])
}
