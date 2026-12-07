// Derived from Discourse app/views/layouts/_noscript_header.html.erb, app/views/layouts/_noscript_footer.html.erb, app/views/layouts/application.html.erb and app/helpers/application_helper.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"strings"

	"app/compat/assets"
	compatsite "app/compat/site"
	store "app/store/site"
)

// scriptAssetPath is script_asset_path without a CDN.
func scriptAssetPath(logical string) string { return assets.ScriptPath(logical) }

// homepage is current_homepage for an anonymous visitor.
func (sh *Shell) homepage() string { return compatsite.AnonymousHomepage(sh.Settings) }

// noscriptHeader is layouts/_noscript_header: the crawler homepage adds
// the site description.
func (sh *Shell) noscriptHeader() string {
	b := "<header>\n  <a href=\"/\">" + esc(sh.Settings.String("title")) + "</a>\n"
	if sh.crawlerHomepage() {
		b += "    <p>" + esc(sh.Settings.String("site_description")) + "</p>\n"
	}
	return b + "</header>\n"
}

// itemIndent is the indentation of the footer's list items.
const itemIndent = "      "

// navItem is one crawler-nav entry of the noscript footer.
func navItem(indent, href, label string) string {
	return indent + "<li itemscope itemtype='http://schema.org/SiteNavigationElement'>\n" +
		indent + "  <span itemprop='name'>\n" +
		indent + "    <a href='" + href + "' itemprop=\"url\">" + label + " </a>\n" +
		indent + "  </span>\n" +
		indent + "</li>\n"
}

// noscriptFooter is layouts/_noscript_footer.
func (sh *Shell) noscriptFooter() string {
	var b strings.Builder
	b.WriteString("<footer class=\"container wrap\">\n  <nav class='crawler-nav'>\n    <ul>\n")
	b.WriteString(navItem(itemIndent, "/", esc(sh.t("home_title"))))
	b.WriteString(navItem(itemIndent, "/categories", esc(sh.t("js.filters.categories.title"))))
	b.WriteString("      \n") // server_plugin_outlet "noscript_footer_nav"
	b.WriteString(navItem(itemIndent, "/guidelines", esc(sh.t("guidelines_topic.guidelines_title"))))
	if u := sh.policyURL("tos_url", "tos_topic_id", "/tos"); u != "" {
		b.WriteString(navItem(itemIndent+"  ", esc(u), esc(sh.t("tos_topic.title"))))
	}
	if u := sh.policyURL("privacy_policy_url", "privacy_topic_id", "/privacy"); u != "" {
		b.WriteString(navItem(itemIndent+"  ", esc(u), esc(sh.t("privacy_topic.title"))))
	}
	b.WriteString("    </ul>\n  </nav>\n  <p class='powered-by-link'>" + sh.t("powered_by_html") + "</p>\n</footer>")
	return b.String()
}

// policyURL is tos_url / privacy_policy_url: the URL setting, else the
// policy page when its topic exists.
func (sh *Shell) policyURL(urlSetting, topicSetting, path string) string {
	if u := strings.TrimSpace(sh.Settings.String(urlSetting)); u != "" {
		return u
	}
	if id := sh.Settings.Int(topicSetting); id > 0 {
		if ok, err := store.TopicExists(sh.ctx, id); err == nil && ok {
			return path
		}
	}
	return ""
}

// loginForm is the hidden login form the layout renders for anonymous
// visitors (password managers fill it).
func (sh *Shell) loginForm() string {
	return "      <form id='hidden-login-form' method=\"post\" action=\"/login\" style=\"display: none;\">\n" +
		"        <input name=\"username\" type=\"text\"     id=\"signin_username\">\n" +
		"        <input name=\"password\" type=\"password\" id=\"signin_password\">\n" +
		"        <input name=\"redirect\" type=\"hidden\">\n" +
		"        <input type=\"submit\" id=\"signin-button\" value=\"" + esc(sh.t("log_in")) + "\">\n" +
		"      </form>\n\n"
}
