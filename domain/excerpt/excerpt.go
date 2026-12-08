// Package excerpt is Discourse's ExcerptParser for plain excerpts: the
// text of cooked HTML up to a length, quotes and oneboxes left out.
//
// Derived from Discourse (GPLv2): lib/excerpt_parser.rb and
// lib/pretty_text.rb (excerpt, strip_image_wrapping, strip_oneboxed_media).
package excerpt

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Options are the ExcerptParser options Disgo passes.
type Options struct {
	StripLinks   bool
	TextEntities bool
	StripImages  bool
	// KeepNewlines writes a paragraph or line break as <br>.
	KeepNewlines bool
	// KeepEmojiImages keeps an emoji's img tag instead of its alt text.
	KeepEmojiImages bool
}

var (
	customExcerptRe = regexp.MustCompile(`<\s*(span|div)[^>]*class\s*=\s*['"]excerpt['"][^>]*>`)
	emojiRe         = regexp.MustCompile(`\A:\w+:\z`)
)

// Of is PrettyText.excerpt(html, length, options).
func Of(cooked string, length int, o Options) string {
	if strings.TrimSpace(cooked) == "" {
		return ""
	}
	doc := clean(cooked)
	if strings.Contains(doc, "excerpt") && customExcerptRe.MatchString(doc) {
		length = len(doc)
	}
	p := &parser{length: length, o: o}
	p.parse(doc)
	p.closeLink()
	out := strings.TrimSpace(p.out.String())
	if o.TextEntities {
		out = html.UnescapeString(out)
	}
	return out
}

// PlainText is ExcerptParser.to_plain_text: tags removed, entities
// decoded; "" for nothing.
func PlainText(s string) string {
	return html.UnescapeString(tagRe.ReplaceAllString(s, ""))
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// The escapers are built once: a Replacer compiles its table on first use.
var (
	attrEscaper = strings.NewReplacer("&", "&amp;", `"`, "&#34;", "<", "&lt;", ">", "&gt;")
	textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
)

// clean is PrettyText.excerpt's fragment pass: the fragment parsed as
// HTML5 (Nokogiri::HTML5.fragment, so implied tags are as the reference's),
// lightbox metadata (strip_image_wrapping), audio, video and video
// oneboxes (strip_oneboxed_media) removed, serialized back. x/net/html
// sorts a formatting element's attributes while building the tree (its
// Noah's Ark search); Nokogiri keeps them as written, so the written order
// is put back before serializing.
func clean(s string) string {
	body := &xhtml.Node{Type: xhtml.ElementNode, Data: "body", DataAtom: atom.Body}
	written := writtenAttrOrder(s)
	nodes, err := xhtml.ParseFragment(strings.NewReader(s), body)
	if err != nil {
		return s
	}
	var b strings.Builder
	for _, n := range nodes {
		strip(n)
		if drop(n) {
			continue
		}
		restoreAttrOrder(n, written)
		_ = xhtml.Render(&b, n)
	}
	return b.String()
}

// writtenAttrOrder maps each start tag's attributes, keyed by the tag and
// its sorted attributes, to the order they were written in.
func writtenAttrOrder(s string) map[string][]xhtml.Attribute {
	out := map[string][]xhtml.Attribute{}
	z := xhtml.NewTokenizer(strings.NewReader(s))
	for {
		switch z.Next() {
		case xhtml.ErrorToken:
			return out
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			t := z.Token()
			if len(t.Attr) > 1 {
				if k := attrKey(t.Data, t.Attr); out[k] == nil {
					out[k] = t.Attr
				}
			}
		}
	}
}

func attrKey(tag string, attrs []xhtml.Attribute) string {
	sorted := slices.Clone(attrs)
	slices.SortFunc(sorted, func(a, b xhtml.Attribute) int {
		return strings.Compare(a.Namespace+":"+a.Key+"="+a.Val, b.Namespace+":"+b.Key+"="+b.Val)
	})
	var k strings.Builder
	k.WriteString(tag)
	for _, a := range sorted {
		k.WriteString("\x00" + a.Namespace + ":" + a.Key + "=" + a.Val)
	}
	return k.String()
}

func restoreAttrOrder(n *xhtml.Node, written map[string][]xhtml.Attribute) {
	if n.Type == xhtml.ElementNode && len(n.Attr) > 1 {
		if attrs, ok := written[attrKey(n.Data, n.Attr)]; ok {
			n.Attr = slices.Clone(attrs)
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		restoreAttrOrder(c, written)
	}
}

func hasClass(n *xhtml.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" && slices.Contains(strings.Fields(a.Val), class) {
			return true
		}
	}
	return false
}

func drop(n *xhtml.Node) bool {
	return n.Type == xhtml.ElementNode && (n.Data == "audio" || n.Data == "video" || hasClass(n, "video-onebox"))
}

func strip(n *xhtml.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if drop(c) || (hasClass(c, "meta") && insideLightbox(c)) {
			n.RemoveChild(c)
		} else {
			strip(c)
		}
		c = next
	}
}

func insideLightbox(n *xhtml.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if hasClass(p, "lightbox-wrapper") {
			return true
		}
	}
	return false
}

type parser struct {
	length, current       int
	o                     Options
	out                   strings.Builder
	inA, inQuote, inSumm  bool
	startExcerpt, hashtag bool
	detailsDepth          int
	done                  bool
}

func (p *parser) parse(doc string) {
	z := xhtml.NewTokenizer(strings.NewReader(doc))
	for !p.done {
		switch z.Next() {
		case xhtml.ErrorToken:
			return
		case xhtml.TextToken:
			p.characters(html.UnescapeString(string(z.Text())), true, true, true)
		case xhtml.StartTagToken:
			t := z.Token()
			p.start(t)
			if voidElement(t.Data) {
				p.end(t.Data)
			}
		case xhtml.SelfClosingTagToken:
			t := z.Token()
			p.start(t)
			p.end(t.Data)
		case xhtml.EndTagToken:
			t := z.Token()
			p.end(t.Data)
		}
	}
}

func voidElement(name string) bool {
	switch name {
	case "br", "img", "hr", "input", "meta", "link", "area", "base", "col", "embed", "param", "source", "track", "wbr":
		return true
	}
	return false
}

func attr(t xhtml.Token, key string) (string, bool) {
	for _, a := range t.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func (p *parser) suppressed() bool {
	return p.inQuote || p.detailsDepth > 1 || (p.detailsDepth == 1 && !p.inSumm)
}

func (p *parser) start(t xhtml.Token) {
	class, _ := attr(t, "class")
	switch t.Data {
	case "img":
		p.image(t, class)
	case "a":
		if !p.o.StripLinks {
			p.includeTag(t)
			p.inA = !p.suppressed()
		}
	case "aside": // quotes and oneboxes; no keep options are ported
		p.inQuote = true
	case "article":
		if class == "onebox-body" {
			p.inQuote = true
		}
	case "header":
		for _, c := range strings.Fields(class) {
			if c == "source" {
				p.inQuote = true
			}
		}
	case "div", "span":
		p.block(t, class)
	case "details":
		p.detailsDepth++
	case "summary":
		if p.detailsDepth == 1 && !p.inSumm {
			p.inSumm = true
			p.characters("▶ ", false, false, false)
		}
	}
}

// block is start_element's div and span: an excerpt span restarts the
// excerpt, a hashtag icon is kept.
func (p *parser) block(t xhtml.Token, class string) {
	switch {
	case strings.Contains(class, "excerpt") && !strings.Contains(class, "excerpt hidden"):
		p.out.Reset()
		p.current, p.inA, p.startExcerpt = 0, false, true
	case strings.Contains(class, "hashtag-icon-placeholder"):
		p.hashtag = true
		p.includeTag(t)
	}
}

// image is start_element's img: an emoji's alt, else the image's alt or
// title in brackets unless images are stripped.
func (p *parser) image(t xhtml.Token, class string) {
	alt, _ := attr(t, "alt")
	if strings.Contains(class, "emoji") {
		if p.o.KeepEmojiImages {
			p.includeTag(t)
			return
		}
		p.characters(alt, true, true, true)
		return
	}
	if p.o.StripImages {
		return
	}
	title, _ := attr(t, "title")
	switch {
	case strings.TrimSpace(alt) != "":
		p.characters("["+alt+"]", true, true, true)
	case strings.TrimSpace(title) != "":
		p.characters("["+title+"]", true, true, true)
	default:
		p.characters("[image]", true, true, true)
	}
}

func (p *parser) end(name string) {
	switch name {
	case "a":
		p.closeLink()
	case "p", "br":
		if p.o.KeepNewlines {
			p.characters("<br>", false, false, false)
			return
		}
		p.characters(" ", true, true, true)
	case "aside":
		p.inQuote = false
	case "details":
		p.detailsDepth--
	case "summary":
		if p.detailsDepth == 1 {
			p.inSumm = false
		}
	case "div", "span":
		if p.startExcerpt {
			p.done = true
			return
		}
		if p.hashtag {
			p.characters("</span>", false, false, false)
		}
	}
}

func (p *parser) includeTag(t xhtml.Token) {
	var b strings.Builder
	b.WriteString("<" + t.Data + " ")
	for i, a := range t.Attr {
		if i > 0 {
			b.WriteString(" ")
		}
		v := attrEscaper.Replace(a.Val)
		b.WriteString(a.Key + `="` + v + `"`)
	}
	b.WriteString(">")
	p.characters(b.String(), false, false, false)
}

// characters is ExcerptParser#characters: text counted against the
// length, truncated with an ellipsis once it runs over.
func (p *parser) characters(s string, truncate, count, encode bool) {
	if p.suppressed() || p.done {
		return
	}
	n := utf8.RuneCountInString(s)
	if count && p.current+n > p.length {
		keep := max(0, p.length-p.current-1)
		if truncate && !emojiRe.MatchString(s) {
			r := []rune(s)
			slice := string(r[:min(keep+1, len(r))])
			if encode {
				slice = escape(slice)
			}
			p.out.WriteString(slice)
		}
		if p.o.TextEntities {
			p.out.WriteString("...")
		} else {
			p.out.WriteString("&hellip;")
		}
		p.closeLink()
		p.done = true
		return
	}
	if encode {
		s = escape(s)
	}
	p.out.WriteString(s)
	if count {
		p.current += n
	}
}

func (p *parser) closeLink() {
	if !p.inA {
		return
	}
	p.out.WriteString("</a>")
	p.inA = false
}

// escape is ERB::Util.html_escape.
func escape(s string) string {
	return textEscaper.Replace(s)
}

// StripLinks is PrettyText.strip_links: every anchor replaced by its
// content. The rest of the HTML is kept as written (Nokogiri's fragment
// round trip leaves well-formed cooked HTML as it is).
func StripLinks(s string) string {
	if strings.TrimSpace(s) == "" {
		return s
	}
	var b strings.Builder
	z := xhtml.NewTokenizer(strings.NewReader(s))
	for {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			return b.String()
		}
		if tt == xhtml.StartTagToken || tt == xhtml.EndTagToken || tt == xhtml.SelfClosingTagToken {
			if name, _ := z.TagName(); string(name) == "a" {
				continue
			}
		}
		b.Write(z.Raw())
	}
}
