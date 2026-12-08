package settings

import (
	"slices"
	"sort"
	"strings"

	"app/domain/rbconv"
)

// ClientJSON is SiteSetting.client_settings_json, the siteSettings preload
// (lib/site_setting_extension.rb:329-372): default_locale, then every client
// setting in load order. Themeable settings are left to ThemeOverridesJSON.
func ClientJSON(defs []Def, v Values, uploads UploadURLs) ([]byte, error) {
	s := New(defs, v, uploads)
	obj := object{{Key: "default_locale", Val: s.locale()}}
	for i := range defs {
		d := &defs[i]
		if !d.Client || d.Themeable {
			continue
		}
		obj.Set(d.Name, s.clientValue(d))
	}
	return encode(obj, false)
}

// clientValue is one entry of client_settings_hash_uncached.
func (s *Settings) clientValue(d *Def) any {
	if d.Computed {
		return s.computed(d.Name)
	}
	v := s.Value(d.Name)
	switch d.Type {
	case TypeUpload:
		if u, ok := s.upload(v); ok {
			return u.URL
		}
		return ""
	case TypeUploadedImageList:
		var urls []string
		for _, id := range rbconv.Split(rubyString(v)) {
			if u, ok := s.upload(id); ok {
				urls = append(urls, u.URL)
			}
		}
		if len(urls) == 0 {
			return []any{}
		}
		// Upload.where(id: ids) has no ORDER BY; Disgo keeps the stored order.
		return strings.Join(urls, "|")
	}
	return v
}

// upload is the upload getter: Upload.find_by(id: value.to_i), none for id 0
// (Upload::SEEDED_ID_THRESHOLD).
func (s *Settings) upload(v any) (Upload, bool) {
	var id int64
	switch v := v.(type) {
	case int64:
		id = v
	default:
		id = rbconv.ToI(rubyString(v))
	}
	if id == 0 || s.uploads == nil {
		return Upload{}, false
	}
	return s.uploads.Upload(id)
}

// ThemeOverridesJSON is SiteSetting.theme_site_settings_json(theme_id), the
// themeSiteSettingOverrides preload: every themeable setting, sorted, with the
// theme's stored value or the default. site resolves defaults that depend on
// upcoming changes; theme nil (no theme, e.g. safe mode) yields the defaults map.
func ThemeOverridesJSON(defs []Def, site Values, theme Values) ([]byte, error) {
	s := New(defs, site, nil)
	var names []string
	for name, d := range s.byName {
		if d.Themeable {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	obj := make(object, 0, len(names))
	for _, n := range names {
		d := s.byName[n]
		var v any
		if raw, ok := getOK(theme, n); ok {
			v = castDB(d, raw)
		} else {
			v = s.defaultValue(d)
		}
		obj = append(obj, member{Key: n, Val: v})
	}
	return encode(obj, false)
}

func getOK(v Values, name string) (string, bool) {
	if v == nil {
		return "", false
	}
	return v.Get(name)
}

// localeValue is one LocaleSiteSetting.values entry.
type localeValue struct{ value, nativeName string }

func (l localeValue) object() object {
	var native any
	if l.nativeName != "" {
		native = l.nativeName
	}
	return object{{Key: "native_name", Val: native}, {Key: "value", Val: l.value}, {Key: "name", Val: "languages." + l.value + ".name"}}
}

// UploadOf is the upload an upload setting points at (SiteSetting.<name>).
func (s *Settings) UploadOf(name string) (Upload, bool) {
	return s.upload(s.Value(name))
}

// UploadURL is the URL of the upload an upload setting points at (SiteSetting.<name>.url).
func (s *Settings) UploadURL(name string) (string, bool) {
	u, ok := s.upload(s.Value(name))
	return u.URL, ok
}

// Computed is a computed string setting (site_logo_url, site_favicon_url, ...): "" for others.
func (s *Settings) Computed(name string) string {
	v, _ := s.computed(name).(string)
	return v
}

// computed serves the client settings app/models/site_setting.rb defines as methods.
func (s *Settings) computed(name string) any {
	switch name {
	case "available_locales":
		all := make([]any, len(localeValues))
		for i, l := range localeValues {
			all[i] = l.object()
		}
		b, _ := encode(all, true) // LocaleSiteSetting.values.to_json; locale objects always encode
		return string(b)
	case "available_content_localization_locales":
		return s.contentLocalizationLocales()
	case "require_invite_code":
		return strings.TrimSpace(s.String("invite_code")) != ""
	case "site_logo_dimensions":
		return s.logoDimensions()
	}
	if setting, ok := strings.CutPrefix(name, "site_"); ok {
		return s.iconURL(strings.TrimSuffix(setting, "_url"))
	}
	return nil
}

func (s *Settings) contentLocalizationLocales() any {
	out := []any{}
	if !s.Bool("content_localization_enabled") {
		return out
	}
	locales := rbconv.Split(s.String("content_localization_supported_locales"))
	if l := s.locale(); !slices.Contains(locales, l) {
		locales = append(locales, l)
	}
	for _, l := range localeValues {
		if slices.Contains(locales, l.value) {
			out = append(out, l.object())
		}
	}
	return out
}

// logoDimensions is SiteSetting.site_logo_dimensions.
func (s *Settings) logoDimensions() object {
	obj := object{}
	for _, name := range []string{"logo", "logo_dark", "logo_small", "logo_small_dark", "mobile_logo", "mobile_logo_dark"} {
		u, ok := s.upload(s.Value(name))
		if ok && u.Width > 0 && u.Height > 0 {
			obj.Set(s.uploads.FullURL(u.URL), object{{Key: "width", Val: u.Width}, {Key: "height", Val: u.Height}})
		}
	}
	return obj
}

// icon is a SiteIconManager::ICONS entry.
type icon struct {
	width, height  int
	settings       []string
	fallback       bool // fallback_to_sketch
	resizeRequired bool
}

const sketchLogoID = -6 // SiteIconManager::SKETCH_LOGO_ID

var icons = map[string]icon{
	"digest_logo":      {settings: []string{"digest_logo", "logo"}},
	"mobile_logo":      {settings: []string{"mobile_logo", "logo"}},
	"mobile_logo_dark": {settings: []string{"mobile_logo_dark", "logo_dark"}},
	"large_icon":       {settings: []string{"large_icon", "logo_small"}, fallback: true},
	"manifest_icon":    {512, 512, []string{"manifest_icon", "large_icon", "logo_small"}, true, true},
	"favicon":          {32, 32, []string{"favicon", "large_icon", "logo_small"}, true, false},
	"apple_touch_icon": {180, 180, []string{"apple_touch_icon", "large_icon", "logo_small"}, true, false},
	"opengraph_image":  {settings: []string{"opengraph_image", "large_icon", "logo_small", "logo"}, fallback: true},
}

// iconURL is SiteSetting.site_<name>_url: SiteIconManager.<name>_url when it
// manages the icon, else the setting's upload, as a full CDN URL.
func (s *Settings) iconURL(name string) string {
	info, managed := icons[name]
	if !managed {
		if u, ok := s.upload(s.Value(name)); ok {
			return s.uploads.FullURL(u.URL)
		}
		return ""
	}
	id, u, ok := s.resolveIcon(info)
	if !ok {
		return ""
	}
	if info.width > 0 && info.height > 0 {
		if url, found := s.uploads.Optimized(id, info.width, info.height); found {
			return s.uploads.FullURL(url)
		}
		if info.resizeRequired {
			return ""
		}
	}
	return s.uploads.FullURL(u.URL)
}

// resolveIcon is SiteIconManager.resolve_original.
func (s *Settings) resolveIcon(info icon) (int64, Upload, bool) {
	for _, name := range info.settings {
		v := s.Value(name)
		if u, ok := s.upload(v); ok {
			return rbconv.ToI(rubyString(v)), u, true
		}
	}
	if info.fallback && s.uploads != nil {
		if u, ok := s.uploads.Upload(sketchLogoID); ok {
			return sketchLogoID, u, true
		}
	}
	return 0, Upload{}, false
}
