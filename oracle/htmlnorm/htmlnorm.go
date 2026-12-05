// Package htmlnorm normalizes and compares HTML fragments for the oracle
// harness. Test tooling only.
package htmlnorm

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Difference is one mismatch between two normalized fragments.
type Difference struct {
	Path, Ref, Disgo string
}

// blockTags is the single list of block-level elements; whitespace at their
// edges and between them does not render.
var blockTags = setOf("address", "article", "aside", "audio", "blockquote", "caption", "center",
	"col", "colgroup", "dd", "details", "dialog", "div", "dl", "dt", "fieldset", "figcaption",
	"figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hgroup", "hr",
	"iframe", "legend", "li", "main", "menu", "nav", "noscript", "ol", "p", "pre", "search",
	"section", "summary", "table", "tbody", "td", "template", "tfoot", "th", "thead", "tr",
	"ul", "video")

// preTags hold preformatted text, compared exactly.
var preTags = setOf("pre", "textarea", "listing", "plaintext", "script", "style")

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// Normalize parses r as a fragment in a <body> context and returns a
// document node whose children are the normalized fragment nodes.
func Normalize(r io.Reader) (*html.Node, error) {
	ctx := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(r, ctx)
	if err != nil {
		return nil, err
	}
	root := &html.Node{Type: html.DocumentNode}
	for _, n := range nodes {
		n.Parent, n.PrevSibling, n.NextSibling = nil, nil, nil
		root.AppendChild(n)
	}
	normalizeNode(root, false)
	return root, nil
}

func normalizeNode(n *html.Node, pre bool) {
	var kids []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		kids = append(kids, c)
	}
	for _, c := range kids {
		n.RemoveChild(c)
	}
	merged := mergeText(kids)
	if n.Type == html.ElementNode && preTags[n.Data] {
		pre = true
	}
	edge := n.Type == html.DocumentNode || isBlock(n)
	for i, c := range merged {
		switch c.Type {
		case html.TextNode:
			if !pre {
				c.Data = normalizeText(c.Data, merged, i, edge)
				if c.Data == "" {
					continue
				}
			}
		case html.ElementNode:
			normalizeAttrs(c)
			normalizeNode(c, pre)
		}
		n.AppendChild(c)
	}
}

// normalizeText collapses whitespace runs and trims the sides that do not
// render: block parent edges, and sides next to a block element or <br>.
func normalizeText(s string, sibs []*html.Node, i int, edge bool) string {
	s = collapse(s)
	if (i == 0 && edge) || (i > 0 && breaks(sibs[i-1])) {
		s = strings.TrimLeftFunc(s, isSpace)
	}
	if (i == len(sibs)-1 && edge) || (i < len(sibs)-1 && breaks(sibs[i+1])) {
		s = strings.TrimRightFunc(s, isSpace)
	}
	return s
}

func breaks(n *html.Node) bool {
	return n.Type == html.ElementNode && (n.Data == "br" || blockTags[n.Data])
}

// mergeText drops comments and merges adjacent text nodes.
func mergeText(kids []*html.Node) []*html.Node {
	var merged []*html.Node
	for _, c := range kids {
		if c.Type == html.CommentNode {
			continue
		}
		if c.Type == html.TextNode && len(merged) > 0 && merged[len(merged)-1].Type == html.TextNode {
			merged[len(merged)-1].Data += c.Data
			continue
		}
		merged = append(merged, c)
	}
	return merged
}

func isBlock(n *html.Node) bool { return n.Type == html.ElementNode && blockTags[n.Data] }

func collapse(s string) string {
	f := strings.Join(strings.FieldsFunc(s, isSpace), " ")
	if f == "" {
		if s == "" {
			return ""
		}
		return " "
	}
	if isSpace(rune(s[0])) {
		f = " " + f
	}
	if isSpace(rune(s[len(s)-1])) {
		f += " "
	}
	return f
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' }

func normalizeAttrs(n *html.Node) {
	for i := range n.Attr {
		if n.Attr[i].Namespace == "" && n.Attr[i].Key == "class" {
			toks := strings.FieldsFunc(n.Attr[i].Val, isSpace)
			sort.Strings(toks)
			out := toks[:0]
			for j, t := range toks {
				if j == 0 || t != toks[j-1] {
					out = append(out, t)
				}
			}
			n.Attr[i].Val = strings.Join(out, " ")
		}
	}
	sort.SliceStable(n.Attr, func(i, j int) bool { return attrKey(n.Attr[i]) < attrKey(n.Attr[j]) })
}

// Diff normalizes both fragments and reports their differences.
func Diff(ref, disgo string) ([]Difference, error) {
	a, err := Normalize(strings.NewReader(ref))
	if err != nil {
		return nil, fmt.Errorf("reference html: %w", err)
	}
	b, err := Normalize(strings.NewReader(disgo))
	if err != nil {
		return nil, fmt.Errorf("disgo html: %w", err)
	}
	var out []Difference
	diffChildren("$", a, b, &out)
	return out, nil
}

// labels gives the path segment of each child: tag[n] for
// elements (n counts same-tag siblings) and #text[k] for text nodes.
func labels(kids []*html.Node) []string {
	tags := map[string]int{}
	texts := 0
	out := make([]string, len(kids))
	for i, k := range kids {
		if k.Type == html.TextNode {
			out[i] = "#text"
			if texts > 0 {
				out[i] = fmt.Sprintf("#text[%d]", texts)
			}
			texts++
			continue
		}
		out[i] = fmt.Sprintf("%s[%d]", k.Data, tags[k.Data])
		tags[k.Data]++
	}
	return out
}

func children(n *html.Node) []*html.Node {
	var kids []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		kids = append(kids, c)
	}
	return kids
}

func join(path, label string) string {
	if strings.HasPrefix(label, "#") {
		return path + label
	}
	return path + "." + label
}

func describe(n *html.Node) string {
	if n == nil {
		return "<absent>"
	}
	if n.Type == html.TextNode {
		return n.Data
	}
	return "<" + n.Data + ">"
}

func diffChildren(path string, a, b *html.Node, out *[]Difference) {
	ka, kb := children(a), children(b)
	la, lb := labels(ka), labels(kb)
	for i := 0; i < len(ka) || i < len(kb); i++ {
		var x, y *html.Node
		var p string
		if i < len(ka) {
			x, p = ka[i], join(path, la[i])
		}
		if i < len(kb) {
			y = kb[i]
			if x == nil {
				p = join(path, lb[i])
			}
		}
		diffPair(p, x, y, out)
	}
}

func diffPair(p string, x, y *html.Node, out *[]Difference) {
	switch {
	case x != nil && y != nil && x.Type == html.TextNode && y.Type == html.TextNode:
		if x.Data != y.Data {
			*out = append(*out, Difference{p, x.Data, y.Data})
		}
	case x != nil && y != nil && x.Type == html.ElementNode && y.Type == html.ElementNode && x.Data == y.Data:
		diffAttrs(p, x, y, out)
		diffChildren(p, x, y, out)
	default:
		*out = append(*out, Difference{p, describe(x), describe(y)})
	}
}

func diffAttrs(path string, x, y *html.Node, out *[]Difference) {
	ma, mb := attrMap(x), attrMap(y)
	keys := map[string]bool{}
	for k := range ma {
		keys[k] = true
	}
	for k := range mb {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		va, oka := ma[k]
		vb, okb := mb[k]
		if oka && okb && va == vb {
			continue
		}
		if !oka {
			va = "<absent>"
		}
		if !okb {
			vb = "<absent>"
		}
		*out = append(*out, Difference{path + "@" + k, va, vb})
	}
}

func attrMap(n *html.Node) map[string]string {
	m := map[string]string{}
	for _, a := range n.Attr {
		m[attrKey(a)] = a.Val
	}
	return m
}

func attrKey(a html.Attribute) string {
	if a.Namespace != "" {
		return a.Namespace + ":" + a.Key
	}
	return a.Key
}
