// Derived from Discourse lib/topic_list_responder.rb, app/views/list/list.erb, app/controllers/list_controller.rb (titles, descriptions, rss), lib/markdown_endpoint/controller_support.rb (markdown_alternate_path) and app/models/topic_poster.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/layout"
	"app/compat/request"
	compatsite "app/compat/site"
	"app/domain/i18n"
	"app/domain/topicquery"
	"app/domain/user"
	"app/services"
)

func (h *handler) jsonContext() *listContext {
	base := strings.TrimSuffix(services.From(h.r.Context()).BaseURL, "/")
	host := strings.TrimSpace(h.s.String("force_hostname"))
	if host == "" {
		host = request.HostOf(base)
	}
	return &listContext{s: h.s, avatar: user.Context{Settings: h.s, Hostname: host}, baseURL: base,
		locale: h.s.String("default_locale")}
}

// respondJSON is render_serialized(list, TopicListSerializer).
func (h *handler) respondJSON(l *topicList) (*web.Response, error) {
	body, err := l.JSON(h.jsonContext())
	if err != nil {
		return nil, err
	}
	res := web.Text(string(body))
	for _, hd := range layout.DefaultHeaders(h.a.route()) {
		res = res.WithHeader(hd[0], hd[1])
	}
	res = res.WithHeader("Content-Type", "application/json; charset=utf-8").WithHeader("Cache-Control", "no-cache, no-store")
	return request.Finish(res, h.s), nil
}

// respondHTML is the HTML branch of respond_with_list: the application
// layout with the topic_list preload and list/list.erb in the noscript.
func (h *handler) respondHTML(l *topicList) (*web.Response, error) {
	sh, err := layout.Load(h.r)
	if err != nil {
		return nil, err
	}
	x := &listContext{s: sh.Settings, avatar: user.Context{Settings: sh.Settings, Hostname: sh.Hostname},
		baseURL: sh.BaseURL, locale: sh.Locale}
	body, err := l.JSON(x)
	if err != nil {
		return nil, err
	}
	page := layout.Page{
		Route: h.a.route(), Title: h.title(sh), Description: h.description(sh), Canonical: h.canonical(sh),
		Head: h.head(sh, l), Content: h.content(sh, x, l), MarkdownAlternate: h.markdownAlternate(sh),
		Preload: []layout.PreloadEntry{{Key: "topic_list", JSON: string(body)}},
	}
	return sh.Respond(page), nil
}

// title is content_for(:title) from list.erb, with the latest action's
// homepage title.
func (h *handler) title(sh *layout.Shell) layout.HTML {
	site := sh.Settings.String("title")
	short := sh.Settings.String("short_site_description")
	switch {
	case h.a.filter == "latest" && h.category == nil && compatsite.AnonymousHomepage(sh.Settings) == "latest" && strings.TrimSpace(short) != "":
		return layout.Escape(site + " - " + short)
	case h.category != nil:
		return layout.Escape(h.category.Name) + " - " + layout.Escape(site)
	case h.opts.Page > 1:
		return layout.Escape(i18n.T(sh.Locale, "page_num", map[string]any{"num": h.opts.Page + 1})) + " - " + layout.Escape(site)
	}
	return ""
}

// description is @description_meta from set_category.
func (h *handler) description(sh *layout.Shell) *string {
	if h.category == nil {
		return nil
	}
	var d string
	switch {
	case h.category.ID == int64(sh.Settings.Int("uncategorized_category_id")):
		d = i18n.T(sh.Settings.String("default_locale"), "category.uncategorized_description", nil)
	case h.category.PlainTextDescription() != "":
		d = h.category.PlainTextDescription()
	default:
		d = sh.Settings.String("site_description")
	}
	return &d
}

// canonical is canonical_list_url(@category.url), set by category_default
// and category_<filter>.
func (h *handler) canonical(sh *layout.Shell) string {
	if h.category == nil || strings.Contains(h.a.name, "_none") || h.a.name == "category_top" {
		return ""
	}
	u := sh.BaseURL + h.categoryURL(h.category)
	if h.opts.Page > 0 {
		u += "?page=" + strconv.Itoa(h.opts.Page)
	}
	return u
}

var (
	listMarkdownRe     = regexp.MustCompile(`\A/(?:latest|new|unread|hot|top)(?:\.rss)?\z`)
	categoryMarkdownRe = regexp.MustCompile(`\A/c/.+/\d+(?:\.rss)?\z`)
)

// markdownAlternate is markdown_alternate_url for a list page.
func (h *handler) markdownAlternate(sh *layout.Shell) string {
	if !sh.Settings.Bool("enable_markdown_endpoints") {
		return ""
	}
	path := h.r.URL.Path
	if path == "" || path == "/" {
		path = "/latest.md"
	} else {
		route := strings.TrimSuffix(path, ".md")
		if !listMarkdownRe.MatchString(route) && !categoryMarkdownRe.MatchString(route) {
			return ""
		}
		path = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(route, ".rss"), "/"), "/") + ".md"
	}
	u := sh.BaseURL + path
	if qs := topicquery.QueryString(safeQuery(h.r.URL.Query())); qs != "" {
		u += "?" + qs
	}
	return u
}

// markdownSafeParams is MarkdownEndpoint::ControllerSupport::SAFE_QUERY_PARAMETERS.
var markdownSafeParams = []string{"ascending", "before", "bumped_before", "category", "exclude_tag", "f", "filter",
	"filter_top_level_replies", "filter_upwards_post_id", "group_name", "include_subcategories", "match_all_tags",
	"max_posts", "min_posts", "no_subcategories", "no_tags", "order", "page", "parent_category_id", "per_page", "period",
	"post_number", "print", "q", "replies_to_post_number", "search", "show_deleted", "state", "status", "subset", "tag",
	"tags", "topic_ids", "username_filters"}

// safeQuery is request.query_parameters.slice(*SAFE_QUERY_PARAMETERS).
func safeQuery(q url.Values) []topicquery.Param {
	var out []topicquery.Param
	for _, k := range markdownSafeParams {
		if vs, ok := q[k+"[]"]; ok {
			out = append(out, topicquery.Param{Key: k, Values: vs})
		} else if vs, ok := q[k]; ok && len(vs) > 0 {
			out = append(out, topicquery.Param{Key: k, Value: vs[len(vs)-1]})
		}
	}
	return out
}

// head is list.erb's content_for(:head): the paging links, the RSS
// alternates and the crawlable meta data.
func (h *handler) head(sh *layout.Shell, l *topicList) layout.HTML {
	t := func(k string) string { return i18n.T(sh.Locale, k, nil) }
	var b strings.Builder
	if len(l.topics) > 0 && l.moreTopicsURL != "" {
		if h.opts.Page > 0 {
			b.WriteString(`<link rel="prev" href="` + string(layout.Escape(l.prevTopicsURL)) + "\">\n")
		}
		b.WriteString(`<link rel="next" href="` + string(layout.Escape(l.moreTopicsURL)) + "\">\n")
	}
	rss := func(rel, title, href string) {
		b.WriteString(`<link rel="` + rel + `" type="application/rss+xml" title="` + string(layout.Escape(title)) +
			`" href="` + string(layout.Escape(href)) + "\" />\n")
	}
	rss("alternate", t("rss_description.posts"), sh.BaseURL+"/posts.rss")
	if l.forPeriod != "" {
		rss("alternate", t("rss_description.top_"+l.forPeriod), sh.BaseURL+"/top.rss?period="+l.forPeriod)
	} else {
		rss("alternate", t("rss_description.latest"), sh.BaseURL+"/latest.rss")
	}
	if c := h.category; c != nil {
		rss("alternate nofollow", i18n.T(sh.Locale, "rss_topics_in_category", map[string]any{"category": c.Name}),
			sh.BaseURL+h.categoryURL(c)+".rss")
		meta := layout.CrawlableMeta{Title: c.Name, Description: c.PlainTextDescription()}
		if logo := c.UploadedLogo; logo != nil && logo.URL != "" {
			meta.Image, meta.ImageType = logo.URL, mimeType(c.LogoExtension)
			if logo.Width != nil && logo.Height != nil {
				meta.ImageWidth, meta.ImageHeight = *logo.Width, *logo.Height
			}
		}
		b.WriteString(string(sh.CrawlableMeta(meta)))
	} else {
		b.WriteString(string(sh.CrawlableMeta(layout.CrawlableMeta{Title: sh.Settings.String("title"),
			Description: sh.Settings.String("site_description")})))
	}
	return layout.HTML(b.String() + "\n")
}

// mimeType is MiniMime.lookup_by_extension(ext).content_type for logo images.
func mimeType(ext string) string {
	switch strings.ToLower(ext) {
	case "png", "gif", "webp", "avif", "bmp", "tiff":
		return "image/" + strings.ToLower(ext)
	case "jpg", "jpeg":
		return "image/jpeg"
	case "svg":
		return "image/svg+xml"
	case "ico":
		return "image/vnd.microsoft.icon"
	}
	return ""
}

// content is list/list.erb for a browser (include_crawler_content?).
func (h *handler) content(sh *layout.Shell, x *listContext, l *topicList) layout.HTML {
	t := func(k string) string { return string(layout.Escape(i18n.T(sh.Locale, k, nil))) }
	var b strings.Builder
	if c := h.category; c != nil {
		b.WriteString("<h1>\n")
		if p := h.byID(c.ParentCategoryID); c.ParentCategoryID != 0 && p != nil {
			b.WriteString(`<a itemprop="item" href="` + string(layout.Escape(h.categoryURL(p))) + `"><span itemprop='name'>` +
				string(layout.Escape(p.Name)) + "</span></a>\n&nbsp;\n")
		}
		b.WriteString(`<a itemprop="item" href="` + string(layout.Escape(h.categoryURL(c))) + `"><span itemprop='name'>` +
			string(layout.Escape(c.Name)) + "</span></a>\n</h1>\n<br/>\n")
	}
	b.WriteString(`<div class="topic-list-container" itemscope itemtype='http://schema.org/ItemList'>
<meta itemprop='itemListOrder' content='http://schema.org/ItemListOrderDescending'>
<table class='topic-list'>
<thead><tr><th>` + t("js.topic.title") + `</th><th></th><th class="replies">` + t("js.replies") +
		`</th><th class="views">` + t("js.views") + `</th><th>` + t("js.activity") + "</th></tr></thead>\n<tbody>\n")
	for i := range l.topics {
		h.row(&b, sh, x, l, i)
	}
	b.WriteString("</tbody>\n</table>\n</div>\n")
	if len(l.topics) > 0 && l.moreTopicsURL != "" {
		b.WriteString(`<div class="navigation" role='navigation' itemscope itemtype='http://schema.org/SiteNavigationElement'>` + "\n")
		if h.opts.Page > 0 {
			b.WriteString(`<span itemprop='name'><a href='` + string(layout.Escape(l.prevTopicsURL)) + `' rel='prev' itemprop='url'>` +
				t("prev_page") + "</a> &nbsp;</span>\n")
		}
		if len(l.topics) == l.perPage {
			b.WriteString(`<span itemprop='name'><b><a href='` + string(layout.Escape(l.moreTopicsURL)) + `' rel='next' itemprop='url'>` +
				t("next_page") + "</a></b></span>\n")
		}
		b.WriteString("</div>\n")
	}
	return layout.HTML(b.String())
}

// row is one topic-list-item of list.erb.
func (h *handler) row(b *strings.Builder, sh *layout.Shell, x *listContext, l *topicList, i int) {
	tp, posters := &l.topics[i], l.posters[i]
	e := func(s string) string { return string(layout.Escape(s)) }
	u := sh.BaseURL + "/t/"
	if s := slug(tp); s != "" {
		u += s + "/"
	}
	u += strconv.FormatInt(tp.ID, 10)
	b.WriteString(`<tr class="topic-list-item">
<td class="main-link" itemprop='itemListElement' itemscope itemtype='http://schema.org/ListItem'>
<meta itemprop='position' content='` + strconv.Itoa(i+1) + `'>
<span class="link-top-line"><a itemprop='url' href='` + e(u) + `' class='title raw-link raw-topic-link'>` + e(tp.Title) + `</a></span>
<div class="link-bottom-line">` + "\n")
	if tp.CategoryID != nil && (h.category == nil || h.category.HasChildren) {
		if c := h.byID(*tp.CategoryID); c != nil && c.ID != int64(sh.Settings.Int("uncategorized_category_id")) {
			b.WriteString(`<a href='` + e(h.categoryURL(c)) + `' class='badge-wrapper bullet'>
<span class='badge-category-bg' style='background-color: #` + e(c.Color) + `'></span>
<span class='badge-category clear-badge'><span class='category-name'>` + e(c.Name) + "</span></span>\n</a>\n")
		}
	}
	b.WriteString("<div class=\"discourse-tags\">\n</div>\n</div>\n")
	if tp.PinnedUntil != nil && tp.PinnedUntil.After(nowFunc()) && (tp.PinnedGlobally || l.categoryID != 0) &&
		tp.Excerpt != nil && !tp.FirstPostHidden {
		b.WriteString("<p class='excerpt'>\n" + *tp.Excerpt + "\n</p>\n") // excerpt.html_safe
	}
	b.WriteString("</td>\n<td class='posters'>\n")
	for _, p := range posters {
		name := i18n.T(sh.Locale, "js.user.avatar.name_and_description", map[string]any{"name": p.user.Username, "description": p.description})
		avatar := strings.ReplaceAll(user.AvatarTemplate(x.avatar, user.Avatar{ID: p.user.ID, Username: p.user.Username,
			UploadedAvatarID: p.user.UploadedAvatarID}), "{size}", "25")
		b.WriteString(`<a rel='nofollow' href="` + e(sh.BaseURL+"/u/"+p.user.Username) + `" class="` + e(p.extras) + `">
<img width="25" height="25" src="` + e(avatar) + `" class="avatar" title='` + e(name) + `' aria-label='` + e(name) + "'>\n</a>\n")
	}
	at := tp.CreatedAt
	if tp.LastPostedAt != nil {
		at = *tp.LastPostedAt
	}
	b.WriteString(`</td>
<td class="replies"><span class='posts' title='` + e(i18n.T(sh.Locale, "posts", nil)) + `'>` + strconv.Itoa(tp.PostsCount-1) + `</span></td>
<td class="views"><span class='views' title='` + e(i18n.T(sh.Locale, "views", nil)) + `'>` + strconv.Itoa(tp.Views) + `</span></td>
<td>
` + e(i18n.L(sh.Locale, at.In(time.UTC), "date_only")) + "\n</td>\n</tr>\n")
}
