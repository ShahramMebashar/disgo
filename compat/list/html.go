// Derived from Discourse lib/topic_list_responder.rb, app/views/list/list.erb, app/controllers/list_controller.rb (titles, descriptions, rss), lib/markdown_endpoint/controller_support.rb (markdown_alternate_path) and app/models/topic_poster.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package list

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/web"

	compatcategory "app/compat/category"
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

// respondHTML is the HTML branch of respond_with_list: list/list.erb in the
// crawler layout, else in the application layout's noscript with the
// topic_list preload.
func (h *handler) respondHTML(l *topicList) (*web.Response, error) {
	sh, err := layout.Load(h.r)
	if err != nil {
		return nil, err
	}
	x := &listContext{s: sh.Settings, avatar: user.Context{Settings: sh.Settings, Hostname: sh.Hostname},
		baseURL: sh.BaseURL, locale: sh.Locale}
	page := layout.Page{
		Route: h.a.route(), Title: h.title(sh), Description: h.description(sh), Canonical: h.canonical(sh),
		Head: h.head(sh, l), Content: h.content(sh, x, l), MarkdownAlternate: h.markdownAlternate(sh.BaseURL),
	}
	if h.category != nil {
		page.BodyClasses = compatcategory.BodyClass(h.category.Category, h.cats.Map)
	}
	if !sh.CrawlerLayout() {
		body, err := l.JSON(x)
		if err != nil {
			return nil, err
		}
		page.Preload = []layout.PreloadEntry{{Key: "topic_list", JSON: string(body)}}
	}
	return sh.Respond(page), nil
}

// title is content_for(:title) from list.erb, with the latest action's
// homepage title.
func (h *handler) title(sh *layout.Shell) layout.HTML {
	site := sh.Settings.String("title")
	short := sh.Settings.String("short_site_description")
	homepage := compatsite.AnonymousHomepage(sh.Settings)
	switch {
	case sh.Crawler && h.a.filter == "latest" && homepage != "latest":
		f := i18n.T(sh.Locale, "js.filters.latest.title", map[string]any{"count": 0})
		if h.category != nil {
			return layout.Escape(i18n.T(sh.Locale, "js.filters.with_category", map[string]any{"filter": f, "category": h.category.Name}) + " - " + site)
		}
		return layout.Escape(i18n.T(sh.Locale, "js.filters.with_topics", map[string]any{"filter": f}) + " - " + site)
	case h.a.filter == "latest" && h.category == nil && homepage == "latest" && strings.TrimSpace(short) != "":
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
func (h *handler) markdownAlternate(base string) string {
	if !h.s.Bool("enable_markdown_endpoints") {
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
	u := base + path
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

// MarkdownQuery is markdown_alternate_url's query:
// request.query_parameters.slice(*SAFE_QUERY_PARAMETERS).to_query.
func MarkdownQuery(q url.Values) string { return topicquery.QueryString(safeQuery(q)) }
