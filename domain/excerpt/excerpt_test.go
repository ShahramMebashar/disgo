package excerpt_test

import (
	"testing"

	"app/domain/excerpt"
)

func TestExcerptText(t *testing.T) {
	o := excerpt.Options{StripLinks: true, TextEntities: true, StripImages: true}
	cases := []struct{ in, want string }{
		{"<p>The first post of the edge case topic, with <strong>markdown</strong>.</p>", "The first post of the edge case topic, with markdown."},
		{`<p>a <a href="/x">link</a> &amp; <img src="/i.png" alt="pic"> <img class="emoji" alt=":smile:"></p>`, "a link &  :smile:"}, // the stripped image leaves both spaces
		{`<aside class="quote"><blockquote><p>quoted</p></blockquote></aside><p>own</p>`, "own"},
		{"<p>abcdefghij</p>", "abcde..."},
	}
	for _, c := range cases {
		length := 500
		if c.want == "abcde..." {
			length = 5
		}
		if got := excerpt.Of(c.in, length, o); got != c.want {
			t.Errorf("Of(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := excerpt.Of(`<p>x <img src="/i.png" alt="pic"></p>`, 100, excerpt.Options{}); got != "x [pic]" {
		t.Errorf("default images = %q", got)
	}
	if got := excerpt.PlainText("a &lt;b&gt; <i>c</i>"); got != "a <b> c" {
		t.Errorf("PlainText = %q", got)
	}
}
