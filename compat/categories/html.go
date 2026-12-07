// Derived from Discourse app/controllers/categories_controller.rb (index's HTML branch, preload_topic_list), app/views/categories/index.html.erb and lib/markdown_endpoint/controller_support.rb (markdown_alternate_path) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package categories

import (
	"strconv"
	"strings"

	"go.laravel.com/web"

	compatcategory "app/compat/category"
	"app/compat/layout"
	"app/compat/list"
	compatsite "app/compat/site"
	"app/domain/categorylist"
	"app/domain/i18n"
	"app/domain/rbjson"
)

// respondHTML is index's HTML branch: categories/index.html.erb in the
// crawler layout, else in the application layout's noscript with the
// categories_list preload (and the page style's topic_list).
func (h *handler) respondHTML(l *categorylist.List) *web.Response {
	sh, err := layout.Load(h.r)
	if err != nil {
		return web.Fail(err)
	}
	page := layout.Page{
		Route: h.route, Title: h.title(sh), Content: h.content(sh, l),
		Head: sh.CrawlableMeta(layout.CrawlableMeta{Title: sh.Settings.String("title"),
			Description: sh.Settings.String("site_description")}) + "\n",
		MarkdownAlternate: h.markdownAlternate(sh.BaseURL),
	}
	if !sh.CrawlerLayout() {
		var res *web.Response
		if page.Preload, res = h.preload(l, sh.Crawler); res != nil {
			return res
		}
	}
	return sh.Respond(page)
}

// preload is the categories_list preload and preload_topic_list's
// topic_list, which a crawler (use_crawler_layout?) skips.
func (h *handler) preload(l *categorylist.List, crawler bool) ([]layout.PreloadEntry, *web.Response) {
	z, err := h.serializer(l)
	if err != nil {
		return nil, web.Fail(err)
	}
	body, err := rbjson.Encode(rbjson.Object{{Key: "category_list", Val: z.categoryList(l)}}, false)
	if err != nil {
		return nil, web.Fail(err)
	}
	preload := []layout.PreloadEntry{{Key: "categories_list", JSON: string(body)}}
	if crawler {
		return preload, nil
	}
	t, res := h.topicList(h.s.String("desktop_category_page_style"))
	if res != nil || t == nil || t.Empty() {
		return preload, res
	}
	js, err := t.JSON()
	if err != nil {
		return nil, web.Fail(err)
	}
	return append(preload, layout.PreloadEntry{Key: "topic_list", JSON: string(js)}), nil
}

// title is index's @title.
func (h *handler) title(sh *layout.Shell) layout.HTML {
	site := sh.Settings.String("title")
	if compatsite.AnonymousHomepage(sh.Settings) != "categories" {
		return layout.Escape(i18n.T(sh.Locale, "js.filters.categories.title", nil) + " - " + site)
	}
	if short := sh.Settings.String("short_site_description"); strings.TrimSpace(short) != "" {
		return layout.Escape(site + " - " + short)
	}
	return ""
}

// markdownAlternate is markdown_alternate_url: categories#index has a
// Markdown version at /categories only.
func (h *handler) markdownAlternate(base string) string {
	if !h.s.Bool("enable_markdown_endpoints") || strings.TrimSuffix(h.r.URL.Path, ".md") != "/categories" {
		return ""
	}
	u := base + "/categories.md"
	if qs := list.MarkdownQuery(h.r.URL.Query()); qs != "" {
		u += "?" + qs
	}
	return u
}

// content is categories/index.html.erb. Descriptions are cooked HTML
// (description&.html_safe); the layout's escape_noscript defuses a
// closing noscript tag in them.
func (h *handler) content(sh *layout.Shell, l *categorylist.List) layout.HTML {
	e := func(s string) string { return string(layout.Escape(s)) }
	t := func(k string) string { return e(i18n.T(sh.Locale, k, nil)) }
	topics := t("js.topic.list")
	var b strings.Builder
	w := func(lines ...string) {
		for _, line := range lines {
			b.WriteString(line + "\n")
		}
	}
	w("<div itemscope itemtype='http://schema.org/ItemList'>",
		"<meta itemprop='itemListOrder' content='http://schema.org/ItemListOrderDescending'>",
		"<table class='category-list'>", "<thead>", "<tr>", "<th class='category'>"+t("js.categories.category")+"</th>",
		"<th class='topics'>"+topics+"</th>", "</tr>", "</thead>", "<tbody>")
	for i, it := range l.Categories {
		c := it.Category
		url := e(compatcategory.URL(c, h.cats.Map))
		desc := ""
		if c.Description != nil {
			desc = *c.Description
		}
		w("<tr>", "<td class='category' style='border-color: #"+e(c.Color)+";'>",
			"<div itemprop='itemListElement' itemscope itemtype='http://schema.org/ListItem'>",
			"<meta itemprop='position' content='"+strconv.Itoa(i)+"'>", "<meta itemprop='url' content='"+url+"'>",
			"<h3>", "<a href='"+url+"'>", "<span itemprop='name'>"+e(c.Name)+"</span>", "</a>", "</h3>",
			"<div itemprop='description'>"+desc+"</div>")
		if len(it.SubcategoryList) > 0 {
			w("<div class='subcategories'>")
			for _, sc := range it.SubcategoryList {
				w("<a href='" + e(compatcategory.URL(sc.Category, h.cats.Map)) + "'>" + e(sc.Category.Name) + "</a>&nbsp;")
			}
			w("</div>")
		}
		n := strconv.Itoa(c.TopicCount)
		w("</div>", "</td>", "<td class='topics'>", "<div title='"+n+" "+topics+"'>"+n+"</div>", "</td>", "</tr>")
	}
	w("</tbody>", "</table>", "</div>")
	return layout.HTML(b.String())
}
