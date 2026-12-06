package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"app/parity"
	"gopkg.in/yaml.v3"
)

// def is a Def plus what only the generator needs.
type def struct {
	Def
	static string // the `type:`/`enum:` static type, "" when derived from the default
}

// literal is a YAML default as Ruby's Psych loads it.
type literal struct {
	text string
	kind Kind
}

// yaml11Bools are plain scalars Psych (YAML 1.1) loads as booleans but
// yaml.v3 loads as strings; the generator refuses them rather than diverge.
var yaml11Bools = map[string]bool{"yes": true, "no": true, "on": true, "off": true, "y": true, "n": true}

func scalar(n *yaml.Node) (literal, error) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	switch n.Kind {
	case yaml.SequenceNode, yaml.MappingNode:
		var v any
		if err := n.Decode(&v); err != nil {
			return literal{}, err
		}
		return literal{jsonText(v), KindJSON}, nil
	case yaml.ScalarNode:
	default:
		return literal{}, fmt.Errorf("line %d: unsupported node", n.Line)
	}
	if n.Style == 0 && yaml11Bools[strings.ToLower(n.Value)] {
		return literal{}, fmt.Errorf("line %d: plain %q is a YAML 1.1 boolean in Psych", n.Line, n.Value)
	}
	switch n.ShortTag() {
	case "!!str":
		return literal{n.Value, KindString}, nil
	case "!!bool":
		var b bool
		if err := n.Decode(&b); err != nil {
			return literal{}, err
		}
		return literal{strconv.FormatBool(b), KindBool}, nil
	case "!!int":
		var i int64
		if err := n.Decode(&i); err != nil {
			return literal{}, err
		}
		return literal{strconv.FormatInt(i, 10), KindInt}, nil
	case "!!float":
		var f float64
		if err := n.Decode(&f); err != nil {
			return literal{}, err
		}
		return literal{strconv.FormatFloat(f, 'g', -1, 64), KindFloat}, nil
	}
	return literal{}, fmt.Errorf("line %d: unsupported default %q (%s)", n.Line, n.Value, n.ShortTag())
}

// pairs returns a mapping node's key/value pairs in document order.
func pairs(n *yaml.Node) [][2]*yaml.Node {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	var out [][2]*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, [2]*yaml.Node{n.Content[i], n.Content[i+1]})
	}
	return out
}

// loadDefs reads every settings file in SiteSetting load order
// (app/models/site_setting.rb:109-132): core, then plugins/*/config/settings.yml
// sorted by path, which is Ruby's Dir[] order.
func loadDefs(ref string) ([]def, error) {
	files, err := parity.SettingsFiles(ref)
	if err != nil {
		return nil, err
	}
	var defs []def
	seen := map[string]int{}
	for _, f := range files {
		plugin := ""
		if strings.HasPrefix(f, "plugins/") {
			plugin = strings.Split(f, "/")[1]
		}
		fileDefs, err := loadFile(filepath.Join(ref, f), plugin)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, d := range fileDefs {
			if i, dup := seen[d.Name]; dup {
				if err := redefine(&defs[i], d); err != nil {
					return nil, fmt.Errorf("%s: %w", f, err)
				}
				continue
			}
			seen[d.Name] = len(defs)
			defs = append(defs, d)
		}
	}
	for i := range defs {
		if v, ok := rebrandedDefaults[defs[i].Name]; ok && defs[i].Default == v.from {
			defs[i].Default = v.to
		}
	}
	return defs, nil
}

// rebrandedDefaults are defaults that spell the product name: Disgo never
// ships "Discourse" (oracle/rebrand.yaml maps the reference's default title).
var rebrandedDefaults = map[string]struct{ from, to string }{
	"title": {"Discourse", "Disgo"},
}

// redefine applies a second definition of a setting the way a second
// SiteSetting.setting call does (lib/site_setting_extension.rb:1379-1525):
// the setting keeps its load-order position, the default and most options are
// replaced, hidden and secret only accumulate, choices concatenate, and a
// static type survives unless replaced.
func redefine(old *def, d def) error {
	if d.Client && !old.Client {
		return fmt.Errorf("%s: redefinition adds client: true, which would move its siteSettings position; not modelled", d.Name)
	}
	if d.static == "" {
		d.static = old.static
	}
	d.Type = d.static
	if d.Type == "" {
		d.Type = valueType(d.DefaultKind)
	}
	if d.Enum == "" {
		d.Enum = old.Enum
	}
	if d.ListType == "" {
		d.ListType = old.ListType
	}
	if d.Mandatory == "" {
		d.Mandatory = old.Mandatory
	}
	if d.Override == nil {
		d.Override = old.Override
	}
	if d.Upcoming == nil {
		d.Upcoming = old.Upcoming
	} else if old.Upcoming != nil {
		return fmt.Errorf("%s: merged upcoming_change metadata not modelled", d.Name)
	}
	if len(old.LocaleDefaults) > 0 {
		return fmt.Errorf("%s: redefined locale defaults not modelled", d.Name)
	}
	d.Client = old.Client
	d.Hidden = d.Hidden || old.Hidden
	d.Secret = d.Secret || old.Secret
	d.Choices = append(append([]string(nil), old.Choices...), d.Choices...)
	if d.Plugin == "" {
		d.Plugin = old.Plugin
	}
	*old = d
	return nil
}

func loadFile(path, plugin string) ([]def, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	var defs []def
	for _, area := range pairs(doc.Content[0]) {
		for _, kv := range pairs(area[1]) {
			d, err := parseSetting(kv[0].Value, kv[1])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", kv[0].Value, err)
			}
			d.Plugin = plugin
			defs = append(defs, d)
		}
	}
	return defs, nil
}

func parseSetting(name string, n *yaml.Node) (def, error) {
	d := def{Def: Def{Name: name}}
	if n.Kind != yaml.MappingNode {
		lit, err := scalar(n)
		if err != nil {
			return d, err
		}
		d.Default, d.DefaultKind = lit.text, lit.kind
		d.Type = valueType(lit.kind)
		return d, nil
	}
	opts := map[string]*yaml.Node{}
	for _, kv := range pairs(n) {
		opts[kv[0].Value] = kv[1]
	}
	dn, ok := opts["default"]
	if !ok || dn.ShortTag() == "!!null" {
		return d, fmt.Errorf("missing default")
	}
	lit, err := scalar(dn)
	if err != nil {
		return d, err
	}
	d.Default, d.DefaultKind = lit.text, lit.kind
	if err := parseOpts(&d, opts); err != nil {
		return d, err
	}
	return d, nil
}

func parseOpts(d *def, opts map[string]*yaml.Node) error {
	flag := func(k string) bool { return opts[k] != nil && opts[k].Value == "true" }
	str := func(k string) string {
		if opts[k] == nil {
			return ""
		}
		return opts[k].Value
	}
	d.Client, d.Hidden, d.Secret, d.Themeable = flag("client"), flag("hidden"), flag("secret"), flag("themeable")
	d.ListType, d.Enum, d.Mandatory = str("list_type"), str("enum"), str("mandatory_values")
	d.static = staticType(str("type"), d.Enum)
	d.Type = d.static
	if d.Type == "" {
		d.Type = valueType(d.DefaultKind)
	}
	if c := opts["choices"]; c != nil && c.Kind == yaml.SequenceNode {
		_ = c.Decode(&d.Choices)
	}
	if n := opts["depends_on"]; n != nil {
		if err := n.Decode(&d.DependsOn); err != nil {
			return fmt.Errorf("depends_on: %w", err)
		}
	}
	if err := parseDependsValues(d, opts["depends_on_values"]); err != nil {
		return err
	}
	if err := parseLocaleDefaults(d, opts["locale_default"]); err != nil {
		return err
	}
	if err := parseOverride(d, opts["upcoming_change_default_override"]); err != nil {
		return err
	}
	return parseUpcoming(d, opts["upcoming_change"])
}

func parseDependsValues(d *def, n *yaml.Node) error {
	if n == nil {
		return nil
	}
	d.DependsValues = map[string][]string{}
	for _, kv := range pairs(n) {
		var vals []string
		if kv[1].Kind == yaml.SequenceNode {
			for _, c := range kv[1].Content {
				vals = append(vals, c.Value)
			}
		} else {
			vals = []string{kv[1].Value}
		}
		d.DependsValues[kv[0].Value] = vals
	}
	return nil
}

func parseLocaleDefaults(d *def, n *yaml.Node) error {
	if n == nil {
		return nil
	}
	d.LocaleDefaults = map[string]string{}
	for _, kv := range pairs(n) {
		lit, err := scalar(kv[1])
		if err != nil {
			return fmt.Errorf("locale_default %s: %w", kv[0].Value, err)
		}
		if lit.kind != d.DefaultKind {
			return fmt.Errorf("locale_default %s: kind differs from default", kv[0].Value)
		}
		d.LocaleDefaults[kv[0].Value] = lit.text
	}
	return nil
}

func parseOverride(d *def, n *yaml.Node) error {
	if n == nil {
		return nil
	}
	o := &DefaultOverride{}
	for _, kv := range pairs(n) {
		switch kv[0].Value {
		case "upcoming_change":
			o.Change = kv[1].Value
		case "new_default":
			lit, err := scalar(kv[1])
			if err != nil {
				return fmt.Errorf("new_default: %w", err)
			}
			o.NewDefault, o.Kind = lit.text, lit.kind
		}
	}
	d.Override = o
	return nil
}

func parseUpcoming(d *def, n *yaml.Node) error {
	if n == nil {
		return nil
	}
	u := &Upcoming{RequiresPluginEnabled: true}
	for _, kv := range pairs(n) {
		switch kv[0].Value {
		case "status":
			u.Status = kv[1].Value
		case "impact":
			u.Impact = kv[1].Value
		case "group_setting":
			u.GroupSetting = kv[1].Value
		case "body_class":
			u.BodyClass = kv[1].Value == "true"
		case "requires_plugin_enabled":
			u.RequiresPluginEnabled = kv[1].Value != "false"
		case "allow_enabled_for":
			if kv[1].Kind == yaml.SequenceNode {
				if err := kv[1].Decode(&u.AllowEnabledFor); err != nil {
					return err
				}
			} else {
				u.AllowEnabledFor = []string{kv[1].Value}
			}
		}
	}
	d.Upcoming = u
	return nil
}

// staticType is TypeSupervisor#get_data_type's static branch: a `type:` that
// names a known type, or enum for an `enum:` class.
func staticType(t, enum string) string {
	if t == "" && enum != "" {
		t = "enum"
	}
	if _, ok := types[t]; ok {
		return t
	}
	return ""
}

// valueType is TypeSupervisor.parse_value_type.
func valueType(k Kind) string {
	switch k {
	case KindInt:
		return "integer"
	case KindFloat:
		return "float"
	case KindBool:
		return "bool"
	case KindJSON:
		return "objects"
	}
	return "string"
}

var enabledSettingRe = regexp.MustCompile(`(?m)^enabled_site_setting :(\w+)`)

// pluginEnabledSettings reads each bundled plugin's enabled_site_setting.
func pluginEnabledSettings(ref string) (map[string]string, error) {
	files, err := filepath.Glob(filepath.Join(ref, "plugins", "*", "plugin.rb"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if m := enabledSettingRe.FindSubmatch(b); m != nil {
			out[filepath.Base(filepath.Dir(f))] = string(m[1])
		}
	}
	return out, nil
}
