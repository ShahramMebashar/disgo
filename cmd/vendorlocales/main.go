// Command vendorlocales vendors the reference's compiled client locale bundles
// (ADR 0007). For every locale with a config/locales/client.<locale>.yml it
// fetches /extra-locales/<digest>/<locale>/{main,mf,admin,wizard}.js from the running
// reference oracle (reset to the basic fixture), applies the "locales" scope of
// oracle/rebrand.yaml and writes resources/locales/<locale>/{main,mf,admin,wizard}.js. It
// also extracts the server strings Disgo renders itself into
// resources/locales/server.<locale>.yml and writes the applicable rebrand
// entries to resources/locales/rebrand.yaml for load-time rebranding.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"app/oracle/harness"
)

// bundles are the vendored client bundles; overrides is empty until M7 and
// is served without a file.
var bundles = []string{"main", "mf", "admin", "wizard"}

// anyDigest is a well-formed digest the reference accepts for any content; it
// only decides caching.
var anyDigest = strings.Repeat("0", 40)

func main() {
	ref := flag.String("ref", "_reference/discourse", "reference source tree")
	oracle := flag.String("oracle", "http://localhost:9292", "reference oracle base URL")
	rebrandPath := flag.String("rebrand", "oracle/rebrand.yaml", "rebrand map")
	out := flag.String("out", "resources/locales", "output directory")
	serverOnly := flag.Bool("server-only", false, "only rewrite the server.<locale>.yml strings (no oracle needed)")
	flag.Parse()
	var err error
	if *serverOnly {
		err = runServerOnly(*ref, *out)
	} else {
		err = run(*ref, *oracle, *rebrandPath, *out)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "vendorlocales:", err)
		os.Exit(1)
	}
}

func run(ref, oracle, rebrandPath, out string) error {
	rb, err := harness.LoadRebrand(rebrandPath)
	if err != nil {
		return err
	}
	locales, err := clientLocales(ref)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	httpc := &http.Client{Timeout: 2 * time.Minute}
	var total int
	for _, l := range locales {
		dir := filepath.Join(out, l)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for _, b := range bundles {
			body, err := fetch(httpc, fmt.Sprintf("%s/extra-locales/%s/%s/%s.js", oracle, anyDigest, l, b))
			if err != nil {
				return err
			}
			body = rb.ApplyScope(body, harness.ScopeLocales)
			total += len(body)
			if err := os.WriteFile(filepath.Join(dir, b+".js"), body, 0o644); err != nil {
				return err
			}
		}
		if err := writeServerStrings(ref, l, out); err != nil {
			return err
		}
	}
	if err := writeRebrand(rb, filepath.Join(out, "rebrand.yaml")); err != nil {
		return err
	}
	fmt.Printf("vendored %d locales, %d bytes of bundles\n", len(locales), total)
	return nil
}

// runServerOnly rewrites the server strings of every vendored locale,
// keeping the client bundles.
func runServerOnly(ref, out string) error {
	locales, err := clientLocales(ref)
	if err != nil {
		return err
	}
	for _, l := range locales {
		if err := writeServerStrings(ref, l, out); err != nil {
			return err
		}
	}
	fmt.Printf("rewrote the server strings of %d locales\n", len(locales))
	return nil
}

func clientLocales(ref string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(ref, "config/locales/client.*.yml"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		out = append(out, strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "client."), ".yml"))
	}
	sort.Strings(out)
	return out, nil
}

func fetch(c *http.Client, url string) ([]byte, error) {
	resp, err := c.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// serverKeys are the server strings M1 renders (research §4), as dotted paths
// into server.<locale>.yml; clientKeys are the js.* paths of client.<locale>.yml
// that I18n.t reads on the server.
var (
	serverKeys = []string{
		"powered_by_html", "log_in", "not_logged_in", "not_found", "invalid_access",
		"original_poster", "most_recent_poster", "frequent_poster", "recent_poster", "poster_description_joiner",
		"rss_description", "page_not_found", "topics_in_category", "category.uncategorized_description",
		"uncategorized_category_name", "post_action_types", "topic_flag_types", "archetypes", "category_types",
		"home_title", "guidelines_topic.guidelines_title", "tos_topic.title", "privacy_topic.title", "sign_up",
		"page_forbidden", "invalid_params", "next_page", "prev_page", "page_num", "crawler_content_hidden",
		"rss_topics_in_category", "posts", "views", "time.formats", "date.month_names",
		"rate_limiter", "search.keyword_search_timeout", "flagging", "post.has_likes", "show_post_in_topic",
		"rss_posts_in_topic", "reading_time", "reading_time_minutes", "likes", "likes_count", "inline_oneboxer",
		"excerpt_image", "badges", "groups.default_names", "groups.default_descriptions",
		"deleted_topic", "not_in_group",
	}
	clientKeys = []string{
		"filters", "browser_update", "user.profile", "user.messages.inbox", "user.bookmarks",
		"topic.create", "topic.create_long", "about.simple_title", "errors.reasons.forbidden",
		"topic.title", "replies", "views", "activity", "user.avatar.name_and_description", "topic.list",
		"categories.category", "action_codes",
		"about.title", "about.our_admins", "about.our_moderators", "about.stats", "about.stat",
		"about.topic_count", "about.post_count", "about.user_count", "about.active_user_count", "about.like_count",
	}
)

func writeServerStrings(ref, locale, out string) error {
	subset := map[string]any{}
	for _, src := range []struct {
		file, prefix string
		keys         []string
	}{
		{"server", "", serverKeys},
		{"client", "js", clientKeys},
	} {
		tree, err := localeTree(filepath.Join(ref, "config/locales", src.file+"."+locale+".yml"), locale)
		if err != nil {
			return err
		}
		dst := subset
		if src.prefix != "" {
			tree, _ = tree[src.prefix].(map[string]any)
			next, _ := subset[src.prefix].(map[string]any)
			if next == nil {
				next = map[string]any{}
				subset[src.prefix] = next
			}
			dst = next
		}
		for _, k := range src.keys {
			if v, ok := lookup(tree, k); ok {
				insert(dst, k, v)
			}
		}
	}
	raw, err := yaml.Marshal(map[string]any{locale: subset})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "server."+locale+".yml"), raw, 0o644)
}

// localeTree returns the subtree under the locale key, or nil when the file is absent.
func localeTree(path, locale string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var doc map[string]map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc[locale], nil
}

func lookup(tree map[string]any, dotted string) (any, bool) {
	var node any = tree
	for _, p := range strings.Split(dotted, ".") {
		m, ok := node.(map[string]any)
		if !ok {
			return nil, false
		}
		if node, ok = m[p]; !ok {
			return nil, false
		}
	}
	return node, true
}

func insert(dst map[string]any, dotted string, v any) {
	parts := strings.Split(dotted, ".")
	for _, p := range parts[:len(parts)-1] {
		next, _ := dst[p].(map[string]any)
		if next == nil {
			next = map[string]any{}
			dst[p] = next
		}
		dst = next
	}
	dst[parts[len(parts)-1]] = v
}

// writeRebrand writes the entries that apply to locale strings, in order, so
// domain/i18n can rebrand server strings at load time with the same map.
func writeRebrand(rb harness.Rebrand, path string) error {
	type entry struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	var out []entry
	for _, e := range rb {
		if e.Scope == "" || e.Scope == harness.ScopeLocales {
			out = append(out, entry{e.From, e.To})
		}
	}
	// JSON is valid YAML, and yaml.v3 does not round-trip multi-line literal
	// blocks with an indentation indicator, which some entries need.
	var raw bytes.Buffer
	raw.WriteString("# Generated by cmd/vendorlocales from oracle/rebrand.yaml (scope: locales); DO NOT EDIT.\n")
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		return err
	}
	return os.WriteFile(path, raw.Bytes(), 0o644)
}
