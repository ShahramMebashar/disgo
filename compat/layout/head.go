// Derived from Discourse app/views/layouts/_head.html.erb, app/views/layouts/_plugin_js.html.erb, app/views/common/_discourse_stylesheet.html.erb and app/helpers/application_helper.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"strings"

	"app/buildinfo"
	"app/compat/assets"
	"app/compat/locales"
	"app/domain/emoji"
	"app/domain/i18n"
	"app/domain/rbjson"
)

// esc is ERB::Util.html_escape.
func esc(s string) string { return htmlEscaper.Replace(s) }

// EscapeString is ERB::Util.html_escape for markup built outside a template.
func EscapeString(s string) string { return esc(s) }

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// headPartial is layouts/_head.html.erb.
func (sh *Shell) headPartial(canonical, path string) (string, error) {
	s := sh.Settings
	var b strings.Builder
	b.WriteString(`<meta name="generator" content="Disgo ` + buildinfo.UpstreamVersion + " - " + buildinfo.ProjectURL +
		" version " + buildinfo.UpstreamCommit + "\">\n")
	if fav := s.Computed("site_favicon_url"); strings.TrimSpace(fav) != "" {
		b.WriteString(`<link rel="icon" type="` + iconType(fav) + `" href="` + esc(fav) + "\">\n")
	}
	if apple := s.Computed("site_apple_touch_icon_url"); strings.TrimSpace(apple) != "" {
		b.WriteString(`<link rel="apple-touch-icon" type="image/png" href="` + esc(sh.absolute(apple)) + "\">\n")
	}
	b.WriteString(sh.themeColorMetas())
	b.WriteString(sh.colorSchemeMeta())
	b.WriteString(`<meta name="viewport" content="width=device-width, initial-scale=1.0, minimum-scale=1.0, viewport-fit=cover">` + "\n")
	b.WriteString(`<link rel="canonical" href="` + esc(canonical) + "\" />\n")
	b.WriteString(sh.sitelinksSearch(path))
	b.WriteString("\n" + `<meta name="discourse-track-view-session-id" content="` + esc(sh.trackView) + "\">\n")
	if sh.Guardian.CanSearch() {
		b.WriteString(`  <link rel="search" type="application/opensearchdescription+xml" href="` + esc(sh.BaseURL) +
			`/opensearch.xml" title="` + esc(s.String("title")) + " Search\">\n")
	}
	return b.String(), nil
}

// iconType is MiniMime's content type for the favicon's file name.
func iconType(u string) string {
	switch strings.ToLower(path.Ext(strings.SplitN(u, "?", 2)[0])) {
	case ".ico":
		return "image/vnd.microsoft.icon"
	case ".svg":
		return "image/svg+xml"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	}
	return "image/png"
}

// absolute is UrlHelper.absolute without a CDN.
func (sh *Shell) absolute(u string) string {
	if len(u) > 1 && u[0] == '/' && u[1] != '/' {
		return sh.BaseURL + u
	}
	return u
}

// themeColorMetas is discourse_theme_color_meta_tags.
func (sh *Shell) themeColorMetas() string {
	if sh.darkID != -1 {
		return `<meta name="theme-color" media="` + sh.lightMedia() + `" content="#` + esc(sh.lightHex("header_background")) + "\">\n" +
			`<meta name="theme-color" media="` + sh.darkMedia() + `" content="#` + esc(sh.darkHex("header_background")) + "\">\n\n"
	}
	return `<meta name="theme-color" media="all" content="#` + esc(sh.lightHex("header_background")) + "\">\n\n"
}

// colorSchemeMeta is discourse_color_scheme_meta_tag.
func (sh *Shell) colorSchemeMeta() string {
	scheme := "light dark"
	if sh.darkID == -1 {
		scheme = "light"
		if sh.darkScheme() {
			scheme = "dark"
		}
	}
	return `<meta name="color-scheme" content="` + scheme + "\">\n\n"
}

// sitelinksSearch is render_sitelinks_search_tag: on the home page only
// (path is the path the action renders for; the exceptions app's is /404).
func (sh *Shell) sitelinksSearch(path string) string {
	if !sh.Guardian.CanSearch() || path != "/" {
		return ""
	}
	b, _ := rbjson.Encode(rbjson.Object{ // a static shape always encodes
		{Key: "@context", Val: "http://schema.org"}, {Key: "@type", Val: "WebSite"},
		{Key: "url", Val: sh.BaseURL}, {Key: "name", Val: sh.Settings.String("title")},
		{Key: "potentialAction", Val: rbjson.Object{
			{Key: "@type", Val: "SearchAction"}, {Key: "target", Val: sh.BaseURL + "/search?q={search_term_string}"},
			{Key: "query-input", Val: "required name=search_term_string"},
		}},
	}, false)
	return `<script type="application/ld+json">` + scriptSafeJSON(string(b)) + "</script>"
}

// importMap is layouts/_plugin_js without plugins: the import map of the
// core chunks (generate_import_map, JSON.pretty_generate).
func (sh *Shell) importMap() string {
	var b strings.Builder
	b.WriteString("  <script type=\"importmap\" nonce=\"" + sh.Nonce + "\">\n    {\n  \"imports\": {")
	for i, m := range sh.Assets.Ember.ImportMapOrdered() {
		real := assets.AssetPath(m[1])
		stable := strings.TrimSuffix(real, path.Base(real)) + path.Base(assets.AssetPath(m[0]))
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n    " + jsonString(stable) + ": " + jsonString(real))
	}
	b.WriteString("\n  }\n}\n  </script>\n")
	return b.String()
}

// jsonString is a JSON string as the json gem writes it (no HTML escaping).
func jsonString(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes
	return strings.TrimSuffix(b.String(), "\n")
}

// scriptURL is preload_script_url.
func (sh *Shell) scriptURL(u, entrypoint string, module bool) string {
	kind := "defer"
	if module {
		kind = `type="module"`
	}
	entry := ""
	if entrypoint != "" {
		entry = `data-discourse-entrypoint="` + entrypoint + `"`
	}
	return "<script " + kind + ` src="` + esc(u) + `" ` + entry + ` nonce="` + sh.Nonce + "\"></script>\n"
}

// PreloadScript is preload_script(name): the entrypoint's first chunk, or
// the propshaft-digested script.
func (sh *Shell) PreloadScript(name string, module bool) string {
	u := assets.ScriptPath(name)
	if chunks := sh.Assets.Ember.ScriptChunks(name); len(chunks) > 0 {
		u = assets.AssetPath(chunks[0])
	}
	return sh.scriptURL(u, name, module)
}

// extraLocales is the main and mf locale bundle scripts. The overrides
// bundle is only linked when client translation overrides exist (M7).
func (sh *Shell) extraLocales() (string, error) {
	var b strings.Builder
	for _, bundle := range []string{"main", "mf"} {
		u, err := locales.URL(bundle, sh.Locale, sh.Hostname)
		if err != nil {
			return "", err
		}
		b.WriteString("    " + sh.scriptURL(u, "", true) + "\n")
	}
	return b.String(), nil
}

// themeTranslations is theme_translations_lookup for the baseline theme:
// its compiled theme JavaScript (ADR 0008).
func (sh *Shell) themeTranslations() string {
	if sh.ThemeID == 0 {
		return ""
	}
	var b strings.Builder
	for _, d := range sh.Assets.ThemeJavascripts {
		b.WriteString(`      <script type="module" src="/theme-javascripts/` + d + ".js?__ws=" + esc(sh.Hostname) +
			`" data-theme-id="` + itoa(sh.ThemeID) + `" nonce="` + sh.Nonce + "\"></script>\n")
	}
	return b.String()
}

// modulePreloads is module_preloads_for("discourse").
func (sh *Shell) modulePreloads() string {
	chunks := sh.Assets.Ember.ScriptChunks("discourse")
	tags := make([]string, len(chunks))
	for i, c := range chunks {
		tags[i] = `<link rel="modulepreload" href="` + assets.AssetPath(c) + `" nonce="` + sh.Nonce + "\">\n"
	}
	return strings.Join(tags, "\n")
}

var colorDefinitionsRe = regexp.MustCompile(`^color_definitions_.*_(-?\d+)_(-?\d+)_[0-9a-f]{40}$`)

// colorSchemeStylesheet is the vendored color_definitions stylesheet of a
// palette (-1: the base palette) for the theme.
func (sh *Shell) colorSchemeStylesheet(schemeID int64) (string, bool) {
	for _, n := range sh.Assets.Stylesheets {
		if m := colorDefinitionsRe.FindStringSubmatch(n); m != nil && m[1] == itoa(schemeID) && m[2] == itoa(sh.ThemeID) {
			return n, true
		}
	}
	return "", false
}

func (sh *Shell) stylesheetHref(name string) string {
	return "/stylesheets/" + name + ".css?__ws=" + url.QueryEscape(sh.Hostname)
}

// stylesheets is common/_discourse_stylesheet for an anonymous visitor:
// the palette links, then common. The baseline theme has no theme CSS.
func (sh *Shell) stylesheets() string {
	var b strings.Builder
	light, okLight := sh.colorSchemeStylesheet(sh.lightID)
	dark, okDark := "", false
	if sh.darkID != -1 {
		dark, okDark = sh.colorSchemeStylesheet(sh.darkID)
	}
	switch {
	case okLight && okDark && dark != light:
		b.WriteString(schemeLink(sh.stylesheetHref(light), sh.lightMedia(), "light-scheme", sh.lightID))
		b.WriteString(schemeLink(sh.stylesheetHref(dark), sh.darkMedia(), "dark-scheme", sh.darkID))
	case okLight:
		b.WriteString(schemeLink(sh.stylesheetHref(light), "all", "light-scheme", sh.lightID))
	}
	b.WriteString("\n\n")
	if common, ok := sh.Assets.Stylesheet("common"); ok {
		b.WriteString(`<link href="` + sh.stylesheetHref(common) + `" media="all" rel="stylesheet" data-target="common"  />`)
	}
	b.WriteString("\n\n\n\n\n") // the staff, admin and plugin stylesheets
	if sh.ThemeID != 0 {
		b.WriteString("  \n  \n  \n") // the theme's common, mobile and desktop CSS: none in the baseline theme
	}
	b.WriteString("\n\n\n") // preview_component_style_tags, preview_font_style_tag
	return b.String()
}

// schemeLink is color_scheme_stylesheet_link_tag.
func schemeLink(href, media, class string, schemeID int64) string {
	data := ""
	if schemeID != -1 {
		data = ` data-scheme-id="` + itoa(schemeID) + `"`
	}
	return `<link href="` + esc(href) + `" media="` + media + `" rel="stylesheet" class="` + class + `"` + data + "/>"
}

// setupData is the data-discourse-setup meta (client_side_setup_data):
// tag.meta drops nil and false values (cdn, is_staff).
func (sh *Shell) setupData() string {
	scheme := "false"
	if sh.darkScheme() {
		scheme = "true"
	}
	attrs := [][2]string{
		{"base-url", sh.BaseURL}, {"base-uri", ""}, {"environment", "production"},
		{"letter-avatar-version", sh.Assets.LetterAvatarVersion}, {"service-worker-url", "service-worker.js"},
		{"default-locale", sh.Locale}, {"asset-version", sh.Assets.AssetVersion}, {"disable-custom-css", "false"},
		{"highlight-js-path", "/highlight-js/" + sh.Hostname + "/" + sh.Assets.HighlightJSVersion + ".js"},
		{"svg-sprite-path", "/svg-sprite/" + sh.Hostname + "/svg-" + itoa(sh.ThemeID) + "-" + sh.Assets.SVGSpriteVersion + ".js"},
		{"color-scheme-is-dark", scheme}, {"user-color-scheme-id", "-1"}, {"user-dark-scheme-id", "-1"},
	}
	var b strings.Builder
	b.WriteString(`<meta id="data-discourse-setup"`)
	for _, a := range attrs {
		b.WriteString(` data-` + a[0] + `="` + esc(a[1]) + `"`)
	}
	b.WriteString(">")
	return b.String()
}

// configEnvironment is discourse_config_environment, URL-encoded (ERB's u).
func configEnvironment() string {
	b, _ := rbjson.Encode(rbjson.Object{ // a static shape always encodes
		{Key: "modulePrefix", Val: "discourse"}, {Key: "environment", Val: "production"}, {Key: "rootURL", Val: ""},
		{Key: "locationType", Val: "history"},
		{Key: "EmberENV", Val: rbjson.Object{{Key: "FEATURES", Val: rbjson.Object{}}, {Key: "EXTEND_PROTOTYPES", Val: false}}},
		{Key: "APP", Val: rbjson.Object{{Key: "name", Val: "discourse"},
			{Key: "version", Val: buildinfo.UpstreamVersion + " " + buildinfo.UpstreamCommit}}},
	}, true)
	return urlEncode(string(b))
}

// urlEncode is ERB::Util.url_encode: everything but unreserved characters.
func urlEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteString("%" + strings.ToUpper(hexByte(c)))
	}
	return b.String()
}

func hexByte(c byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[c>>4], digits[c&15]})
}

// CrawlableMeta is crawlable_meta_data's options (application_helper.rb:328-410)
// the M1 pages pass.
type CrawlableMeta struct {
	Title, Description, URL, Image string
	ImageWidth, ImageHeight        int
	ImageType                      string
	// Breadcrumbs are the og:article:section entries (name, color).
	Breadcrumbs [][2]string
	Tags        []string
	// ReadTime and LikeCount add the twitter labels when both are positive.
	ReadTime, LikeCount int
	PublishedTime       string
	IgnoreCanonical     bool
	// Locale is the I18n locale of the twitter labels.
	Locale string
}

// CrawlableMeta renders the og: and twitter: meta tags. URL "" is the
// request's full path. Emoji shortcodes in the title and description become
// Unicode (gsub_emoji_to_unicode).
func (sh *Shell) CrawlableMeta(m CrawlableMeta) HTML {
	if m.URL == "" {
		m.URL = sh.BaseURL + sh.req.URL.RequestURI()
	}
	large := ""
	if strings.TrimSpace(m.Image) == "" {
		large = sh.absoluteImage(sh.Settings.Computed("site_x_summary_large_image_url"))
		m.Image = sh.Settings.Computed("site_opengraph_image_url")
	}
	image := sh.absoluteImage(m.Image)
	tag := func(attr, name, content string) string {
		return `<meta ` + attr + `="` + name + `" content="` + esc(content) + `" />`
	}
	out := []string{tag("property", "og:site_name", sh.Settings.String("title")), tag("property", "og:type", "website")}
	out = append(out, sh.twitterCard(tag, image, large)...)
	if image != "" {
		out = append(out, tag("property", "og:image", image))
		if m.ImageWidth > 0 && m.ImageHeight > 0 {
			out = append(out, tag("property", "og:image:width", itoa(int64(m.ImageWidth))),
				tag("property", "og:image:height", itoa(int64(m.ImageHeight))))
		}
		if m.ImageType != "" {
			out = append(out, tag("property", "og:image:type", m.ImageType))
		}
	}
	for _, p := range [][2]string{{"url", m.URL}, {"title", m.Title}, {"description", m.Description}} {
		if strings.TrimSpace(p[1]) != "" {
			content := p[1]
			if p[0] != "url" {
				content = emoji.GsubToUnicode(content, sh.Settings.String("emoji_deny_list"))
			}
			out = append(out, tag("property", "og:"+p[0], content), tag("name", "twitter:"+p[0], content))
		}
	}
	return HTML(strings.Join(append(out, m.article(tag)...), "\n"))
}

// article is crawlable_meta_data's breadcrumbs, tags, twitter labels,
// published time and ignore_canonical.
func (m CrawlableMeta) article(tag func(attr, name, content string) string) []string {
	var out []string
	for _, b := range m.Breadcrumbs {
		out = append(out, tag("property", "og:article:section", b[0]), tag("property", "og:article:section:color", b[1]))
	}
	for _, t := range m.Tags {
		out = append(out, tag("property", "og:article:tag", t))
	}
	if m.ReadTime > 0 && m.LikeCount > 0 {
		value := func(name, v string) string { return `<meta name="` + name + `" value="` + esc(v) + `" />` }
		count := func(n int) map[string]any { return map[string]any{"count": n} }
		out = append(out, value("twitter:label1", i18n.T(m.Locale, "reading_time", nil)),
			value("twitter:data1", i18n.T(m.Locale, "reading_time_minutes", count(m.ReadTime))),
			value("twitter:label2", i18n.T(m.Locale, "likes", nil)),
			value("twitter:data2", i18n.T(m.Locale, "likes_count", count(m.LikeCount))))
	}
	if m.PublishedTime != "" {
		out = append(out, tag("property", "article:published_time", m.PublishedTime))
	}
	if m.IgnoreCanonical {
		out = append(out, tag("property", "og:ignore_canonical", "true"))
	}
	return out
}

// ApplicationLogoURL is application_logo_url: the desktop logo's full URL;
// "" without one.
func (sh *Shell) ApplicationLogoURL() string {
	if logo, ok := sh.applicationLogo(); ok {
		return sh.fullURL(logo.URL)
	}
	return ""
}

// twitterCard is generate_twitter_card_metadata.
func (sh *Shell) twitterCard(tag func(attr, name, content string) string, image, large string) []string {
	img := large
	if strings.TrimSpace(img) == "" {
		img = image
	}
	if strings.HasSuffix(img, ".svg") { // X does not take SVGs
		img = sh.Settings.Computed("site_logo_url")
		if strings.HasSuffix(img, ".svg") {
			img = ""
		}
	}
	switch {
	case strings.TrimSpace(large) != "" && strings.TrimSpace(img) != "":
		return []string{tag("name", "twitter:card", "summary_large_image"), tag("name", "twitter:image", img)}
	case strings.TrimSpace(image) != "" && strings.TrimSpace(img) != "":
		return []string{tag("name", "twitter:card", "summary"), tag("name", "twitter:image", img)}
	}
	return []string{tag("name", "twitter:card", "summary")}
}

// absoluteImage is get_absolute_image_url.
func (sh *Shell) absoluteImage(link string) string {
	switch {
	case strings.HasPrefix(link, "//"):
		scheme, _, _ := strings.Cut(sh.BaseURL, ":")
		return scheme + ":" + link
	case strings.HasPrefix(link, "/uploads/"), strings.HasPrefix(link, "/images/"), strings.HasPrefix(link, "/user_avatar/"):
		return sh.BaseURL + link
	}
	return link
}

// scriptSafeJSON keeps JSON inside a <script> element: "</" becomes "<\/"
// and "<!--" becomes "\u003c!--", both the same JSON value. The reference
// writes MultiJson.dump raw and relies on its setting sanitizers; Disgo
// escapes, so a title with "</" differs in bytes but not in value.
func scriptSafeJSON(s string) string { return scriptEscaper.Replace(s) }

var scriptEscaper = strings.NewReplacer("</", `<\/`, "<!--", `\u003c!--`)
