package htmlnorm

import "testing"

func mustDiff(t *testing.T, a, b string) []Difference {
	t.Helper()
	d, err := Diff(a, b)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func requireEqual(t *testing.T, a, b string) {
	t.Helper()
	if d := mustDiff(t, a, b); len(d) != 0 {
		t.Fatalf("unexpected differences: %+v", d)
	}
}

func want1(t *testing.T, d []Difference, path string) {
	t.Helper()
	if len(d) != 1 || d[0].Path != path {
		t.Fatalf("want one difference at %s, got %+v", path, d)
	}
}

func TestAttributeOrderIgnored(t *testing.T) {
	requireEqual(t, `<a href="x" class="b a">t</a>`, `<a class="a b" href="x">t</a>`)
}
func TestEntitiesCanonical(t *testing.T) { requireEqual(t, `<p>a &amp; b</p>`, `<p>a &#38; b</p>`) }
func TestVoidElementsUnified(t *testing.T) {
	requireEqual(t, `<p>a<br>b</p>`, `<p>a<br/>b</p>`)
}
func TestInterBlockWhitespaceIgnored(t *testing.T) {
	requireEqual(t, "<p>a</p>\n\n<p>b</p>", "<p>a</p><p>b</p>")
}
func TestTextDifferenceReported(t *testing.T) {
	d := mustDiff(t, `<p>hello</p>`, `<p>hullo</p>`)
	want1(t, d, "$.p[0]#text")
}
func TestStructureDifferenceReported(t *testing.T) {
	d := mustDiff(t, `<p><em>x</em></p>`, `<p><strong>x</strong></p>`)
	if len(d) == 0 {
		t.Fatal("missed tag change")
	}
}
func TestAttributeValueDifferenceReported(t *testing.T) {
	d := mustDiff(t, `<a href="/a">x</a>`, `<a href="/b">x</a>`)
	want1(t, d, "$.a[0]@href")
}
func TestCommentsAndTextCollapse(t *testing.T) {
	requireEqual(t, "<p>a  \n b<!-- c --></p>", "<p>a b</p>")
}
func TestPathFormats(t *testing.T) {
	d := mustDiff(t, `<p>x</p><p><b>a</b><a href="1">l</a><a href="1">l</a></p>`, `<p>x</p><p><b>a</b><a href="1">l</a><a href="2">l</a></p>`)
	want1(t, d, "$.p[1].a[1]@href")
	d = mustDiff(t, `<p><em>a</em></p>`, `<p><em>b</em></p>`)
	want1(t, d, "$.p[0].em[0]#text")
}

func requireDiff(t *testing.T, a, b string) {
	t.Helper()
	if len(mustDiff(t, a, b)) == 0 {
		t.Fatalf("expected a difference between %q and %q", a, b)
	}
}

func TestPreCodeExact(t *testing.T) {
	requireDiff(t, "<pre><code>a\n    b</code></pre>", "<pre><code>a b</code></pre>")
	requireDiff(t, "<pre><code> a</code></pre>", "<pre><code>a</code></pre>")
	requireEqual(t, "<pre><code>a\n  b</code></pre>", "<pre><code>a\n  b</code></pre>")
}
func TestNBSPIsNotWhitespace(t *testing.T) {
	requireDiff(t, "<p>a&nbsp;b</p>", "<p>a b</p>")
	requireDiff(t, "<p><em>&nbsp;</em></p>", "<p><em></em></p>")
}
func TestInlineEdgeWhitespaceKept(t *testing.T) {
	requireDiff(t, "<p>a<span> </span>b</p>", "<p>a<span></span>b</p>")
}
func TestNonRenderingWhitespaceIgnored(t *testing.T) {
	requireEqual(t, "<p>a<br>\nb</p>", "<p>a<br>b</p>")
	requireEqual(t, "<p> a </p>", "<p>a</p>")
}
func TestAttributeNamespaceAndMissingVsEmpty(t *testing.T) {
	requireDiff(t, `<svg><use xlink:href="#a"></use></svg>`, `<svg><use href="#a"></use></svg>`)
	d := mustDiff(t, `<input disabled="">`, `<input>`)
	want1(t, d, "$.input[0]@disabled")
}
func TestBlockListCovers(t *testing.T) {
	requireEqual(t, "<table><caption>c</caption> <tr><td>x</td></tr></table>", "<table><caption>c</caption><tr><td>x</td></tr></table>")
	requireEqual(t, "<details>a</details> <hgroup>b</hgroup>", "<details>a</details><hgroup>b</hgroup>")
}

func TestInlineMediaWhitespaceKept(t *testing.T) {
	requireDiff(t, "<p>a <video></video>b</p>", "<p>a<video></video>b</p>")
	requireDiff(t, "<p>a <iframe></iframe>b</p>", "<p>a<iframe></iframe>b</p>")
	requireDiff(t, "<p>a <audio controls></audio>b</p>", "<p>a<audio controls></audio>b</p>")
}

func TestDocumentHTMLAttributesCompared(t *testing.T) {
	d := mustDiff(t, `<!DOCTYPE html><html lang="en"><head></head><body>x</body></html>`,
		`<!DOCTYPE html><html lang="fr"><head></head><body>x</body></html>`)
	want1(t, d, "$.html[0]@lang")
}

func TestDocumentBodyAttributesCompared(t *testing.T) {
	d := mustDiff(t, `<!doctype html><html><body class="a">x</body></html>`, `<!doctype html><html><body class="b">x</body></html>`)
	want1(t, d, "$.html[0].body[0]@class")
}

func TestDocumentDoctypeCompared(t *testing.T) {
	requireDiff(t, `<!DOCTYPE html><html><body>x</body></html>`, `<html><body>x</body></html>`)
	requireEqual(t, "  \n<!DOCTYPE html>\n<html>\n<head><title>t</title></head>\n<body>\n<p>x</p>\n</body>\n</html>\n",
		`<!doctype html><html><head><title>t</title></head><body><p>x</p></body></html>`)
}

func TestDocumentHeadCompared(t *testing.T) {
	d := mustDiff(t, `<html><head><title>a</title></head><body></body></html>`, `<html><head><title>b</title></head><body></body></html>`)
	want1(t, d, "$.html[0].head[0].title[0]#text")
}

func TestFragmentStillParsedAsFragment(t *testing.T) {
	requireEqual(t, `<p>x</p>`, ` <p>x</p> `)
	d := mustDiff(t, `<body class="a"><p>x</p></body>`, `<body class="b"><p>x</p></body>`)
	if len(d) != 0 {
		t.Fatalf("fragment body tag is ignored by the body-context parse: %+v", d)
	}
}

func TestDocumentDetectionStrict(t *testing.T) { // N4
	for in, want := range map[string]bool{
		"<html-foo>x</html-foo>":                   false,
		"<htmlx>":                                  false,
		"<!doctypefoo>":                            false,
		"<!-- c --><!doctype html><p>x</p>":        true,
		"  <!-- c -->\n<html><body></body></html>": true,
		"<html>":                   true,
		"<html lang=en>":           true,
		"<!DOCTYPE html>":          true,
		"<p>x</p>":                 false,
		"<!-- c --><p>x</p>":       false,
		"<!-- unterminated <html>": false,
	} {
		if got := isDocument(in); got != want {
			t.Errorf("isDocument(%q) = %v, want %v", in, got, want)
		}
	}
}
