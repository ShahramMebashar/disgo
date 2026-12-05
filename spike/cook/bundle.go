// Derived from Discourse lib/pretty_text.rb (create_es6_context, markdown) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-05.

package cook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Script is one JS source evaluated after the core bundle.
type Script struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

// Bundle is everything PrettyText.create_es6_context feeds its context,
// fetched from the reference by fetch-bundle.sh.
type Bundle struct {
	Core        string         // tmp/pretty-text-processor/pretty-text-*.js
	Helpers     []string       // PrettyText::Helpers.instance_methods
	Extras      []Script       // plugin discourse-markdown + vendored pretty-text
	EmojiJSON   string         // Emoji.unicode_replacements_json
	BaseOptions map[string]any // PrettyText.markdown opt_input for opts = {}
}

// LoadBundle reads a fetched bundle directory.
func LoadBundle(dir string) (*Bundle, error) {
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }
	core, err := read("pretty-text.js")
	if err != nil {
		return nil, err
	}
	emoji, err := read("emoji-unicode.json")
	if err != nil {
		return nil, err
	}
	b := &Bundle{Core: string(core), EmojiJSON: string(emoji)}
	raw, err := read("extras.json")
	if err != nil {
		return nil, err
	}
	var ex struct {
		Helpers []string `json:"helpers"`
		Scripts []Script `json:"scripts"`
	}
	if err := json.Unmarshal(raw, &ex); err != nil {
		return nil, fmt.Errorf("extras.json: %w", err)
	}
	b.Helpers, b.Extras = ex.Helpers, ex.Scripts
	raw, err = read("cook-options.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &b.BaseOptions); err != nil {
		return nil, fmt.Errorf("cook-options.json: %w", err)
	}
	return b, nil
}

// PreludeJS mirrors the part of create_es6_context that runs before the
// bundle. Host functions: __disgo_log(level, msg) and
// __disgo_helper(method, argsJSON) -> resultJSON (throws on a miss).
func (b *Bundle) PreludeJS() string {
	names, _ := json.Marshal(b.Helpers)
	return `window = globalThis; window.devicePixelRatio = 2;
console = {
  prefix: "[PrettyText] ",
  log: function(...args){ __disgo_log("info", console.prefix + args.join(" ")); },
  warn: function(...args){ __disgo_log("warn", console.prefix + args.join(" ")); },
  error: function(...args){ __disgo_log("error", console.prefix + args.join(" ")); }
};
__PRETTY_TEXT = true;
__Ruby = {};
` + string(names) + `.forEach(function (m) {
  __Ruby[m] = function (...args) { return JSON.parse(__disgo_helper(m, JSON.stringify(args))); };
});
`
}

// Scripts is everything create_es6_context evaluates, in reference order:
// prelude, core bundle, __PrettyText.setUnicode (pretty_text.rb:102-103),
// plugin and vendored scripts, then the __disgo_cook(text, optJSON) entry
// every engine calls.
func (b *Bundle) Scripts() []Script {
	out := []Script{
		{"prelude.js", b.PreludeJS()},
		{"pretty-text.js", b.Core},
		{"set-unicode.js", "__PrettyText.setUnicode(" + b.EmojiJSON + ");\n"},
	}
	out = append(out, b.Extras...)
	return append(out, Script{"cook-entry.js",
		"__disgo_cook = function (text, o) { return __PrettyText.cook(text, JSON.parse(o)); };\n"})
}

// OptionsJSON builds the second __PrettyText.cook argument the way
// PrettyText.markdown maps cook opts onto opt_input.
func (b *Bundle) OptionsJSON(opts map[string]any) ([]byte, error) {
	if ctx, ok := opts["hashtag_context"]; ok && ctx != "topic-composer" {
		return nil, fmt.Errorf("hashtag_context %v: only topic-composer is fetched", ctx)
	}
	o := make(map[string]any, len(b.BaseOptions)+4)
	for k, v := range b.BaseOptions {
		o[k] = v
	}
	if opts["sanitize"] == false {
		o["watchedWordsReplace"] = withoutHTML(o["watchedWordsReplace"])
		o["disableSanitizer"] = true
	}
	if truthy(opts["disable_emojis"]) {
		o["disableEmojis"] = true
	}
	copyTruthy(o, opts, map[string]string{
		"features": "features", "features_override": "featuresOverride",
		"markdown_it_rules": "markdownItRules", "force_quote_link": "forceQuoteLink",
		"onebox_limit": "oneboxLimit",
	})
	for from, to := range map[string]string{"topic_id": "topicId", "post_id": "postId", "user_id": "userId"} {
		if truthy(opts[from]) {
			o[to] = rubyToI(opts[from])
		}
	}
	if ids, ok := opts["hashtag_user_ids"].([]any); ok && len(ids) > 0 {
		o["hashtagUserIds"] = ids
	}
	return json.Marshal(o)
}

func copyTruthy(dst, src map[string]any, names map[string]string) {
	for from, to := range names {
		if truthy(src[from]) {
			dst[to] = src[from]
		}
	}
}

// truthy is Ruby truthiness: everything but nil and false.
func truthy(v any) bool { return v != nil && v != false }

// rubyToI approximates Ruby's #to_i for JSON numbers and strings.
func rubyToI(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case string:
		s := strings.TrimSpace(x)
		end := 0
		for end < len(s) && (s[end] >= '0' && s[end] <= '9' || end == 0 && s[end] == '-') {
			end++
		}
		n, _ := strconv.ParseInt(s[:end], 10, 64)
		return n
	}
	return 0
}

// withoutHTML drops the "html" attribute of each watched-word replacement.
func withoutHTML(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := make(map[string]any, len(m))
	for k, attrs := range m {
		if a, ok := attrs.(map[string]any); ok {
			c := make(map[string]any, len(a))
			for ak, av := range a {
				if ak != "html" {
					c[ak] = av
				}
			}
			attrs = c
		}
		out[k] = attrs
	}
	return out
}
