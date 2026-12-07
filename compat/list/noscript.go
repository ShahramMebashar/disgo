// Derived from Discourse app/views/list/list.erb, app/controllers/list_controller.rb (set_category's crawler @subcategories) and app/models/topic_poster.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package list

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"app/compat/layout"
	"app/domain/i18n"
	"app/domain/user"
	"app/store/categories"
)

// content is list/list.erb for a browser (include_crawler_content?). Line
// breaks follow the template's, since whitespace between tags is text.
func (h *handler) content(sh *layout.Shell, x *listContext, l *topicList) layout.HTML {
	e := func(s string) string { return string(layout.Escape(s)) }
	t := func(k string) string { return e(i18n.T(sh.Locale, k, nil)) }
	var b strings.Builder
	w := lineWriter(&b)
	w("")
	if c := h.category; c != nil {
		w("<h1>")
		if p := h.byID(c.ParentCategoryID); c.ParentCategoryID != 0 && p != nil {
			w(`<a itemprop="item" href="`+e(h.categoryURL(p))+`">`, "<span itemprop='name'>"+e(p.Name)+"</span>", "</a>", "&nbsp;")
		}
		w(`<a itemprop="item" href="`+e(h.categoryURL(c))+`">`, "<span itemprop='name'>"+e(c.Name)+"</span>", "</a>", "</h1>", "<br/>")
		h.subcategories(w, sh)
	}
	w(`<div class="topic-list-container" itemscope itemtype='http://schema.org/ItemList'>`,
		`<meta itemprop='itemListOrder' content='http://schema.org/ItemListOrderDescending'>`,
		"<table class='topic-list'>", "<thead>", "<tr>", "<th>"+t("js.topic.title")+"</th>", "<th></th>",
		`<th class="replies">`+t("js.replies")+"</th>", `<th class="views">`+t("js.views")+"</th>",
		"<th>"+t("js.activity")+"</th>", "</tr>", "</thead>", "<tbody>")
	for i := range l.topics {
		h.row(&b, sh, x, l, i)
	}
	w("</tbody>", "</table>", "</div>")
	if len(l.topics) > 0 && l.moreTopicsURL != "" {
		w(`<div class="navigation" role='navigation' itemscope itemtype='http://schema.org/SiteNavigationElement'>`)
		if h.opts.Page > 0 {
			w("<span itemprop='name'><a href='" + e(l.prevTopicsURL) + "' rel='prev' itemprop='url'>" + t("prev_page") + "</a> &nbsp;</span>")
		}
		if len(l.topics) == l.perPage {
			w("<span itemprop='name'><b><a href='" + e(l.moreTopicsURL) + "' rel='next' itemprop='url'>" + t("next_page") + "</a></b></span>")
		}
		w("</div>")
	}
	w(" <!-- include_crawler_content? -->")
	return layout.HTML(b.String())
}

// subcategories is list.erb's @subcategories on a category's first page:
// set_category loads the ones the visitor can see for the crawler layout.
func (h *handler) subcategories(w func(...string), sh *layout.Shell) {
	if !sh.Crawler || h.opts.Page != 0 {
		return
	}
	var subs []*categories.ListCategory
	for i := range h.cats.All {
		if c := &h.cats.All[i]; c.ParentCategoryID == h.category.ID && h.g.CanSeeCategory(c.Category) {
			subs = append(subs, c)
		}
	}
	if len(subs) == 0 {
		return
	}
	// has_many :subcategories has no order: the table's, by id here.
	slices.SortFunc(subs, func(a, b *categories.ListCategory) int { return cmp.Compare(a.ID, b.ID) })
	e := func(s string) string { return string(layout.Escape(s)) }
	for _, c := range subs {
		w("<a href='"+e(h.categoryURL(c))+"'>", "<span itemprop='name'>"+e(c.Name)+"</span>", "</a>")
		if c.Description != nil && strings.TrimSpace(*c.Description) != "" {
			w("<span itemprop='description'>" + *c.DescriptionText() + "</span>") // description_text is escaped
		}
	}
	w("<br/>")
}

// row is one topic-list-item of list.erb.
func (h *handler) row(b *strings.Builder, sh *layout.Shell, x *listContext, l *topicList, i int) {
	tp, posters := &l.topics[i], l.posters[i]
	e := func(s string) string { return string(layout.Escape(s)) }
	w := lineWriter(b)
	u := sh.BaseURL + "/t/"
	if s := slug(tp); s != "" {
		u += s + "/"
	}
	u += strconv.FormatInt(tp.ID, 10)
	w(`<tr class="topic-list-item">`,
		`<td class="main-link" itemprop='itemListElement' itemscope itemtype='http://schema.org/ListItem'>`,
		"<meta itemprop='position' content='"+strconv.Itoa(i+1)+"'>", `<span class="link-top-line">`,
		"<a itemprop='url' href='"+e(u)+"' class='title raw-link raw-topic-link'>"+e(tp.Title)+"</a>", "</span>",
		`<div class="link-bottom-line">`)
	h.badge(w, sh, tp.CategoryID)
	w(`<div class="discourse-tags">`, "</div>", "</div>")
	if tp.PinnedUntil != nil && tp.PinnedUntil.After(nowFunc()) && (tp.PinnedGlobally || l.categoryID != 0) &&
		tp.Excerpt != nil && !tp.FirstPostHidden {
		w("<p class='excerpt'>", *tp.Excerpt, "</p>") // excerpt.html_safe
	}
	w("</td>", "<td class='posters'>")
	for _, p := range posters {
		posterLink(w, sh, x, p)
	}
	at := tp.CreatedAt
	if tp.LastPostedAt != nil {
		at = *tp.LastPostedAt
	}
	w("</td>", `<td class="replies">`, "<span class='posts' title='"+e(i18n.T(sh.Locale, "posts", nil))+"'>"+strconv.Itoa(tp.PostsCount-1)+"</span>",
		"</td>", `<td class="views">`, "<span class='views' title='"+e(i18n.T(sh.Locale, "views", nil))+"'>"+strconv.Itoa(tp.Views)+"</span>",
		"</td>", "<td>", e(i18n.L(sh.Locale, at.In(time.UTC), "date_only")), "</td>", "</tr>")
}

// lineWriter writes each line followed by a newline.
func lineWriter(b *strings.Builder) func(lines ...string) {
	return func(lines ...string) {
		for _, line := range lines {
			b.WriteString(line + "\n")
		}
	}
}

// badge is list.erb's category badge: shown outside a category, or in one
// with subcategories, for any category but uncategorized.
func (h *handler) badge(w func(...string), sh *layout.Shell, id *int64) {
	if id == nil || (h.category != nil && !h.category.HasChildren) {
		return
	}
	c := h.byID(*id)
	if c == nil || c.ID == sh.Settings.Int("uncategorized_category_id") {
		return
	}
	e := func(s string) string { return string(layout.Escape(s)) }
	w("<a href='"+e(h.categoryURL(c))+"' class='badge-wrapper bullet'>",
		"<span class='badge-category-bg' style='background-color: #"+e(c.Color)+"'></span>",
		"<span class='badge-category clear-badge'>", "<span class='category-name'>"+e(c.Name)+"</span>", "</span>", "</a>")
}

// posterLink is a poster's avatar link (TopicPoster#name_and_description
// with the username as display name: prioritize_username_in_ux).
func posterLink(w func(...string), sh *layout.Shell, x *listContext, p poster) {
	e := func(s string) string { return string(layout.Escape(s)) }
	name := e(i18n.T(sh.Locale, "js.user.avatar.name_and_description", map[string]any{"name": p.user.Username, "description": p.description}))
	avatar := strings.ReplaceAll(user.AvatarTemplate(x.avatar, user.Avatar{ID: p.user.ID, Username: p.user.Username,
		UploadedAvatarID: p.user.UploadedAvatarID}), "{size}", "25")
	w(`<a rel='nofollow' href="`+e(sh.BaseURL)+"/u/"+e(p.user.Username)+`" class="`+e(p.extras)+`">`,
		`<img width="25" height="25" src="`+e(avatar)+`" class="avatar" title='`+name+`' aria-label='`+name+`'>`, "</a>")
}
