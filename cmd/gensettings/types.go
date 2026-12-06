package main

// The generator mirrors domain/settings' Def instead of importing it, so it
// still builds when the generated file it replaces is stale or broken.

type Kind uint8

const (
	KindString Kind = iota
	KindInt
	KindFloat
	KindBool
	KindJSON
)

type Upcoming struct {
	Status                string
	Impact                string
	GroupSetting          string
	AllowEnabledFor       []string
	RequiresPluginEnabled bool
	BodyClass             bool
}

type DefaultOverride struct {
	Change     string
	NewDefault string
	Kind       Kind
}

type Def struct {
	Name           string
	Type           string
	Default        string
	DefaultKind    Kind
	LocaleDefaults map[string]string
	Client         bool
	Hidden         bool
	Secret         bool
	Themeable      bool
	ListType       string
	Choices        []string
	Enum           string
	Mandatory      string
	DependsOn      []string
	DependsValues  map[string][]string
	Override       *DefaultOverride
	Upcoming       *Upcoming
	Plugin         string
	Computed       bool
}

// types are the SiteSettings::TypeSupervisor.types names.
var types = map[string]bool{}

func init() {
	for _, t := range []string{"string", "time", "integer", "float", "bool", "null", "enum", "list",
		"url_list", "host_list", "category_list", "value_list", "regex", "email", "username",
		"category", "uploaded_image_list", "upload", "group", "group_list", "tag_list", "color",
		"simple_list", "emoji_list", "html_deprecated", "tag_group_list", "file_size_restriction",
		"objects", "locale_enum", "topic", "datetime", "icon", "date"} {
		types[t] = true
	}
}
