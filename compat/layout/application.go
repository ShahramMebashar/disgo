// Derived from Discourse app/views/layouts/application.html.erb, app/helpers/application_helper.rb, app/controllers/application_controller.rb and lib/canonical_url.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

// Package layout renders Discourse's application layout: the HTML shell the
// Ember client boots from, with the anonymous preload, the CSP nonce and the
// noscript content a page supplies, and the no_ember layout error pages use.
package layout

import (
	"embed"
	"io"
	"net/http"
	"regexp"
	"strings"
	"text/template"

	"go.laravel.com/web"

	"app/compat/anoncache"
	"app/compat/request"
	"app/domain/i18n"
	"app/domain/settings"
)

//go:embed templates/*.html
var templateFiles embed.FS

// The templates are text/template: every value is escaped (esc) or built
// as markup by the helpers, as the ERB views do.
var applicationTemplate = template.Must(template.ParseFS(templateFiles, "templates/application.html"))

// Page is what an action hands the layout.
type Page struct {
	// Route is the X-Discourse-Route header (controller/action).
	Route string
	// Status is the HTTP status; 0 means 200.
	Status int
	// Title is content_for(:title); "" means SiteSetting.title.
	Title HTML
	// Description is @description_meta; nil means SiteSetting.site_description.
	Description *string
	// Canonical is @canonical_url; "" means default_canonical.
	Canonical string
	// Head is content_for(:head).
	Head HTML
	// Content is the action's own template, rendered inside <noscript>.
	Content HTML
	// Preload is what the action stored with store_preloaded, in order.
	Preload []PreloadEntry
	// BodyClasses is body_classes.
	BodyClasses string
	// Headers are extra response headers, in order.
	Headers [][2]string
	// MarkdownAlternate is markdown_alternate_url: the page's Markdown
	// version, linked from the head and the Link header; "" for none.
	MarkdownAlternate string
	// AfterBody is content_for(:after_body), which only the crawler layout
	// yields.
	AfterBody HTML
	// RenderEmpty marks check_xhr's RenderEmpty page: raised before
	// set_crawler_header, so it never says X-Discourse-Crawler-View.
	RenderEmpty bool
}

// Respond renders page in the application layout as an HTML response.
func Respond(r *web.Request, page Page) *web.Response {
	return RespondWith(r, func(*Shell) Page { return page })
}

// RespondWith renders the page build returns for the request's shell.
func RespondWith(r *web.Request, build func(sh *Shell) Page) *web.Response {
	sh, err := Load(r)
	if err != nil {
		return web.Fail(err)
	}
	return sh.Respond(build(sh))
}

// Respond renders page in the application layout as an HTML response.
func (sh *Shell) Respond(page Page) *web.Response {
	var b strings.Builder
	render := sh.Render
	if sh.crawlerLayout {
		render = sh.RenderCrawler
	}
	if err := render(&b, page); err != nil {
		return web.Fail(err)
	}
	status := page.Status
	if status == 0 {
		status = http.StatusOK
	}
	res := web.HTML(b.String()).WithStatus(status)
	for _, h := range sh.controllerHeaders(page.Route, !page.RenderEmpty) {
		res = res.WithHeader(h[0], h[1])
	}
	for _, h := range page.Headers {
		res = res.WithHeader(h[0], h[1])
	}
	if page.MarkdownAlternate != "" && status >= 200 && status < 300 { // add_markdown_discovery_header
		res = res.WithHeader("Link", "<"+page.MarkdownAlternate+`>; rel="alternate"; type="text/markdown"`)
	}
	if status == http.StatusOK {
		// RequestTracker: a successful anonymous HTML GET is a tracked view.
		res = res.WithHeader("X-Discourse-TrackView", "1")
	}
	return request.Finish(res, sh.Settings)
}

// HTML is markup built by a template or escaped with Escape; plain strings
// cannot be handed to the layout as markup by accident.
type HTML string

// Escape is ERB::Util.html_escape.
func Escape(s string) HTML { return HTML(esc(s)) }

// FancyTitle is Topic#fancy_title: the stored fancy title, or the escaped
// title when title_fancy_entities is off or none is stored (the
// typographer and its write-back are not ported).
func FancyTitle(s *settings.Settings, title string, fancy *string) string {
	if !s.Bool("title_fancy_entities") || fancy == nil {
		return esc(title)
	}
	return *fancy
}

// DefaultHeaders are Rails' default headers and the X-Discourse-Route of
// an action. route "" is a routing error, which Rails answers without
// X-Frame-Options or a route.
func DefaultHeaders(route string) [][2]string {
	var h [][2]string
	if route != "" {
		h = append(h, [2]string{"X-Frame-Options", "SAMEORIGIN"})
	}
	h = append(h,
		[2]string{"X-XSS-Protection", "0"},
		[2]string{"X-Content-Type-Options", "nosniff"},
		[2]string{"X-Permitted-Cross-Domain-Policies", "none"},
		[2]string{"Referrer-Policy", "strict-origin-when-cross-origin"})
	if route != "" {
		h = append(h, [2]string{"X-Discourse-Route", route})
	}
	return h
}

// NonceHeaders name the CSP nonce placeholder of a cacheable request, so
// the Injector fills it in a response that embeds a page (a JSON error's
// extras.html) too.
func (sh *Shell) NonceHeaders() [][2]string {
	if sh.noncePlaceholder {
		return [][2]string{{anoncache.NoncePlaceholderHeader, sh.Nonce}}
	}
	return nil
}

// ControllerHeaders are the headers an action sends with an HTML page
// (research §3): the default headers, X-Discourse-Crawler-View, the content
// negotiation Vary, no caching and the CSP with this request's nonce.
func (sh *Shell) ControllerHeaders(route string) [][2]string {
	return sh.controllerHeaders(route, true)
}

// controllerHeaders is ControllerHeaders; crawlerView false is a page
// raised before set_crawler_header ran. A routing error (route "") never
// reaches the controller's filters.
func (sh *Shell) controllerHeaders(route string, crawlerView bool) [][2]string {
	h := []([2]string){{anoncache.TrackViewPlaceholderHeader, sh.trackView}}
	if sh.noncePlaceholder {
		h = append(h, [2]string{anoncache.NoncePlaceholderHeader, sh.Nonce})
	}
	h = append(h, DefaultHeaders(route)...)
	if crawlerView && route != "" && sh.Crawler {
		h = append(h, [2]string{"X-Discourse-Crawler-View", "true"})
	}
	return append(h,
		[2]string{"Content-Type", "text/html; charset=utf-8"},
		[2]string{"Vary", request.Vary},
		[2]string{"Cross-Origin-Opener-Policy", "same-origin-allow-popups"},
		[2]string{"Cache-Control", "no-cache, no-store"},
		[2]string{"Content-Security-Policy", csp(sh.Nonce)})
}

// application is the template data of layouts/application.html.erb.
type application struct {
	Lang, HTMLClasses, Title, Description, Homepage, Nonce string
	ThemeID                                                string
	HeadPartial, Fragment, ImportMap, ExtraLocales         string
	ThemeTranslations, BrowserUpdate, BrowserDetect        string
	ModulePreloads, ManifestURL, Head, MarkdownAlternate   string
	SetupData, ConfigEnvironment, BodyClasses, Splash      string
	Stylesheets, Preload, Path, NoscriptHeader, Content    string
	NoscriptFooter, LoginForm, DiscourseScript             string
}

// Render writes page in the application layout.
func (sh *Shell) Render(w io.Writer, page Page) error {
	anon, err := sh.anonymousPreload()
	if err != nil {
		return err
	}
	locales, err := sh.extraLocales()
	if err != nil {
		return err
	}
	splash, err := sh.splash()
	if err != nil {
		return err
	}
	head, err := sh.headPartial(sh.canonical(page.Canonical), sh.req.URL.Path)
	if err != nil {
		return err
	}
	data := application{
		Lang: esc(sh.lang()), HTMLClasses: esc(sh.htmlClasses()), Title: sh.title(page.Title),
		Description: esc(sh.description(page.Description)), Homepage: esc(sh.homepage()), Nonce: sh.Nonce,
		ThemeID: sh.themeIDMeta(), HeadPartial: head, Fragment: sh.fragment(), ImportMap: sh.importMap(),
		ExtraLocales: locales, ThemeTranslations: sh.themeTranslations(),
		BrowserUpdate: esc(scriptAssetPath("js/browser-update")), BrowserDetect: sh.PreloadScript("js/browser-detect", false),
		ModulePreloads: sh.modulePreloads(), ManifestURL: "/manifest.webmanifest", Head: string(page.Head),
		MarkdownAlternate: markdownAlternateLink(page.MarkdownAlternate),
		SetupData:         sh.setupData(), ConfigEnvironment: configEnvironment(), BodyClasses: esc(page.BodyClasses),
		Splash: splash, Stylesheets: sh.stylesheets(), Preload: PreloadedJSON(page.Preload, anon),
		Path: esc(sh.req.URL.Path), NoscriptHeader: sh.noscriptHeader(), Content: escapeNoscript(string(page.Content)),
		NoscriptFooter: sh.noscriptFooter(), LoginForm: sh.loginForm(), DiscourseScript: sh.PreloadScript("discourse", true),
	}
	return applicationTemplate.Execute(w, data)
}

// markdownAlternateLink is markdown_alternate_link_tag.
func markdownAlternateLink(u string) string {
	if u == "" {
		return ""
	}
	return `<link rel="alternate" type="text/markdown" href="` + esc(u) + `">`
}

// lang is html_lang: the locale with "_" as "-".
func (sh *Shell) lang() string { return strings.ReplaceAll(sh.Locale, "_", "-") }

// htmlClasses is html_classes for an anonymous visitor: rtl, the text
// size and anon.
func (sh *Shell) htmlClasses() string {
	var list []string
	if rtl(sh.Locale) {
		list = append(list, "rtl")
	}
	return strings.Join(append(list, "text-size-"+sh.Settings.String("default_text_size"), "anon"), " ")
}

// rtl is Rtl#enabled?: the RTL locales.
func rtl(locale string) bool {
	switch locale {
	case "ar", "fa_IR", "he", "ug", "ur":
		return true
	}
	return false
}

// title is title_content.
func (sh *Shell) title(title HTML) string {
	if title != "" {
		return string(title)
	}
	return esc(sh.Settings.String("title"))
}

// description is description_content.
func (sh *Shell) description(d *string) string {
	if d != nil {
		return *d
	}
	return sh.Settings.String("site_description")
}

// themeIDMeta is theme_id: the resolved theme, blank without one.
func (sh *Shell) themeIDMeta() string {
	if sh.ThemeID == 0 {
		return ""
	}
	return itoa(sh.ThemeID)
}

// fragment is the enable_escaped_fragments meta.
func (sh *Shell) fragment() string {
	if !sh.Settings.Bool("enable_escaped_fragments") {
		return ""
	}
	return "\n      <meta name=\"fragment\" content=\"!\">\n"
}

// CanonicalURL is canonical_url or default_canonical: the base URL and the
// path, with ?page= when given.
func (sh *Shell) CanonicalURL(u string) string { return sh.canonical(u) }

func (sh *Shell) canonical(u string) string {
	if u != "" {
		return u
	}
	c := sh.BaseURL + sh.req.URL.Path
	if page := sh.req.URL.Query().Get("page"); page != "" {
		c += "?page=" + page
	}
	return c
}

// noscriptEndRe matches the end tag escape_noscript defuses.
var noscriptEndRe = regexp.MustCompile(`(?i)<(/\s*noscript)`)

// escapeNoscript is escape_noscript: a </noscript> inside the content
// would end the element early.
func escapeNoscript(s string) string { return noscriptEndRe.ReplaceAllString(s, "&lt;$1") }

// t is I18n.t in the site's locale.
func (sh *Shell) t(key string) string { return i18n.T(sh.Locale, key, nil) }
