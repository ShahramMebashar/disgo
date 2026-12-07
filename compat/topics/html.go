// Derived from Discourse app/views/topics/show.html.erb, app/helpers/topics_helper.rb (render_topic_title, categories_breadcrumb), app/helpers/application_helper.rb (crawler_* schema helpers, include_crawler_content?), app/controllers/topics_controller.rb (perform_show_response's HTML branch, track_visit_to_topic), lib/topic_view.rb (page_title, summary, first_post_excerpt, read_time, published_time, image_url) and lib/markdown_endpoint/controller_support.rb (markdown_alternate_path) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	compatcategory "app/compat/category"
	"app/compat/layout"
	"app/compat/list"
	"app/domain/category"
	"app/domain/crawler"
	"app/domain/emoji"
	"app/domain/excerpt"
	"app/domain/i18n"
	"app/domain/rbjson"
	store "app/store/posts"
)

// minPostReadTime is TopicView::MIN_POST_READ_TIME.
const minPostReadTime = 4.0

// respondHTML is show's HTML branch: topics/show.html.erb in the crawler
// layout, else in the application layout's noscript with the topic_<id>
// preload.
func (h *handler) respondHTML(v *topicView) *web.Response {
	sh, err := layout.Load(h.r)
	if err != nil {
		return web.Fail(err)
	}
	if h.p.print {
		sh.WithRouteParam("print") // the print route's defaults
	}
	title, err := v.pageTitle(sh)
	if err != nil {
		return web.Fail(err)
	}
	page := layout.Page{
		Route: "topics/show", Title: layout.Escape(emoji.GsubToUnicode(title, sh.Settings.String("emoji_deny_list")) +
			" - " + sh.Settings.String("title")),
		Description: v.descriptionMeta(), Canonical: sh.BaseURL + v.currentPagePath(),
		Head: v.head(sh), Content: v.content(sh), MarkdownAlternate: h.markdownAlternate(),
		Headers: v.noindexHeader(),
	}
	if sh.Crawler {
		page.Headers = append(page.Headers, v.lastModified()...)
	}
	if v.opts.print {
		page.AfterBody = layout.HTML("\n        " + sh.PreloadScript("js/print-page", false) + "    ")
	}
	if !sh.CrawlerLayout() {
		o, err := v.json()
		if err != nil {
			return web.Fail(err)
		}
		body, err := rbjson.Encode(o, false) // MultiJson.dump
		if err != nil {
			return web.Fail(err)
		}
		page.Preload = []layout.PreloadEntry{{Key: "topic_" + itoa(v.topic.ID), JSON: string(body)}}
	}
	return sh.Respond(page)
}

// lastModified is the Last-Modified hint show gives crawlers: the newest
// updated_at of the page's posts.
func (v *topicView) lastModified() [][2]string {
	var last time.Time
	for i := range v.posts {
		if p := v.posts[i].UpdatedAt; p.After(last) {
			last = p
		}
	}
	if last.IsZero() {
		return nil
	}
	return [][2]string{{"Last-Modified", last.UTC().Format(http.TimeFormat)}}
}

var topicMarkdownRe = regexp.MustCompile(`\A/t/(?:[^/]+/)?\d+(?:/\d+)?(?:\.rss)?\z`)

// markdownAlternate is markdown_alternate_url for a topic page.
func (h *handler) markdownAlternate() string {
	if !h.s.Bool("enable_markdown_endpoints") {
		return ""
	}
	path := h.r.URL.Path
	if strings.HasSuffix(path, ".json") {
		return ""
	}
	route := strings.TrimSuffix(path, ".md")
	if !topicMarkdownRe.MatchString(route) {
		return ""
	}
	u := h.base + strings.TrimSuffix(strings.TrimSuffix(route, ".rss"), "/") + ".md"
	if qs := list.MarkdownQuery(h.r.URL.Query()); qs != "" {
		u += "?" + qs
	}
	return u
}

// desiredPost is desired_post: the post with the requested number, else
// the first loaded post; nil without posts.
func (v *topicView) desiredPost() *store.Post {
	for i := range v.posts {
		if v.posts[i].PostNumber == v.postNumber {
			return &v.posts[i]
		}
	}
	if len(v.posts) > 0 {
		return &v.posts[0]
	}
	return nil
}

// summary is TopicView#summary: the desired post's excerpt on one line.
func (v *topicView) summary(stripImages bool) *string {
	p := v.desiredPost()
	if p == nil || (p.Hidden && !v.h.g.CanSeeHiddenPost()) {
		return nil
	}
	s := excerpt.Of(p.Cooked, 500, excerpt.Options{StripLinks: true, TextEntities: true, StripImages: stripImages})
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	return &s
}

// descriptionMeta is @description_meta: first_post_excerpt || summary.
func (v *topicView) descriptionMeta() *string {
	if !v.topic.FirstPostHidden && v.topic.Excerpt != nil {
		if s := excerpt.PlainText(*v.topic.Excerpt); s != "" {
			return &s
		}
	}
	return v.summary(false)
}

// pageTitle is TopicView#page_title.
func (v *topicView) pageTitle(sh *layout.Shell) (string, error) {
	title := v.topic.Title
	switch {
	case v.postNumber > 1:
		title += " - "
		p, author, err := store.ByNumber(v.ctx, v.topic.ID, v.postNumber)
		if err != nil {
			return "", err
		}
		n := map[string]any{"post_number": v.postNumber}
		if p != nil && author != "" && v.h.g.CanSeePost(p.Facts(&v.facts)) {
			n["username"] = author
			title += i18n.T(sh.Locale, "inline_oneboxer.topic_page_title_post_number_by_user", n)
		} else {
			title += i18n.T(sh.Locale, "inline_oneboxer.topic_page_title_post_number", n)
		}
	case v.page > 1:
		title += " - " + i18n.T(sh.Locale, "page_num", map[string]any{"num": v.page})
	}
	if sh.Settings.Bool("topic_page_title_includes_category") && v.category != nil &&
		v.category.ID != sh.Settings.Int("uncategorized_category_id") {
		title += " - " + v.category.Name
	}
	return title, nil
}

// breadcrumbs is categories_breadcrumb: the category and its parents,
// top first; none for uncategorized.
func (v *topicView) breadcrumbs(uncategorized int64) []*category.Category {
	c := v.category
	if c == nil || c.ID == uncategorized {
		return nil
	}
	out := []*category.Category{c}
	for c.ParentCategoryID != 0 {
		if c = v.cats.Full(c.ParentCategoryID); c == nil {
			break
		}
		out = append([]*category.Category{c}, out...)
	}
	return out
}

// readTime is TopicView#read_time; 0 is nil.
func (v *topicView) readTime(perMinute int64) int {
	if v.postNumber > 1 || v.topic.WordCount == nil || perMinute <= 0 {
		return 0
	}
	words := float64(*v.topic.WordCount / int(perMinute))
	return int(math.Ceil(math.Max(words, float64(v.topic.PostsCount)*minPostReadTime/60)))
}

// head is show.html.erb's content_for(:head).
func (v *topicView) head(sh *layout.Shell) layout.HTML {
	e := func(s string) string { return string(layout.Escape(s)) }
	var b strings.Builder
	rss := i18n.T(sh.Locale, "rss_posts_in_topic", map[string]any{"topic": v.topic.Title})
	b.WriteString(`<link rel="alternate nofollow" type="application/rss+xml" title="` + e(rss) + `" href="` +
		e(sh.BaseURL+"/t/"+v.slug()+"/"+itoa(v.topic.ID)+".rss") + "\" />\n")
	m := layout.CrawlableMeta{Title: v.topic.Title, IgnoreCanonical: true, Locale: sh.Locale}
	if s := v.summary(true); s != nil {
		m.Description = *s
	}
	if v.postNumber == 1 {
		if u, ok := v.imageURL().(string); ok {
			m.Image = u
			if v.topic.ImageWidth != nil && v.topic.ImageHeight != nil {
				m.ImageWidth, m.ImageHeight = *v.topic.ImageWidth, *v.topic.ImageHeight
			}
			if v.topic.ImageExtension != nil {
				m.ImageType = mimeType(*v.topic.ImageExtension)
			}
		}
		m.LikeCount = v.topic.LikeCount
	} else if p := v.desiredPost(); p != nil && p.ImageURL != nil {
		m.Image = *p.ImageURL
	}
	m.ReadTime = v.readTime(sh.Settings.Int("read_time_word_count"))
	if p := v.desiredPost(); p != nil {
		m.PublishedTime = p.CreatedAt.UTC().Format("2006-01-02T15:04:05-07:00")
	}
	for _, c := range v.breadcrumbs(sh.Settings.Int("uncategorized_category_id")) {
		m.Breadcrumbs = append(m.Breadcrumbs, [2]string{c.Name, c.Color})
	}
	b.WriteString(string(sh.CrawlableMeta(m)) + "\n")
	if !v.singlePostRequest() {
		if p := v.prevPage(); p > 0 {
			b.WriteString(`<link rel="prev" href="` + e(v.pagePath(p)) + "\">\n")
		}
		if n := v.nextPage(); n > 0 {
			b.WriteString(`<link rel="next" href="` + e(v.pagePath(n)) + "\">\n")
		}
	}
	return layout.HTML(b.String())
}

// mimeType is MiniMime.lookup_by_extension(ext).content_type for images.
func mimeType(ext string) string {
	switch strings.ToLower(ext) {
	case "png", "gif", "webp", "avif", "bmp", "tiff":
		return "image/" + strings.ToLower(ext)
	case "jpg", "jpeg":
		return "image/jpeg"
	case "svg":
		return "image/svg+xml"
	}
	return ""
}

// includeCrawlerContent is include_crawler_content? for an anonymous
// visitor: not when login is required; always for a crawler, else not on a
// modern mobile device.
func (v *topicView) includeCrawlerContent(sh *layout.Shell) bool {
	if sh.Settings.Bool("login_required") {
		return false
	}
	if sh.Crawler {
		return true
	}
	ua := v.h.r.Header.Get("User-Agent")
	return !crawler.MobileDevice(ua) || !crawler.ModernMobileDevice(ua)
}

// crawlerPosts is crawler_posts: the desired post alone for a single post
// request.
func (v *topicView) crawlerPosts() []store.Post {
	if v.singlePostRequest() {
		if p := v.desiredPost(); p != nil {
			return []store.Post{*p}
		}
		return nil
	}
	return v.posts
}

// content is topics/show.html.erb. Cooked HTML is written as stored
// (post.cooked.html_safe), every other value escaped.
func (v *topicView) content(sh *layout.Shell) layout.HTML {
	e := func(s string) string { return string(layout.Escape(s)) }
	t := func(k string, args map[string]any) string { return i18n.T(sh.Locale, k, args) }
	deny := sh.Settings.String("emoji_deny_list")
	var b strings.Builder
	w := func(lines ...string) {
		for _, l := range lines {
			b.WriteString(l + "\n")
		}
	}
	w(`<div id="topic-title">`, "<h1>", `<a href="`+e(v.relativeURL())+`">`+e(emoji.GsubToUnicode(v.topic.Title, deny))+"</a>", "</h1>")
	crumbs := v.breadcrumbs(sh.Settings.Int("uncategorized_category_id"))
	if len(crumbs) > 0 {
		w(`<div class="topic-category" itemscope itemtype="http://schema.org/BreadcrumbList">`)
		for i, c := range crumbs {
			w(`<span itemprop="itemListElement" itemscope itemtype="http://schema.org/ListItem">`,
				`<a href="`+e(compatcategory.URL(*c, v.cats.Map))+`" class="badge-wrapper bullet" itemprop="item">`,
				`<span class='badge-category-bg' style='background-color: #`+e(c.Color)+`'></span>`,
				`<span class='badge-category clear-badge'>`, `<span class='category-name' itemprop='name'>`+e(c.Name)+"</span>",
				"</span>", "</a>", `<meta itemprop="position" content="`+strconv.Itoa(i+1)+`" />`, "</span>")
		}
		w(`<span itemprop="itemListElement" itemscope itemtype="http://schema.org/ListItem">`,
			`<meta itemprop="name" content="`+e(emoji.GsubToUnicode(v.topic.Title, deny))+`" />`,
			`<link itemprop="item" href="`+e(sh.BaseURL+v.relativeURL())+`" />`,
			`<meta itemprop="position" content="`+strconv.Itoa(len(crumbs)+1)+`" />`, "</span>", "</div>")
	}
	w("</div>")
	if !v.includeCrawlerContent(sh) {
		w(e(t("crawler_content_hidden", nil)))
		return layout.HTML(b.String())
	}
	v.crawlerContent(sh, w)
	return layout.HTML(b.String())
}

// crawlerContent is show.html.erb's include_crawler_content? branch.
func (v *topicView) crawlerContent(sh *layout.Shell, w func(...string)) {
	e := func(s string) string { return string(layout.Escape(s)) }
	site := sh.Settings.String("company_name")
	if strings.TrimSpace(site) == "" {
		site = sh.Settings.String("title")
	}
	w(`<div itemscope="itemscope" itemtype="http://schema.org/DiscussionForumPosting">`,
		`<meta itemprop='headline' content='`+e(v.topic.Title)+`'>`,
		`<link itemprop='url' href='`+e(sh.BaseURL+v.viewURL())+`'>`,
		`<meta itemprop='datePublished' content='`+v.topic.CreatedAt.UTC().Format(time.RFC3339)+`'>`,
		`<meta itemprop='keywords' content=''>`)
	if v.category != nil {
		w(`<meta itemprop='articleSection' content='` + e(v.category.Name) + `'>`)
	}
	w(`<div itemprop='publisher' itemscope itemtype="http://schema.org/Organization">`, `<meta itemprop='name' content='`+e(site)+`'>`)
	if logo := sh.ApplicationLogoURL(); logo != "" {
		w(`<div itemprop='logo' itemscope itemtype="http://schema.org/ImageObject">`, `<meta itemprop='url' content='`+e(logo)+`'>`, "</div>")
	}
	w("</div>")
	posts := v.crawlerPosts()
	if len(posts) > 0 && posts[0].PostNumber != 1 {
		if u, ok := v.px.User(v.topic.UserID); ok {
			w(`<span itemprop='author' itemscope itemtype="http://schema.org/Person">`,
				`<meta itemprop='name' content='`+e(u.Username)+`'>`,
				`<link itemprop='url' rel='nofollow' href='`+e(sh.BaseURL)+`/u/`+e(u.Username)+`'>`, "</span>")
		}
		first := ""
		if d := v.descriptionFirstPost(); d != nil {
			first = *d
		}
		w(`<meta itemprop='text' content='` + e(first) + `'>`)
	}
	for i := range posts {
		v.crawlerPost(sh, w, &posts[i])
	}
	w("</div>")
	v.navigation(sh, w, posts)
}

// navigation is show.html.erb's crawler navigation: the link back to the
// topic for a single post, else the previous and next pages.
func (v *topicView) navigation(sh *layout.Shell, w func(...string), posts []store.Post) {
	if !v.singlePostRequest() && v.prevPage() == 0 && v.nextPage() == 0 {
		return
	}
	e := func(s string) string { return string(layout.Escape(s)) }
	t := func(k string) string { return e(i18n.T(sh.Locale, k, nil)) }
	w(`<div role='navigation' itemscope itemtype='http://schema.org/SiteNavigationElement' class="topic-body crawler-post">`)
	if v.singlePostRequest() {
		n := ""
		if len(posts) > 0 {
			n = strconv.Itoa(posts[0].PostNumber)
		}
		w(`<span itemprop='name'>`, `<a itemprop="url" href="`+e(v.currentPagePath()+"#post_"+n)+`">`+t("show_post_in_topic")+`</a>`, "</span>")
	} else {
		if p := v.prevPage(); p > 0 {
			w(`<span itemprop='name'><a rel="prev" itemprop="url" href="` + e(v.pagePath(p)) + `">` + t("prev_page") + `</a></span>`)
		}
		if n := v.nextPage(); n > 0 {
			w(`<span itemprop='name'><b><a rel="next" itemprop="url" href="` + e(v.pagePath(n)) + `">` + t("next_page") + `</a></b></span>`)
		}
	}
	w("</div>")
}

// descriptionFirstPost is first_post_excerpt.
func (v *topicView) descriptionFirstPost() *string {
	if v.topic.FirstPostHidden || v.topic.Excerpt == nil {
		return nil
	}
	s := excerpt.PlainText(*v.topic.Excerpt)
	if s == "" {
		return nil
	}
	return &s
}

// crawlerPost is one post of show.html.erb's crawler posts: posts with a
// user and cooked content that are not hidden.
func (v *topicView) crawlerPost(sh *layout.Shell, w func(...string), p *store.Post) {
	e := func(s string) string { return string(layout.Escape(s)) }
	u, ok := v.px.User(p.UserID)
	if !ok || p.Hidden || strings.TrimSpace(p.Cooked) == "" {
		return
	}
	first := p.PostNumber == 1
	schema := ""
	if !first {
		schema = ` itemprop="comment" itemscope="itemscope" itemtype="http://schema.org/Comment"`
	}
	md := func(attrs string) string { return attrs } // every post emits microdata without plugins
	w(`<div id='post_`+strconv.Itoa(p.PostNumber)+`'`+schema+` class='topic-body crawler-post'>`, `<div class='crawler-post-meta'>`,
		`<span class="creator"`+md(` itemprop="author" itemscope="itemscope" itemtype="http://schema.org/Person"`)+`>`,
		`<a rel='nofollow' href='`+e(sh.BaseURL)+`/u/`+e(u.Username)+`'><span itemprop="name">`+e(u.Username)+`</span></a>`,
		`<meta itemprop='url' content='`+e(sh.BaseURL)+`/u/`+e(u.Username)+`'>`)
	v.creatorExtras(sh, w, p, u)
	if first {
		w(`<link itemprop="mainEntityOfPage" href="` + e(sh.BaseURL+v.relativeURL()) + `">`)
	}
	if p.ImageURL != nil {
		w(`<link itemprop="image" href="` + e(*p.ImageURL) + `">`)
	}
	published := ""
	if !first {
		published = ` itemprop="datePublished"`
	}
	modified := p.CreatedAt
	if p.Version > 1 && p.LastVersionAt != nil {
		modified = *p.LastVersionAt
	}
	w(`<span class="crawler-post-infos">`, `<time`+published+` datetime='`+p.CreatedAt.UTC().Format(time.RFC3339)+`' class='post-time'>`,
		e(i18n.L(sh.Locale, p.CreatedAt.UTC(), "long")), "</time>",
		`<meta itemprop='dateModified' content='`+modified.UTC().Format(time.RFC3339)+`'>`,
		`<span itemprop="position">`+strconv.Itoa(p.PostNumber)+`</span>`, "</span>", "</div>",
		`<div class='post' itemprop="text">`, p.Cooked, "</div>")
	likes := ""
	if p.LikeCount > 0 {
		likes = e(i18n.T(sh.Locale, "post.has_likes", map[string]any{"count": p.LikeCount}))
	}
	w(`<div itemprop="interactionStatistic" itemscope="itemscope" itemtype="http://schema.org/InteractionCounter">`,
		`<meta itemprop="interactionType" content="http://schema.org/LikeAction"/>`,
		`<meta itemprop="userInteractionCount" content="`+strconv.Itoa(p.LikeCount)+`" />`,
		`<span class='post-likes'>`+likes+`</span>`, "</div>")
	if links := v.linkbacks(p.ID); len(links) > 0 {
		w(`<div class='crawler-linkback-list'>`)
		for _, l := range links {
			w("<div>", `<a href="`+e(l.URL)+`">`+e(*l.Title)+`</a>`, "</div>")
		}
		w("</div>")
	}
	w("</div>")
}

// creatorExtras is the creator span's display name and action code.
func (v *topicView) creatorExtras(sh *layout.Shell, w func(...string), p *store.Post, u store.User) {
	e := func(s string) string { return string(layout.Escape(s)) }
	if sh.Settings.Bool("display_name_on_posts") && sh.Settings.Bool("enable_names") && present(u.Name) {
		w(e("(" + *u.Name + ")"))
	}
	if p.ActionCode != nil {
		f := v.px.Fields(p.ID)
		w(i18n.T(sh.Locale, "js.action_codes."+*p.ActionCode, map[string]any{"when": "", "who": e(f["action_code_who"]),
			"href": f["action_code_path"]})) // .html_safe, as the reference writes it
	}
	w("</span>")
}

// linkbacks is linkbacks_for: the post's reflected links with a title.
func (v *topicView) linkbacks(postID int64) []store.Link {
	var out []store.Link
	for _, l := range v.px.Links(postID) {
		if l.Reflection && present(l.Title) {
			out = append(out, l)
		}
	}
	return out
}

func present(s *string) bool { return s != nil && strings.TrimSpace(*s) != "" }

// trackVisit is track_visit_to_topic's IncomingLink.add for an anonymous
// HTML visit with a referer or ?u=.
func (h *handler) trackVisit(v *topicView) {
	username := h.r.URL.Query().Get("u")
	if strings.Contains(username, "\x00") {
		username = ""
	}
	referer := h.r.Header.Get("Referer")
	if err := addIncomingLink(h, v, referer, username); err != nil {
		// The reference writes the link in Scheduler::Defer: a failed write
		// never fails the page.
		slog.WarnContext(h.r.Context(), "adding an incoming link failed", "topic_id", v.topic.ID, "error", err)
	}
}
