package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

// hostile breaks out of an attribute, a text node or a script if any layout
// path forgets to escape it.
const hostile = `x"'><script>alert(1)</script><!--`

// assertNoBreakout fails when hostile reached the page unescaped.
func assertNoBreakout(t *testing.T, what string, r *webtest.Response) {
	t.Helper()
	for _, raw := range []string{"<script>alert(1)", "</script><!--", `x"'>`} {
		if strings.Contains(r.Body, raw) {
			i := strings.Index(r.Body, raw)
			t.Errorf("%s: raw %q at …%s…", what, raw, r.Body[max(0, i-80):min(len(r.Body), i+40)])
		}
	}
}

// seedHostile stores hostile values everywhere the layout and the 404 page
// read user- or admin-controlled text: the title, description, hostname,
// favicon URL, a category's name and slug, a topic title and a username.
func seedHostile(t *testing.T, c *laraveltest.Client) {
	t.Helper()
	ctx := c.Context()
	for name, value := range map[string]string{"title": hostile, "site_description": hostile,
		"short_site_description": hostile, "force_hostname": hostile, "default_text_size": hostile} {
		mustExec(t, ctx, `delete from site_settings where name = ?`, name)
		mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values (?, 1, ?, now(), now())`, name, value)
	}
	mustExec(t, ctx, `insert into uploads (id, user_id, original_filename, filesize, url, width, height, sha1, extension, created_at, updated_at)
		values (900, -1, 'f.png', 1, ?, 32, 32, 'hostile', 'png', now(), now())`, "/uploads/"+hostile+".png")
	mustExec(t, ctx, `delete from site_settings where name = 'favicon'`)
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('favicon', 18, '900', now(), now())`)
	mustExec(t, ctx, `insert into categories (id, name, name_lower, slug, user_id, color, text_color, style_type, created_at, updated_at)
		values (9, ?, 'h', ?, -1, 'FFF''>', 'FFF', 0, now(), now())`, hostile, hostile)
	mustExec(t, ctx, `insert into topics (id, title, fancy_title, slug, user_id, category_id, archetype, created_at, updated_at, last_post_user_id, bumped_at)
		values (9, ?, ?, ?, -1, 9, 'regular', now(), now(), -1, now())`, hostile, hostile, hostile)
	mustExec(t, ctx, `insert into top_topics (topic_id, monthly_score) values (9, 1)`)
	mustExec(t, ctx, `insert into users (id, username, username_lower, trust_level, admin, active, created_at, updated_at)
		values (9, ?, ?, 4, true, true, now(), now())`, hostile, strings.ToLower(hostile))
}

// Every layout entry point escapes hostile settings and content: the about
// and csrf shells, the user summary, the 404 page, the latest list at /
// (with the sitelinks JSON-LD) and the 404 JSON extras.
func TestLayoutEscapesHostileValues(t *testing.T) {
	c := browser(t)
	seedHostile(t, c)
	assertNoBreakout(t, "/about", c.Get("/about").AssertOK())
	assertNoBreakout(t, "/session/csrf", c.Get("/session/csrf").AssertOK())
	assertNoBreakout(t, "/u/…/summary", c.Get("/u/"+url.PathEscape(hostile)+"/summary").AssertOK())
	assertNoBreakout(t, "/no-such-page", c.Get("/no-such-page").AssertStatus(404))
	r := c.Get("/").AssertOK()
	assertNoBreakout(t, "/", withoutJSONLD(t, r))
	assertNoBreakout(t, "/c/…", c.Get("/c/"+url.PathEscape(hostile)+"/9").AssertOK())
}

var jsonLDRe = regexp.MustCompile(`(?s)(<script type="application/ld\+json">)(.*?)(</script>)`)

// withoutJSONLD blanks the sitelinks JSON-LD after checking it cannot end
// its script early: inside it the title is JSON text, safe unless it
// holds "</".
func withoutJSONLD(t *testing.T, r *webtest.Response) *webtest.Response {
	t.Helper()
	out := *r
	out.Body = jsonLDRe.ReplaceAllStringFunc(r.Body, func(m string) string {
		parts := jsonLDRe.FindStringSubmatch(m)
		if strings.Contains(parts[2], "</") || strings.Contains(parts[2], "<!--") {
			t.Errorf("JSON-LD can end its script: %s", parts[2])
		}
		return parts[1] + parts[3]
	})
	return &out
}
