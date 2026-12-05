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
