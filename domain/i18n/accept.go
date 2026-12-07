package i18n

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Locales are the locales the default bundle loaded, sorted
// (LocaleSiteSetting.supported_locales).
func Locales() []string {
	b := def.Load()
	if b == nil {
		return []string{Fallback}
	}
	out := make([]string, 0, len(b.trees))
	for l := range b.trees {
		out = append(out, l)
	}
	slices.Sort(out)
	return out
}

var (
	languageTag = regexp.MustCompile(`(?i)^[a-z\-0-9]+|\*$`)
	territory   = regexp.MustCompile(`(?i)-[a-z0-9]+$`)
	whitespace  = regexp.MustCompile(`\s+`)
	localeSep   = regexp.MustCompile(`[_-]`)
)

// ParseAcceptLanguage is HttpLanguageParser.parse: the first available
// locale compatible with the header's preferences (http_accept_language's
// language_region_compatible_from), else fallback.
func ParseAcceptLanguage(header string, available []string, fallback string) string {
	sanitized := make([]string, len(available))
	for i, l := range available {
		var parts []string
		for _, p := range localeSep.Split(strings.ReplaceAll(l, "_", "-"), -1) {
			if !strings.HasPrefix(p, "x") {
				parts = append(parts, p)
			}
		}
		sanitized[i] = strings.Join(parts, "-")
	}
	for _, preferred := range preferredLanguages(strings.ReplaceAll(header, "_", "-")) {
		preferred = strings.ToLower(preferred)
		lang, _, _ := strings.Cut(preferred, "-")
		for _, a := range sanitized {
			al := strings.ToLower(a)
			alang, _, _ := strings.Cut(al, "-")
			if preferred == al || lang == alang {
				return strings.ReplaceAll(a, "-", "_")
			}
		}
	}
	return fallback
}

// preferredLanguages is Parser#user_preferred_languages: the tags by
// descending quality, wildcards dropped; a malformed header is none.
func preferredLanguages(header string) []string {
	type pref struct {
		tag string
		q   float64
	}
	var prefs []pref
	for _, lang := range strings.Split(whitespace.ReplaceAllString(header, ""), ",") {
		tag, quality, hasQ := strings.Cut(lang, ";q=")
		if !languageTag.MatchString(tag) {
			return nil
		}
		tag = territory.ReplaceAllStringFunc(strings.ToLower(tag), strings.ToUpper)
		q := 1.0
		if hasQ {
			q, _ = strconv.ParseFloat(quality, 64)
		}
		if tag != "*" {
			prefs = append(prefs, pref{tag, q})
		}
	}
	sort.SliceStable(prefs, func(i, j int) bool { return prefs[i].q > prefs[j].q })
	out := make([]string, len(prefs))
	for i, p := range prefs {
		out[i] = p.tag
	}
	return out
}
