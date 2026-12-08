package harness

import (
	"net/http"
	"strings"
	"testing"
)

func sidesWith(ref, dis string) []*side {
	return []*side{
		{name: "ref", resp: &response{200, http.Header{}, []byte(ref)}},
		{name: "disgo", resp: &response{200, http.Header{}, []byte(dis)}},
	}
}

func preloadCase() Case { return Case{ID: "p", Compare: Compare{Body: "html+preload"}} }

// doc wraps a preload script the way the reference's application layout
// does (checked against live /latest HTML: JSON text content, values double
// encoded, inner "<" escaped as <).
func doc(preload, body string) string {
	return `<!DOCTYPE html><html><head></head><body><discourse-assets-json>` +
		`<script type="application/json" id="data-preloaded">` + preload + `</script>` +
		`</discourse-assets-json>` + body + `</body></html>`
}

func TestPreloadModeDiffsEachKeyAsJSON(t *testing.T) {
	ref := doc(`{"site":"{\"a\":1}","siteSettings":"{\"title\":\"x\"}"}`, `<p>x</p>`)
	dis := doc(`{"site":"{\"a\":2}","siteSettings":"{\"title\":\"x\"}"}`, `<p>x</p>`)
	d := responseDiffs(Config{}, preloadCase(), sidesWith(ref, dis))
	if len(d) != 1 || d[0].Path != "preload:site.$.a" {
		t.Fatalf("%+v", d)
	}
}

// Regression (review round 1): the client reads only the script's text
// (frontend/discourse/app/lib/preload-store.js:61-66), so a script with the
// wrong type, a data-preloaded attribute and garbage text must not pass.
func TestPreloadModeComparesScriptElementAndTextOnly(t *testing.T) {
	ref := doc(`{"site":"{\"a\":1}"}`, `<p>x</p>`)
	dis := `<!DOCTYPE html><html><head></head><body><discourse-assets-json>` +
		`<script type="text/plain" id="data-preloaded" data-preloaded="{&quot;site&quot;:&quot;{\&quot;a\&quot;:1}&quot;}">garbage</script>` +
		`</discourse-assets-json><p>x</p></body></html>`
	d := responseDiffs(Config{}, preloadCase(), sidesWith(ref, dis))
	paths := map[string]bool{}
	for _, x := range d {
		paths[x.Path] = true
	}
	if !paths["preload"] || !paths["preload:attribute"] {
		t.Fatalf("want invalid-text and attribute differences: %+v", d)
	}
	attrDiff := false
	for p := range paths {
		if strings.HasPrefix(p, "body.") && strings.Contains(p, "script") {
			attrDiff = true
		}
	}
	if !attrDiff {
		t.Fatalf("script element attributes must be compared: %+v", d)
	}
}

func TestPreloadModeKeepsScriptElementInDocument(t *testing.T) {
	p := `{"site":"{\"a\":1}"}`
	ref := doc(p, ``)
	dis := strings.Replace(doc(p, ``), `type="application/json" `, ``, 1)
	d := responseDiffs(Config{}, preloadCase(), sidesWith(ref, dis))
	if len(d) != 1 || !strings.Contains(d[0].Path, "script") {
		t.Fatalf("missing type attribute must differ: %+v", d)
	}
}

func TestPreloadModeComparesRestOfDocument(t *testing.T) {
	p := `{"site":"{\"a\":1}"}`
	d := responseDiffs(Config{}, preloadCase(), sidesWith(doc(p, `<p>x</p>`), doc(p, `<p>y</p>`)))
	if len(d) != 1 || !strings.HasPrefix(d[0].Path, "body.") || strings.Contains(d[0].Path, "script") {
		t.Fatalf("%+v", d)
	}
}

func TestPreloadModeDecodesEscapes(t *testing.T) {
	ref := doc(`{"customHTML":"{\"top\":\"\\u003cb\\u003e<\\/b>\"}"}`, ``)
	dis := doc(`{"customHTML":"{\"top\":\"<b><\\/b>\"}"}`, ``)
	if d := responseDiffs(Config{}, preloadCase(), sidesWith(ref, dis)); len(d) != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestPreloadModeReportsMissingKeysOrderAndScript(t *testing.T) {
	ref := doc(`{"a":"1","b":"2"}`, ``)
	d := responseDiffs(Config{}, preloadCase(), sidesWith(ref, doc(`{"b":"2","a":"1"}`, ``)))
	if len(d) != 1 || d[0].Path != "preload:order" {
		t.Fatalf("order: %+v", d)
	}
	d = responseDiffs(Config{}, preloadCase(), sidesWith(ref, doc(`{"a":"1"}`, ``)))
	if len(d) != 2 || d[0].Path != "preload:order" || d[1].Path != "preload:b" || d[1].Disgo != absent {
		t.Fatalf("missing key: %+v", d)
	}
	d = responseDiffs(Config{}, preloadCase(), sidesWith(ref, `<!DOCTYPE html><html><head></head><body><discourse-assets-json></discourse-assets-json></body></html>`))
	if len(d) != 2 || d[0].Path != "preload" || !strings.HasSuffix(d[1].Path, "script[0]") {
		t.Fatalf("missing script: %+v", d)
	}
}

func TestVolatileNormalizersApplyToBothSides(t *testing.T) {
	ref := doc(`{}`, `<meta name="discourse-track-view-session-id" content="bXNJZjLXO1V8ldZLxuGShN78kqe1z6dj"><script nonce="k4NLyuNgfYtSWJ801JSyPtQlE">x</script>`)
	dis := doc(`{}`, `<meta name="discourse-track-view-session-id" content="Zq0aY2mUu5Hn9Lb1Kx7Rt3Wp8Ce4Df6G"><script nonce="OxMuCO4yFzhkdaBLZNYiD8S9j">x</script>`)
	s := sidesWith(ref, dis)
	s[0].resp.headers.Set("Content-Security-Policy", "script-src 'nonce-k4NLyuNgfYtSWJ801JSyPtQlE' 'strict-dynamic'")
	s[1].resp.headers.Set("Content-Security-Policy", "script-src 'nonce-OxMuCO4yFzhkdaBLZNYiD8S9j' 'strict-dynamic'")
	s[0].resp.headers.Set("X-Request-Id", "1")
	s[1].resp.headers.Set("X-Request-Id", "2")
	s[0].resp.headers.Set("X-Runtime", "0.1")
	s[1].resp.headers.Set("X-Runtime", "0.2")
	c := preloadCase()
	c.Compare.Headers = []string{"Content-Security-Policy", "X-Request-Id", "X-Runtime"}
	if d := responseDiffs(Config{}, c, s); len(d) != 0 {
		t.Fatalf("%+v", d)
	}
	s[1].resp.headers.Del("X-Runtime")
	if d := responseDiffs(Config{}, c, s); len(d) != 1 || d[0].Path != "header:X-Runtime" {
		t.Fatalf("absent header must still differ: %+v", d)
	}
}

// Only a session id of the reference's form (SecureRandom.alphanumeric(32))
// is masked; anything else, an empty one included, is compared.
func TestTrackViewSessionIDMaskedOnlyInItsFormat(t *testing.T) {
	for in, want := range map[string]string{
		`content="bXNJZjLXO1V8ldZLxuGShN78kqe1z6dj"`: `content="<session>"`,
		`content=""`:     `content=""`,
		`content="AAAA"`: `content="AAAA"`,
		`content="bXNJZjLXO1V8ldZLxuGShN78kqe1z6d!"`: `content="bXNJZjLXO1V8ldZLxuGShN78kqe1z6d!"`,
	} {
		got := string(normalizeVolatileBody([]byte(`<meta name="discourse-track-view-session-id" ` + in + `>`)))
		if got != `<meta name="discourse-track-view-session-id" `+want+`>` {
			t.Errorf("%s: got %s", in, got)
		}
	}
}

// The reference's routing-error page keeps the raw track-view placeholder;
// it compares as a session id, but only in its exact form.
func TestReferenceTrackViewPlaceholderIsASession(t *testing.T) {
	meta := `<meta name="discourse-track-view-session-id" content="`
	for in, want := range map[string]string{
		`[[track_view_session_id_placeholder_a3380e737c0b52502f4a90525d78fffb]]">`: `<session>">`,
		`[[track_view_session_id_placeholder_a338]]">`:                             `[[track_view_session_id_placeholder_a338]]">`,
	} {
		if got := string(normalizeVolatileBody([]byte(meta + in))); got != meta+want {
			t.Errorf("%s: got %s", in, got)
		}
	}
	// Disgo shipping one still fails.
	if d := placeholderLeaks([]byte(meta+`[[track_view_session_id_placeholder_a3380e737c0b52502f4a90525d78fffb]]">`), http.Header{}); len(d) != 1 {
		t.Fatalf("leak not reported: %v", d)
	}
}

// A volatile header compares only as an HTTP date; any other value, or an
// absent header, still differs.
func TestVolatileHeaderComparesItsFormat(t *testing.T) {
	c := Case{ID: "h", Compare: Compare{Status: true, Headers: []string{"Last-Modified"}, VolatileHeaders: []string{"last-modified"}, Body: "text"}}
	s := sidesWith("x", "x")
	s[0].resp.headers.Set("Last-Modified", "Tue, 08 Dec 2026 17:22:11 GMT")
	s[1].resp.headers.Set("Last-Modified", "Sat, 05 Dec 2026 17:30:27 GMT")
	if d := responseDiffs(Config{}, c, s); len(d) != 0 {
		t.Fatalf("two HTTP dates: %+v", d)
	}
	s[1].resp.headers.Set("Last-Modified", "2026-12-05")
	if d := responseDiffs(Config{}, c, s); len(d) != 1 {
		t.Fatalf("a malformed date must differ: %+v", d)
	}
	s[1].resp.headers.Del("Last-Modified")
	if d := responseDiffs(Config{}, c, s); len(d) != 1 {
		t.Fatalf("an absent header must differ: %+v", d)
	}
}

func TestNonceNormalizerIgnoresOtherAttributes(t *testing.T) {
	got := string(normalizeVolatileBody([]byte(`<script nonce="k4NLyuNgfYtSWJ801JSyPtQlE" data-nonce="OxMuCO4yFzhkdaBLZNYiD8S9j">`)))
	if got != `<script nonce="<nonce>" data-nonce="OxMuCO4yFzhkdaBLZNYiD8S9j">` {
		t.Fatalf("got %s", got)
	}
}

func TestCSRFAndSessionCookieAreNormalized(t *testing.T) {
	got := string(normalizeVolatileBody([]byte(`{"csrf":"abcd-_xyz"}`)))
	if got != `{"csrf":"<csrf 9>"}` {
		t.Fatalf("csrf body = %s", got)
	}
	for in, want := range map[string]string{
		"_forum_session=abc%2Fdef%3D%3D; path=/; HttpOnly": "_forum_session=<session>; path=/; HttpOnly",
		"a=1; path=/, _forum_session=zzz; path=/":          "a=1; path=/, _forum_session=<session>; path=/",
		"other_forum_session=keep; path=/":                 "other_forum_session=keep; path=/",
	} {
		if got := normalizeVolatileHeader("Set-Cookie", in); got != want {
			t.Errorf("Set-Cookie %q = %q, want %q", in, got, want)
		}
	}
}

func TestLocaleBundleDigestIsNormalized(t *testing.T) {
	got := string(normalizeVolatileBody([]byte(`<script src="/extra-locales/8d5fed3790c2c6bd1108614feccbd86cc47602b9/en/main.js">`)))
	if got != `<script src="/extra-locales/<digest>/en/main.js">` {
		t.Fatalf("got %s", got)
	}
	mf := `<script src="/extra-locales/0ffe7a21317d2af4f704e60d5a6802a6b9fa84f4/en/mf.js?__ws=localhost">`
	if got := string(normalizeVolatileBody([]byte(mf))); got != mf {
		t.Fatalf("mf digest normalized: %s", got)
	}
}

func TestJSONEscapedNonceNormalized(t *testing.T) {
	a := normalizeVolatileBody([]byte(`{"html":"<script src=\"x\" nonce=\"k4NLyuNgfYtSWJ801JSyPtQlE\"></script>"}`))
	b := normalizeVolatileBody([]byte(`{"html":"<script src=\"x\" nonce=\"OxMuCO4yFzhkdaBLZNYiD8S9j\"></script>"}`))
	if string(a) != string(b) {
		t.Fatalf("escaped nonces differ after normalization: %s vs %s", a, b)
	}
}

func TestPlaceholderNoncesAreNotNormalized(t *testing.T) {
	ph := "[[csp_nonce_placeholder_18c31c080824006b5719ea477af4b361]]"
	for _, body := range []string{
		`<script nonce="` + ph + `"></script>`,
		`{"html":"<script nonce=\"` + ph + `\"></script>"}`,
	} {
		if got := string(normalizeVolatileBody([]byte(body))); !strings.Contains(got, ph) {
			t.Errorf("a placeholder was normalized away: %s", got)
		}
	}
	if got := normalizeVolatileHeader("Content-Security-Policy", "script-src 'nonce-"+ph+"'"); !strings.Contains(got, ph) {
		t.Errorf("a placeholder nonce in the CSP was normalized away: %s", got)
	}
}

func TestPlaceholderLeaksFailTheComparison(t *testing.T) {
	h := http.Header{"Content-Security-Policy": {"script-src 'nonce-[[csp_nonce_placeholder_ab12]]'"}}
	d := placeholderLeaks([]byte(`<meta content="[[track_view_session_id_placeholder_ff00]]">`), h)
	if len(d) != 2 {
		t.Fatalf("leaks = %+v, want the body and the header", d)
	}
	if d := placeholderLeaks([]byte(`<script nonce="k4NLyuNgfYtSWJ801JSyPtQlE">`), http.Header{}); len(d) != 0 {
		t.Fatalf("no leak expected: %+v", d)
	}
}
