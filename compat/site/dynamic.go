// Derived from Discourse lib/top_menu.rb, app/models/homepage_site_setting.rb, lib/homepage_helper.rb, app/services/hashtag_autocomplete_service.rb, app/services/{category,tag}_hashtag_data_source.rb, lib/discourse_plugin_registry.rb and the blog, chat and live plugins' registrations (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package site

import (
	"slices"
	"sort"
	"strings"

	"app/domain/rbjson"
	"app/domain/settings"
)

// homepageChoices is HomepageSiteSetting.choices: TopMenu.homepage_choices
// (TopMenu.choices | filters - unread), then the plugin homepages whose
// plugin is enabled and whose `enabled` condition holds.
func homepageChoices(s *settings.Settings) []string {
	out := []string{"latest", "new", "unseen", "top", "categories", "read", "posted", "bookmarks", "hot"}
	if !s.Bool("enable_unified_new") {
		out = append(out, "unread")
	}
	for _, f := range filters {
		if f != "unread" && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	// Blog::Configuration.public_enabled? && !custom_domain?; no blog
	// instance has a custom domain in M1 (docs/parity/M1-followups.md).
	if s.Bool("blog_enabled") && !s.Bool("login_required") && !s.Bool("secure_uploads") &&
		!s.Bool("prevent_anons_from_downloading_files") {
		out = append(out, "blog")
	}
	if s.Bool("chat_enabled") && s.Bool("enable_public_channels") {
		out = append(out, "chat")
	}
	return out
}

// homepageOptions is SiteSerializer#homepage_options: the enabled plugins'
// homepages with HomepageHelper.option_path. Chat's path is callable and
// not server-side, so it is nil unless chat is the anonymous homepage, which
// M1 does not model.
func homepageOptions(s *settings.Settings) []any {
	out := []any{}
	if s.Bool("blog_enabled") {
		out = append(out, rbjson.Object{{Key: "id", Val: "blog"}, {Key: "path", Val: "/blog"}, {Key: "server_side", Val: true}})
	}
	if s.Bool("chat_enabled") {
		out = append(out, rbjson.Object{{Key: "id", Val: "chat"}, {Key: "path", Val: nil}, {Key: "server_side", Val: false}})
	}
	return out
}

type typePriority struct {
	typ, context string
	priority     int
}

// hashtagPriorities is HashtagAutocompleteService.contextual_type_priorities:
// core, then chat and live when their plugins are enabled.
func hashtagPriorities(s *settings.Settings) []typePriority {
	out := []typePriority{{"category", "topic-composer", 100}, {"tag", "topic-composer", 50}}
	if s.Bool("chat_enabled") {
		out = append(out, typePriority{"channel", "chat-composer", 200}, typePriority{"category", "chat-composer", 100},
			typePriority{"tag", "chat-composer", 50}, typePriority{"channel", "topic-composer", 10})
	}
	if s.Bool("live_enabled") {
		out = append(out, typePriority{"room", "chat-composer", 150}, typePriority{"room", "topic-composer", 5})
	}
	return out
}

// hashtagSources is HashtagAutocompleteService.enabled_data_sources as (type, icon).
func hashtagSources(s *settings.Settings) [][2]string {
	out := [][2]string{{"category", "folder"}}
	if s.Bool("tagging_enabled") {
		out = append(out, [2]string{"tag", "tag"})
	}
	if s.Bool("chat_enabled") && s.Bool("enable_public_channels") {
		out = append(out, [2]string{"channel", "comment"})
	}
	if s.Bool("live_enabled") {
		out = append(out, [2]string{"room", "microphone-lines"})
	}
	return out
}

// hashtagIcons is HashtagAutocompleteService.data_source_icon_map.
func hashtagIcons(s *settings.Settings) rbjson.Object {
	o := rbjson.Object{}
	for _, src := range hashtagSources(s) {
		o = append(o, rbjson.Member{Key: src[0], Val: src[1]})
	}
	return o
}

// hashtagConfigurations is HashtagAutocompleteService.contexts_with_ordered_types.
func hashtagConfigurations(s *settings.Settings) rbjson.Object {
	enabled := map[string]bool{}
	for _, src := range hashtagSources(s) {
		enabled[src[0]] = true
	}
	prios := hashtagPriorities(s)
	o := rbjson.Object{}
	for _, p := range prios {
		if _, seen := lookupMember(o, p.context); seen {
			continue
		}
		var ctx []typePriority
		for _, q := range prios {
			if q.context == p.context {
				ctx = append(ctx, q)
			}
		}
		sort.SliceStable(ctx, func(i, j int) bool { return ctx[i].priority > ctx[j].priority })
		types := []string{}
		for _, q := range ctx {
			if enabled[q.typ] {
				types = append(types, q.typ)
			}
		}
		o = append(o, rbjson.Member{Key: p.context, Val: types})
	}
	return o
}

func lookupMember(o rbjson.Object, key string) (any, bool) {
	for _, m := range o {
		if m.Key == key {
			return m.Val, true
		}
	}
	return nil, false
}

// anonymousFilters is Discourse.anonymous_filters.
var anonymousFilters = []string{"latest", "top", "categories", "hot"}

// topMenuNames is SiteSetting.top_menu_items' names (TopMenuItem#name).
func topMenuNames(s *settings.Settings) []string {
	var names []string
	for _, item := range s.List("top_menu") {
		name, _, _ := strings.Cut(item, ",")
		names = append(names, name)
	}
	return names
}

// AnonymousHomepage is HomepageHelper.resolve for an anonymous visitor
// (lib/homepage_helper.rb): "blank" while login is required, else
// SiteSetting.anonymous_homepage. No plugin homepage is anonymous in M1.
func AnonymousHomepage(s *settings.Settings) string {
	if s.Bool("login_required") {
		return "blank"
	}
	names := topMenuNames(s)
	homepage := ""
	if configured := s.String("default_homepage"); strings.TrimSpace(configured) != "" && slices.Contains(homepageChoices(s), configured) {
		homepage = configured
	} else if len(names) > 0 {
		homepage = names[0]
	}
	if slices.Contains(anonymousFilters, homepage) {
		return homepage
	}
	for _, name := range names {
		if slices.Contains(anonymousFilters, name) {
			return name
		}
	}
	return ""
}
