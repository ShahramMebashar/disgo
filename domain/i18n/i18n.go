// Package i18n is Disgo's server-side translation lookup: I18n.t for the
// strings the server renders itself (filter titles, poster descriptions, error
// messages, powered_by_html, manifest shortcut names).
//
// Derived from Discourse (GPLv2): config/locales/server.*.yml and the
// js.* subtree of client.*.yml read by I18n.t, and Rails i18n's fallback,
// interpolation and pluralization semantics.
package i18n

import (
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"
)

// Fallback is the locale every lookup falls back to (Discourse's default_locale).
const Fallback = "en"

// Bundle holds the translations of every loaded locale.
type Bundle struct {
	trees map[string]map[string]any
}

// Load reads every server.<locale>.yml at the root of fsys. rebrand, when
// non-nil, is applied to every string value once, at load time.
func Load(fsys fs.FS, rebrand func(string) string) (*Bundle, error) {
	names, err := fs.Glob(fsys, "server.*.yml")
	if err != nil {
		return nil, err
	}
	b := &Bundle{trees: map[string]map[string]any{}}
	for _, name := range names {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		var doc map[string]any
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for locale, tree := range doc {
			m, ok := tree.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s: locale %q is not a map", name, locale)
			}
			b.trees[locale] = rebrandTree(m, rebrand)
		}
	}
	return b, nil
}

func rebrandTree(m map[string]any, rebrand func(string) string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = rebrandValue(v, rebrand)
	}
	return out
}

// rebrandValue rebrands every string inside v and keeps all other values.
func rebrandValue(v any, rebrand func(string) string) any {
	switch v := v.(type) {
	case map[string]any:
		return rebrandTree(v, rebrand)
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = rebrandValue(e, rebrand)
		}
		return out
	case string:
		if rebrand != nil {
			return rebrand(v)
		}
	}
	return v
}

// Locales lists the loaded locales, sorted.
func (b *Bundle) Locales() []string {
	out := make([]string, 0, len(b.trees))
	for l := range b.trees {
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

var interpolation = regexp.MustCompile(`%\{(\w+)\}`)

// T looks up key (dotted) for locale, falling back to Fallback, then
// interpolates %{name} from args. A "count" arg selects a plural form
// (zero, one, other) when the entry is a map. A missing key renders as
// "Translation missing: <locale>.<key>", as Rails does.
//
// Known gap: plural selection is English-style only (count 0 uses "zero" when
// present, 1 uses "one", everything else "other"). The CLDR categories few,
// many, two of locales such as ru, ar and pl are not implemented; M1 only
// reads count-0 filter titles and en strings.
func (b *Bundle) T(locale, key string, args map[string]any) string {
	if s, ok := b.find(locale, key, args); ok {
		return interpolate(s, args)
	}
	return "Translation missing: " + locale + "." + key
}

// TOr is I18n.t(key, default: fallback): fallback, uninterpolated, when the
// key is missing in locale and in Fallback. With interpolation args, a
// translation naming an argument that was not passed also yields fallback,
// as observed in the reference (topic_flag_types.notify_moderators.description
// with only base_path renders the flag's empty default).
func (b *Bundle) TOr(locale, key, fallback string, args map[string]any) string {
	s, ok := b.find(locale, key, args)
	if !ok || (args != nil && missingArg(s, args)) {
		return fallback
	}
	return interpolate(s, args)
}

// find looks key up in locale, then in Fallback.
func (b *Bundle) find(locale, key string, args map[string]any) (string, bool) {
	for _, l := range []string{locale, Fallback} {
		if s, ok := b.lookup(l, key, args); ok {
			return s, true
		}
	}
	return "", false
}

func (b *Bundle) lookup(locale, key string, args map[string]any) (string, bool) {
	var node any = b.trees[locale]
	for _, part := range strings.Split(key, ".") {
		m, ok := node.(map[string]any)
		if !ok {
			return "", false
		}
		if node, ok = m[part]; !ok {
			return "", false
		}
	}
	switch v := node.(type) {
	case string:
		return v, true
	case map[string]any:
		count, ok := toInt(args["count"])
		if !ok {
			return "", false
		}
		form := "other"
		switch {
		case count == 0 && v["zero"] != nil:
			form = "zero"
		case count == 1:
			form = "one"
		}
		s, ok := v[form].(string)
		return s, ok
	}
	return "", false
}

func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	}
	return 0, false
}

func missingArg(s string, args map[string]any) bool {
	for _, m := range interpolation.FindAllString(s, -1) {
		if _, ok := args[m[2:len(m)-1]]; !ok {
			return true
		}
	}
	return false
}

func interpolate(s string, args map[string]any) string {
	if !strings.Contains(s, "%{") {
		return s
	}
	return interpolation.ReplaceAllStringFunc(s, func(m string) string {
		if v, ok := args[m[2:len(m)-1]]; ok {
			return fmt.Sprint(v)
		}
		return m
	})
}

var def atomic.Pointer[Bundle]

// SetDefault sets the bundle used by the package-level T.
func SetDefault(b *Bundle) { def.Store(b) }

// T is Bundle.T on the default bundle.
func T(locale, key string, args map[string]any) string {
	b := def.Load()
	if b == nil {
		return "Translation missing: " + locale + "." + key
	}
	return b.T(locale, key, args)
}

// TOr is Bundle.TOr on the default bundle.
func TOr(locale, key, fallback string, args map[string]any) string {
	b := def.Load()
	if b == nil {
		return fallback
	}
	return b.TOr(locale, key, fallback, args)
}

// L is I18n.l(time, format: name) for the strftime directives the server
// formats use (%B, %-d, %d, %Y, %m, %l, %M, %P; others are left as written): the
// time.formats entry, month names from date.month_names, falling back to
// Fallback.
func (b *Bundle) L(locale string, t time.Time, name string) string {
	format, ok := b.find(locale, "time.formats."+name, nil)
	if !ok {
		return "Translation missing: " + locale + ".time.formats." + name
	}
	months := b.list(locale, "date.month_names")
	var out strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' || i+1 == len(format) {
			out.WriteByte(format[i])
			continue
		}
		directive := format[i+1 : i+2]
		if directive == "-" && i+2 < len(format) {
			directive = format[i+1 : i+3]
		}
		out.WriteString(strftime(directive, t, months))
		i += len(directive)
	}
	return out.String()
}

// strftime formats one directive of a server time format.
func strftime(directive string, t time.Time, months []string) string {
	switch directive {
	case "B":
		if m := int(t.Month()); m < len(months) {
			return months[m]
		}
		return ""
	case "-d":
		return strconv.Itoa(t.Day())
	case "d":
		return fmt.Sprintf("%02d", t.Day())
	case "Y":
		return strconv.Itoa(t.Year())
	case "m":
		return fmt.Sprintf("%02d", int(t.Month()))
	case "l": // 12-hour clock, space padded
		return fmt.Sprintf("%2d", (t.Hour()+11)%12+1)
	case "M":
		return fmt.Sprintf("%02d", t.Minute())
	case "P":
		if t.Hour() < 12 {
			return "am"
		}
		return "pm"
	}
	return "%" + directive
}

// list is a list-valued entry (date.month_names) in locale or Fallback.
func (b *Bundle) list(locale, key string) []string {
	for _, l := range []string{locale, Fallback} {
		var node any = b.trees[l]
		for _, part := range strings.Split(key, ".") {
			m, _ := node.(map[string]any)
			node = m[part]
		}
		if items, ok := node.([]any); ok {
			out := make([]string, len(items))
			for i, it := range items {
				out[i], _ = it.(string)
			}
			return out
		}
	}
	return nil
}

// L is Bundle.L on the default bundle.
func L(locale string, t time.Time, name string) string {
	b := def.Load()
	if b == nil {
		return "Translation missing: " + locale + ".time.formats." + name
	}
	return b.L(locale, t, name)
}
