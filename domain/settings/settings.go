// Package settings is Discourse's site settings: the definitions generated
// from config/site_settings.yml and every bundled plugin's
// config/settings.yml (zz_generated.go, by cmd/gensettings), value resolution
// over DB overrides (lib/site_setting_extension.rb), and the client preloads
// siteSettings, themeSiteSettingOverrides and upcomingChanges.
//
// Derived from Discourse (GPLv2): lib/site_setting_extension.rb,
// lib/site_settings/{type_supervisor,defaults_provider}.rb,
// lib/upcoming_changes.rb, app/models/site_setting.rb, lib/site_icon_manager.rb.
package settings

// Type is a SiteSettings::TypeSupervisor type.
type Type string

// The setting types, as SiteSettings::TypeSupervisor names them.
const (
	TypeString              Type = "string"
	TypeTime                Type = "time"
	TypeInteger             Type = "integer"
	TypeFloat               Type = "float"
	TypeBool                Type = "bool"
	TypeNull                Type = "null"
	TypeEnum                Type = "enum"
	TypeList                Type = "list"
	TypeURLList             Type = "url_list"
	TypeHostList            Type = "host_list"
	TypeCategoryList        Type = "category_list"
	TypeValueList           Type = "value_list"
	TypeRegex               Type = "regex"
	TypeEmail               Type = "email"
	TypeUsername            Type = "username"
	TypeCategory            Type = "category"
	TypeUploadedImageList   Type = "uploaded_image_list"
	TypeUpload              Type = "upload"
	TypeGroup               Type = "group"
	TypeGroupList           Type = "group_list"
	TypeTagList             Type = "tag_list"
	TypeColor               Type = "color"
	TypeSimpleList          Type = "simple_list"
	TypeEmojiList           Type = "emoji_list"
	TypeHTMLDeprecated      Type = "html_deprecated"
	TypeTagGroupList        Type = "tag_group_list"
	TypeFileSizeRestriction Type = "file_size_restriction"
	TypeObjects             Type = "objects"
	TypeLocaleEnum          Type = "locale_enum"
	TypeTopic               Type = "topic"
	TypeDatetime            Type = "datetime"
	TypeIcon                Type = "icon"
	TypeDate                Type = "date"
)

// DataTypes maps each Type to its site_settings.data_type column value.
var DataTypes = map[Type]int{
	TypeString: 1, TypeTime: 2, TypeInteger: 3, TypeFloat: 4, TypeBool: 5, TypeNull: 6,
	TypeEnum: 7, TypeList: 8, TypeURLList: 9, TypeHostList: 10, TypeCategoryList: 11,
	TypeValueList: 12, TypeRegex: 13, TypeEmail: 14, TypeUsername: 15, TypeCategory: 16,
	TypeUploadedImageList: 17, TypeUpload: 18, TypeGroup: 19, TypeGroupList: 20,
	TypeTagList: 21, TypeColor: 22, TypeSimpleList: 23, TypeEmojiList: 24,
	TypeHTMLDeprecated: 25, TypeTagGroupList: 26, TypeFileSizeRestriction: 27,
	TypeObjects: 28, TypeLocaleEnum: 29, TypeTopic: 30, TypeDatetime: 31, TypeIcon: 32,
	TypeDate: 33,
}

// Kind is the Ruby class a YAML default loads as. Defaults are served as
// loaded, uncast, so `default: 1` on a float setting is still the Integer 1.
type Kind uint8

// The default kinds.
const (
	KindString Kind = iota
	KindInt
	KindFloat
	KindBool
	KindJSON // a YAML sequence or mapping, kept as JSON text
)

// Def is one site setting definition, in load order.
type Def struct {
	Name           string
	Type           Type
	Default        string
	DefaultKind    Kind
	LocaleDefaults map[string]string // locale -> default, same Kind as Default
	Client         bool
	Hidden         bool
	Secret         bool
	Themeable      bool
	ListType       string
	Choices        []string // literal YAML choices only; Ruby expressions are not evaluated
	Enum           string   // enum class name
	Mandatory      string   // mandatory_values, merged into the value on read
	DependsOn      []string
	DependsValues  map[string][]string // depends_on_values
	Override       *DefaultOverride    // upcoming_change_default_override
	Upcoming       *Upcoming
	Plugin         string // plugin directory name, "" for core
	// Computed marks client settings that app/models/site_setting.rb appends
	// to client_settings and computes at runtime (available_locales,
	// site_logo_url, ...); they have no YAML definition.
	Computed bool
}

// Upcoming is a setting's upcoming_change metadata.
type Upcoming struct {
	Status                string
	Impact                string
	GroupSetting          string
	AllowEnabledFor       []string
	RequiresPluginEnabled bool
	// BodyClass marks changes that add a uc-NAME class to <body> (UpcomingChanges.including_css).
	BodyClass bool
}

// DefaultOverride replaces a setting's default while an upcoming change is enabled.
type DefaultOverride struct {
	Change     string
	NewDefault string
	Kind       Kind
}

// Values is the DB override source (site_settings rows, or a theme's
// theme_site_settings rows): the raw stored string by setting name.
type Values interface {
	Get(name string) (raw string, ok bool)
}

// MapValues is an in-memory Values.
type MapValues map[string]string

// Get implements Values.
func (m MapValues) Get(name string) (string, bool) {
	v, ok := m[name]
	return v, ok
}

// Upload is the part of an uploads row settings need.
type Upload struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// UploadURLs resolves upload ids held by upload settings, plus what the
// computed icon and logo settings need (dimensions, optimized images,
// absolute URLs).
type UploadURLs interface {
	Upload(id int64) (Upload, bool)
	// Optimized is the URL of the upload's optimized image of that size.
	Optimized(id int64, width, height int) (string, bool)
	// FullURL is GlobalPath#full_cdn_url: the absolute (CDN) URL of an upload URL.
	FullURL(url string) string
}

// Known differences from the reference, none reachable with bundled plugins
// and the M1 deployment:
//   - plugins are always configurable? (true for every bundled plugin);
//   - GlobalSetting shadowing through DISCOURSE_* env vars is not modelled
//     (cmd/gensettings refuses settings shadowed by a global default);
//   - uploaded_image_list keeps the stored id order where Ruby's
//     Upload.where(id:) has no ORDER BY;
//   - client objects settings (upload hydration) do not exist, and the
//     generator refuses them;
//   - a theme id missing from ThemeSiteSetting.generate_theme_map (a component)
//     serializes as null in Ruby; callers pass theme nil only for "no theme".
