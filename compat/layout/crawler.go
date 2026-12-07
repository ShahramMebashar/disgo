// Derived from Discourse app/views/layouts/crawler.html.erb, app/controllers/application_controller.rb (set_crawler_header) and app/helpers/application_helper.rb (is_crawler_homepage?) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package layout

import (
	"io"
	"text/template"

	"app/compat/request"
	"app/domain/crawler"
)

var crawlerTemplate = template.Must(template.ParseFS(templateFiles, "templates/crawler.html"))

type crawlerData struct {
	Lang, Title, Description, HeadPartial, Stylesheets string
	Head, MarkdownAlternate, NoscriptHeader, Content   string
	NoscriptFooter, BrowserUpdate, AfterBody           string
}

// RenderCrawler writes page in the crawler layout: no Ember and no
// preload, the action's template in the main outlet.
func (sh *Shell) RenderCrawler(w io.Writer, page Page) error {
	head, err := sh.headPartial(sh.canonical(page.Canonical), sh.req.URL.Path)
	if err != nil {
		return err
	}
	update := ""
	if crawler.ShowBrowserUpdate(sh.Settings, sh.req.UserAgent()) {
		update = sh.t("js.browser_update") // .html_safe
	}
	return crawlerTemplate.Execute(w, crawlerData{
		Lang: esc(sh.lang()), Title: sh.title(page.Title), Description: esc(sh.description(page.Description)),
		HeadPartial: head, Stylesheets: sh.stylesheets(), Head: string(page.Head),
		MarkdownAlternate: markdownAlternateLink(page.MarkdownAlternate), NoscriptHeader: sh.noscriptHeader(),
		Content: string(page.Content), NoscriptFooter: sh.noscriptFooter(), BrowserUpdate: update,
		AfterBody: string(page.AfterBody),
	})
}

// crawlerHomepage is is_crawler_homepage?.
func (sh *Shell) crawlerHomepage() bool { return sh.Crawler && sh.req.URL.Path == "/" }

// CrawlerLayout is set_layout == "crawler": the page has no preload.
func (sh *Shell) CrawlerLayout() bool { return sh.crawlerLayout }

// WithRouteParam adds a parameter the route's defaults carry (the print
// route's print) to what use_crawler_layout? sees.
func (sh *Shell) WithRouteParam(key string) {
	sh.Crawler = request.Crawler(sh.req, sh.Settings, key)
	sh.crawlerLayout = request.CrawlerLayout(sh.req, sh.Crawler)
}
