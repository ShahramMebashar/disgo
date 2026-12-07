// Derived from Discourse app/views/layouts/no_ember.html.erb, app/views/application/_header.html.erb and app/helpers/application_helper.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"io"
	"strconv"
	"text/template"

	"app/compat/assets"
	"app/domain/settings"
	store "app/store/site"
)

var noEmberTemplate = template.Must(template.ParseFS(templateFiles, "templates/no_ember.html"))

// NoEmberPage is what an error page hands the no_ember layout.
type NoEmberPage struct {
	// Title is content_for(:title).
	Title HTML
	// Canonical is @canonical_url; "" means default_canonical.
	Canonical string
	// Head is content_for(:no_ember_head).
	Head HTML
	// Content is the page's template.
	Content HTML
	// Path is the path the page renders for ("" is the request's): the
	// exceptions app renders routing errors at /404.
	Path string
	// BodyClass is @custom_body_class.
	BodyClass string
	// ContainerClass is @container_class; "" means "wrap".
	ContainerClass string
	// MarkdownAlternate is markdown_alternate_url ("" for none).
	MarkdownAlternate string
}

type noEmber struct {
	Lang, Title, HeadPartial, Stylesheets, Head, PageView string
	BodyClass, Header, ContainerClass, Content            string
	MarkdownAlternate                                     string
}

// RenderNoEmber writes page in the no_ember layout.
func (sh *Shell) RenderNoEmber(w io.Writer, page NoEmberPage) error {
	path := page.Path
	if path == "" {
		path = sh.req.URL.Path
	}
	head, err := sh.headPartial(sh.canonical(page.Canonical), path)
	if err != nil {
		return err
	}
	container := page.ContainerClass
	if container == "" {
		container = "wrap"
	}
	title := string(page.Title)
	if title == "" {
		title = esc(sh.Settings.String("title"))
	}
	return noEmberTemplate.Execute(w, noEmber{
		Lang: esc(sh.lang()), Title: title, HeadPartial: head, Stylesheets: sh.stylesheets(), Head: string(page.Head),
		PageView: sh.PreloadScript("js/pageview", false), BodyClass: esc(page.BodyClass), Header: sh.header(),
		ContainerClass: esc(container), Content: string(page.Content), MarkdownAlternate: markdownAlternateLink(page.MarkdownAlternate),
	})
}

// header is application/_header for an anonymous visitor: the logo (or
// the title) and the sign up and log in buttons. The mobile logos are not
// modelled.
func (sh *Shell) header() string {
	s := sh.Settings
	b := "\n  <header class=\"d-header\">\n    <div class=\"wrap\">\n      <div class=\"contents clearfix\">\n" +
		"        <div class=\"title\">\n          <a href=\"/\">\n"
	if logo, ok := sh.applicationLogo(); ok {
		b += "              <picture>\n"
		if dark, ok := sh.applicationLogoDark(); ok {
			b += "                  <source srcset=\"" + esc(sh.fullURL(dark.URL)) + "\" media=\"" + sh.darkMedia() +
				"\" width=\"" + strconv.Itoa(dark.Width) + "\" height=\"" + strconv.Itoa(dark.Height) + "\" />\n"
		}
		b += "                <img src=\"" + esc(sh.fullURL(logo.URL)) + "\" alt=\"" + esc(s.String("title")) +
			"\" id=\"site-logo\" width=\"" + strconv.Itoa(logo.Width) + "\" height=\"" + strconv.Itoa(logo.Height) + "\" />\n" +
			"              </picture>\n"
	} else {
		b += "              <h2 id='site-text-logo'>" + esc(s.String("title")) + "</h2>\n"
	}
	b += "          </a>\n        </div>\n        <div class=\"panel clearfix\">\n" +
		"            <span class='header-buttons'>\n              <span class='auth-buttons'>\n"
	if sh.canSignUp() {
		b += "                  <a href=\"/signup\" class='btn btn-text btn-primary btn-small sign-up-button'>" + esc(sh.t("sign_up")) + "</a>\n"
	}
	b += "                <a href=\"/login\" class='btn btn-icon-text btn-primary btn-small login-button'>" +
		assets.RawSVG("user") + esc(sh.t("log_in")) + "</a>\n" +
		"              </span>\n            </span>\n        </div>\n      </div>\n    </div>\n  </header>\n"
	return b
}

// applicationLogo is application_logo on a desktop: logo_dark for a dark
// default palette, else logo.
func (sh *Shell) applicationLogo() (logo settings.Upload, ok bool) {
	if sh.darkScheme() {
		if u, ok := sh.Settings.UploadOf("logo_dark"); ok {
			return u, true
		}
	}
	return sh.Settings.UploadOf("logo")
}

// applicationLogoDark is application_logo_dark: logo_dark when the theme
// has a dark palette and it differs from the logo.
func (sh *Shell) applicationLogoDark() (settings.Upload, bool) {
	if sh.darkID == -1 {
		return settings.Upload{}, false
	}
	dark, ok := sh.Settings.UploadOf("logo_dark")
	if !ok {
		return dark, false
	}
	if logo, ok := sh.applicationLogo(); ok && sh.fullURL(logo.URL) == sh.fullURL(dark.URL) {
		return dark, false
	}
	return dark, true
}

// canSignUp is can_sign_up?.
func (sh *Shell) canSignUp() bool {
	s := sh.Settings
	readOnly, _, err := store.ReadOnly(sh.ctx)
	if err != nil {
		readOnly = false // a Redis failure is not a reason to hide sign up
	}
	return !readOnly && s.Bool("allow_new_registrations") && !s.Bool("invite_only") && !s.Bool("enable_discourse_connect")
}
