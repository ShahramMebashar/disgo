package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

var (
	words     = strings.Fields("lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et dolore magna aliqua forum topic reply post thread")
	langs     = []string{"go", "ruby", "js", "python", "sql", "bash", "json", "html", "", "text", "c", "rust"}
	users     = []string{"admin1", "alice", "nobody", "Alice"}
	cats      = []string{"general", "uncategorized", "missing", "general-2"}
	emojis    = []string{"smile", "heart", "+1", "tada", "thinking", "wave", "not_an_emoji", "rocket"}
	htmlBits  = []string{"<b>bold</b>", "<div class=\"x\">div</div>", "<script>alert(1)</script>", "<img src=\"x\" onerror=\"y\">", "<span style=\"color:red\">s</span>", "<!-- c -->", "<details><summary>s</summary>body</details>", "<a href=\"javascript:x\">j</a>"}
	urls      = []string{"https://example.com", "https://example.com/a/b?c=d&e=f", "http://example.org/path#frag", "www.example.net", "https://example.com/a_b_c", "ftp://files.example.com/x"}
	tableAlns = []string{"---", ":---", "---:", ":---:"}
	// ZWJ emoji sequences, CJK, and right-to-left scripts.
	nonASCII = []string{"👩\u200d👩\u200d👧\u200d👦", "🏳\ufe0f\u200d🌈", "👨🏽\u200d💻", "論壇討論", "日本語のテキスト", "한국어 문장", "مرحبا بالعالم", "שלום עולם", "café naïve Ünïcödé"}
)

type gen struct{ r *rand.Rand }

func (g gen) pick(s []string) string { return s[g.r.IntN(len(s))] }

func (g gen) sentence(n int) string {
	ws := make([]string, 1+g.r.IntN(n))
	for i := range ws {
		ws[i] = g.pick(words)
	}
	return strings.Join(ws, " ")
}

func (g gen) inline() string {
	switch g.r.IntN(15) {
	case 0:
		return "**" + g.sentence(3) + "**"
	case 1:
		return "*" + g.sentence(3) + "*"
	case 2:
		return "~~" + g.sentence(3) + "~~"
	case 3:
		return "`" + g.pick(words) + "()`"
	case 4:
		return "[" + g.sentence(2) + "](" + g.pick(urls) + ")"
	case 5:
		return g.pick(urls)
	case 6:
		return "@" + g.pick(users)
	case 7:
		return "#" + g.pick(cats)
	case 8:
		return ":" + g.pick(emojis) + ":"
	case 9:
		return g.pick(htmlBits)
	case 10:
		return "![" + g.pick(words) + "](" + g.pick(urls) + "/img.png)"
	case 11:
		return "<" + g.pick(urls) + ">"
	case 12:
		return "_" + g.pick(words) + "_ and __" + g.pick(words) + "__"
	case 13:
		return g.pick(nonASCII) + " " + g.pick(words)
	default:
		return g.sentence(6)
	}
}

func (g gen) para() string {
	n := 1 + g.r.IntN(4)
	parts := make([]string, n)
	for i := range parts {
		parts[i] = g.inline()
	}
	return strings.Join(parts, " ")
}

func (g gen) list() string {
	var b strings.Builder
	ordered := g.r.IntN(2) == 0
	for i := 0; i < 2+g.r.IntN(4); i++ {
		indent := strings.Repeat("  ", g.r.IntN(3))
		mark := "-"
		if ordered {
			mark = fmt.Sprintf("%d.", i+1)
		} else if g.r.IntN(3) == 0 {
			mark = "*"
		}
		fmt.Fprintf(&b, "%s%s %s\n", indent, mark, g.para())
	}
	return strings.TrimRight(b.String(), "\n")
}

func (g gen) quote(depth int) string {
	inner := g.para()
	if depth > 0 {
		inner += "\n\n" + g.quote(depth-1)
	}
	if g.r.IntN(2) == 0 {
		return fmt.Sprintf("[quote=\"%s, post:1, topic:1\"]\n%s\n[/quote]", g.pick(users), inner)
	}
	lines := strings.Split(inner, "\n")
	for i, l := range lines {
		lines[i] = "> " + l
	}
	return strings.Join(lines, "\n")
}

func (g gen) fence() string {
	body := make([]string, 1+g.r.IntN(4))
	for i := range body {
		body[i] = g.sentence(5)
	}
	if g.r.IntN(4) == 0 {
		return "~~~" + g.pick(langs) + "\n" + strings.Join(body, "\n") + "\n~~~"
	}
	return "```" + g.pick(langs) + "\n" + strings.Join(body, "\n") + "\n```"
}

func (g gen) table() string {
	cols := 2 + g.r.IntN(3)
	row := func(f func() string) string {
		c := make([]string, cols)
		for i := range c {
			c[i] = f()
		}
		return "| " + strings.Join(c, " | ") + " |"
	}
	lines := []string{row(func() string { return g.pick(words) }), row(func() string { return g.pick(tableAlns) })}
	for i := 0; i < 1+g.r.IntN(3); i++ {
		lines = append(lines, row(func() string { return g.inline() }))
	}
	return strings.Join(lines, "\n")
}

func (g gen) block() string {
	switch g.r.IntN(12) {
	case 0:
		return strings.Repeat("#", 1+g.r.IntN(6)) + " " + g.sentence(5)
	case 1, 2:
		return g.list()
	case 3:
		return g.quote(g.r.IntN(3))
	case 4:
		return g.fence()
	case 5:
		return g.table()
	case 6:
		return g.pick(htmlBits)
	case 7:
		return strings.Repeat(g.sentence(8)+" ", 30+g.r.IntN(60))
	case 8:
		return "---"
	case 9:
		return "    " + g.sentence(4) + "\n    " + g.sentence(4)
	default:
		return g.para()
	}
}

// generate returns n deterministic, pairwise-distinct markdown posts for the given seed.
func generate(n int, seed uint64) []Input {
	g := gen{rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	out := make([]Input, 0, n)
	seen := make(map[string]bool, n)
	for len(out) < n {
		blocks := make([]string, 1+g.r.IntN(5))
		for j := range blocks {
			blocks[j] = g.block()
		}
		raw := strings.Join(blocks, "\n\n")
		if seen[raw] {
			continue
		}
		seen[raw] = true
		out = append(out, Input{Source: fmt.Sprintf("generated:%d", len(out)), Raw: raw})
	}
	return out
}

// probes are inputs aimed at making the reference cook raise.
func probes() []Input {
	return []Input{
		{Source: "probe:nul-byte", Raw: "a\x00b"},
		{Source: "probe:deep-quotes-1k", Raw: strings.Repeat("> ", 1000) + "x"},
		{Source: "probe:deep-bbcode-quotes", Raw: strings.Repeat("[quote]", 500) + "x"},
		{Source: "probe:unknown-markdown-it-rule", Raw: "x", Opts: map[string]any{"markdown_it_rules": []any{"nonexistent"}}},
		{Source: "probe:unknown-feature", Raw: "x", Opts: map[string]any{"features_override": []any{"nonexistent"}}},
	}
}
