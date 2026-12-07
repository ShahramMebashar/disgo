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

// UserProfile#bio_excerpt's options: links kept, paragraphs as <br> and
// emoji images kept (keep_newlines, keep_emoji_images).
func TestExcerptKeepNewlinesAndEmojiImages(t *testing.T) {
	o := excerpt.Options{KeepNewlines: true, KeepEmojiImages: true}
	in := `<p><strong>Hi</strong> &amp; <a href="https://example.com" rel="nofollow">site</a></p><p>two <img src="/e.png" class="emoji" alt=":wave:"></p>`
	want := `Hi &amp; <a href="https://example.com" rel="nofollow">site</a><br>two <img src="/e.png" class="emoji" alt=":wave:"><br>`
	if got := excerpt.Of(in, 350, o); got != want {
		t.Errorf("Of = %q\nwant %q", got, want)
	}
}

// A kept tag's attributes stay in their written order (x/net/html sorts a
// formatting element's attributes when it builds a tree).
func TestExcerptKeepsAttributeOrder(t *testing.T) {
	in := `<h3><a name="x-1" class="anchor" href="#x-1" aria-label="Heading link"></a>Title</h3>`
	want := `<a name="x-1" class="anchor" href="#x-1" aria-label="Heading link"></a>Title`
	if got := excerpt.Of(in, 300, excerpt.Options{KeepEmojiImages: true}); got != want {
		t.Errorf("Of = %q\nwant %q", got, want)
	}
}

// PrettyText.strip_links: anchors replaced by their content.
func TestStripLinks(t *testing.T) {
	if got := excerpt.StripLinks(`<p>see <a href="/x">the <b>site</b></a> &amp; more</p>`); got != `<p>see the <b>site</b> &amp; more</p>` {
		t.Errorf("StripLinks = %q", got)
	}
}
