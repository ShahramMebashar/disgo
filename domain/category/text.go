package category

import (
	"html"
	"strconv"
	"strings"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// TopicURL is Category#topic_url via Topic.relative_url(topic_id, topic_slug).
func (c Category) TopicURL() string {
	url := "/t/"
	if c.TopicSlug != nil && strings.TrimSpace(*c.TopicSlug) != "" {
		url += *c.TopicSlug + "/"
	}
	if c.TopicID != nil {
		url += strconv.FormatInt(*c.TopicID, 10)
	}
	return url
}

// DescriptionText is Category#description_text: the description's text,
// HTML-escaped (ERB::Util.html_escape of Nokogiri's fragment text, stripped).
func (c Category) DescriptionText() *string {
	if c.Description == nil {
		return nil
	}
	s := escape(plainText(*c.Description))
	return &s
}

// PlainTextDescription is Category#plain_text_description: the
// description's text, stripped; "" without one.
func (c Category) PlainTextDescription() string {
	if c.Description == nil {
		return ""
	}
	return plainText(*c.Description)
}

// excerptLength is the max_length Category#description_excerpt passes to PrettyText.excerpt.
const excerptLength = 300

// DescriptionExcerpt is Category#description_excerpt (PrettyText.excerpt of
// the description, 300 characters). Known gap: ExcerptParser keeps links,
// emoji images and code spans; Disgo keeps the text only.
func (c Category) DescriptionExcerpt() *string {
	if c.Description == nil {
		return nil
	}
	if strings.TrimSpace(*c.Description) == "" {
		empty := ""
		return &empty
	}
	text := strings.Join(strings.Fields(strings.ReplaceAll(plainText(*c.Description), "\n", " ")), " ")
	s := escape(text)
	if utf8.RuneCountInString(text) > excerptLength {
		s = escape(strings.TrimSpace(string([]rune(text)[:excerptLength]))) + "&hellip;"
	}
	return &s
}

// escape is CGI.escapeHTML / ERB::Util.html_escape.
func escape(s string) string { return htmlEscaper.Replace(s) }

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// plainText is Nokogiri::HTML5.fragment(s).text.strip.
func plainText(s string) string {
	nodes, err := xhtml.ParseFragment(strings.NewReader(s), &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return strings.TrimSpace(html.UnescapeString(s))
	}
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			b.WriteString(n.Data)
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			walk(ch)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return strings.TrimSpace(b.String())
}
