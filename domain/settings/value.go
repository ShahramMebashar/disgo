package settings

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// DefaultLocale is SiteSettings::DefaultsProvider::DEFAULT_LOCALE.
const DefaultLocale = "en"

// Settings resolves setting values the way SiteSetting's getters do: the DB
// override cast by type, else the (locale or upcoming-change) default.
type Settings struct {
	defs    []Def
	byName  map[string]*Def
	values  Values
	uploads UploadURLs
}

// New returns Settings over defs, DB overrides v (nil: none) and uploads (nil: none).
func New(defs []Def, v Values, uploads UploadURLs) *Settings {
	if v == nil {
		v = MapValues{}
	}
	s := &Settings{defs: defs, byName: make(map[string]*Def, len(defs)), values: v, uploads: uploads}
	for i := range defs {
		if _, dup := s.byName[defs[i].Name]; !dup {
			s.byName[defs[i].Name] = &defs[i]
		}
	}
	return s
}

// Def returns the definition of name.
func (s *Settings) Def(name string) (*Def, bool) {
	d, ok := s.byName[name]
	return d, ok
}

// Bool is the setting's value as a Ruby truthy-true check (`== true`).
func (s *Settings) Bool(name string) bool { return s.Value(name) == true }

// String is the setting's value as Ruby's to_s.
func (s *Settings) String(name string) string { return rubyString(s.Value(name)) }

// Int is the setting's value as Ruby's to_i.
func (s *Settings) Int(name string) int64 {
	switch v := s.Value(name).(type) {
	case int64:
		return v
	case rbFloat:
		return int64(v)
	}
	return rubyToI(s.String(name))
}

// Value is SiteSetting.public_send(name): nil, bool, int64, a float, a string,
// or raw JSON. Upload settings yield their upload id, as stored.
func (s *Settings) Value(name string) any {
	if name == "default_locale" {
		return s.locale()
	}
	d, ok := s.byName[name]
	if !ok || d.Computed {
		return nil
	}
	if d.Upcoming != nil {
		return s.upcomingEnabled(d)
	}
	v := s.current(d)
	if d.Mandatory != "" {
		return mergeMandatory(d.Mandatory, rubyString(v))
	}
	return v
}

// List is a list setting split like String#split("|"): trailing empty fields are dropped.
func (s *Settings) List(name string) []string { return rubySplit(s.String(name)) }

func (s *Settings) locale() string {
	if v, ok := s.values.Get("default_locale"); ok && v != "" {
		return v
	}
	return DefaultLocale
}

// current is SiteSetting.current[name] after refresh!: the DB value cast by
// type, else the default for the site locale, else an active upcoming
// change's default override (lib/site_setting_extension.rb:625-699).
func (s *Settings) current(d *Def) any {
	if raw, ok := s.values.Get(d.Name); ok && inChoices(d, raw) {
		return castDB(d, raw)
	}
	if o := d.Override; o != nil && s.changeEnabled(o.Change) {
		return literalValue(o.NewDefault, o.Kind)
	}
	if v, ok := d.LocaleDefaults[s.locale()]; ok {
		return literalValue(v, d.DefaultKind)
	}
	return literalValue(d.Default, d.DefaultKind)
}

// defaultValue is SiteSetting.defaults[name]: the en default, with active
// upcoming-change overrides.
func (s *Settings) defaultValue(d *Def) any {
	if o := d.Override; o != nil && s.changeEnabled(o.Change) {
		return literalValue(o.NewDefault, o.Kind)
	}
	return literalValue(d.Default, d.DefaultKind)
}

func (s *Settings) changeEnabled(name string) bool {
	d, ok := s.byName[name]
	return ok && d.Upcoming != nil && s.upcomingEnabled(d)
}

// inChoices reports whether a stored string enum value is one of its
// literal choices. The reference validates on write; a value written past
// that (a direct DB edit) reads as the default here because callers build
// SQL from some enums (top_page_default_timeframe).
func inChoices(d *Def, raw string) bool {
	if d.Type != TypeEnum || len(d.Choices) == 0 || d.DefaultKind == KindInt {
		return true
	}
	return slices.Contains(d.Choices, raw)
}

// castDB is TypeSupervisor#to_rb_value for a stored string.
func castDB(d *Def, raw string) any {
	switch d.Type {
	case TypeBool:
		return raw == "t" || raw == "true"
	case TypeInteger, TypeFileSizeRestriction:
		return rubyToI(raw)
	case TypeFloat:
		return rbFloat(rubyToF(raw))
	case TypeNull:
		return nil
	case TypeEnum:
		if d.DefaultKind == KindInt {
			return rubyToI(raw)
		}
	}
	return raw
}

// literalValue is a YAML default as Psych loaded it.
func literalValue(text string, k Kind) any {
	switch k {
	case KindInt:
		i, _ := strconv.ParseInt(text, 10, 64)
		return i
	case KindFloat:
		f, _ := strconv.ParseFloat(text, 64)
		return rbFloat(f)
	case KindBool:
		return text == "true"
	case KindJSON:
		return rawJSON(text)
	}
	return text
}

// mergeMandatory is `(mandatory.split("|") | value.to_s.split("|")).join("|")`.
func mergeMandatory(mandatory, value string) string {
	var out []string
	for _, p := range append(rubySplit(mandatory), rubySplit(value)...) {
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return strings.Join(out, "|")
}

// rubySplit is String#split("|"): trailing empty fields are dropped.
func rubySplit(s string) []string {
	parts := strings.Split(s, "|")
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

var (
	intPrefix   = regexp.MustCompile(`^\s*[+-]?\d+(?:_\d+)*`)
	floatPrefix = regexp.MustCompile(`^\s*[+-]?\d+(?:_\d+)*(?:\.\d+(?:_\d+)*)?(?:[eE][+-]?\d+)?`)
)

// rubyToI is String#to_i: the leading integer, else 0.
func rubyToI(s string) int64 {
	m := strings.ReplaceAll(strings.TrimSpace(intPrefix.FindString(s)), "_", "")
	i, _ := strconv.ParseInt(m, 10, 64)
	return i
}

// rubyToF is String#to_f: the leading float, else 0.
func rubyToF(s string) float64 {
	m := strings.ReplaceAll(strings.TrimSpace(floatPrefix.FindString(s)), "_", "")
	f, _ := strconv.ParseFloat(m, 64)
	return f
}

// rubyString is Object#to_s for setting values.
func rubyString(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case rbFloat:
		return v.String()
	case rawJSON:
		return string(v)
	}
	return ""
}
