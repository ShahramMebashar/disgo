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

var blockTags = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true, "details": true,
	"div": true, "dl": true, "dd": true, "dt": true, "fieldset": true, "figure": true,
	"figcaption": true, "footer": true, "form": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "header": true, "hr": true, "li": true, "main": true,
	"nav": true, "ol": true, "p": true, "pre": true, "section": true, "summary": true,
	"table": true, "tbody": true, "thead": true, "tfoot": true, "tr": true, "td": true,
	"th": true, "ul": true,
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
	normalizeNode(root)
	return root, nil
}

func normalizeNode(n *html.Node) {
	var kids []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		kids = append(kids, c)
	}
	for _, c := range kids {
		n.RemoveChild(c)
	}
	merged := mergeText(kids)
	pre := n.Type == html.ElementNode && (n.Data == "pre" || n.Data == "textarea")
	for i, c := range merged {
		switch {
		case c.Type == html.TextNode && !pre:
			if droppable(merged, i) {
				continue
			}
			c.Data = collapse(c.Data)
		case c.Type == html.ElementNode:
			normalizeAttrs(c)
			normalizeNode(c)
		}
		n.AppendChild(c)
	}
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

// droppable reports whether merged[i] is whitespace-only text next to a
// block element or at the edge of its parent.
func droppable(merged []*html.Node, i int) bool {
	if strings.TrimSpace(merged[i].Data) != "" {
		return false
	}
	return i == 0 || i == len(merged)-1 || isBlock(merged[i-1]) || isBlock(merged[i+1])
}

func isBlock(n *html.Node) bool { return n.Type == html.ElementNode && blockTags[n.Data] }

func collapse(s string) string {
	f := strings.Join(strings.Fields(s), " ")
	if f == "" {
		return " "
	}
	if strings.IndexFunc(s[:1], isSpace) == 0 {
		f = " " + f
	}
	if strings.IndexFunc(s[len(s)-1:], isSpace) == 0 {
		f += " "
	}
	return f
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' }

func normalizeAttrs(n *html.Node) {
	for i := range n.Attr {
		if n.Attr[i].Key == "class" {
			toks := strings.Fields(n.Attr[i].Val)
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
	sort.SliceStable(n.Attr, func(i, j int) bool { return n.Attr[i].Key < n.Attr[j].Key })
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
		m[a.Key] = a.Val
	}
	return m
}
