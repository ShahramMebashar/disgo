// Derived from Discourse lib/category_badge.rb and app/models/category.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package category

import (
	"strconv"
	"strings"

	"app/compat/assets"
	"app/domain/category"
)

// Category.style_types.
const (
	styleIcon  = 1
	styleEmoji = 2
)

var badgeEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// URL is Category#url: /c/ and the slug path (the parent's slug first),
// then the id. A blank slug is "<id>-category" (slug_for_url).
func URL(c category.Category, all map[int64]category.Category) string {
	path := slugForURL(c)
	if p, ok := all[c.ParentCategoryID]; ok && c.ParentCategoryID != 0 {
		path = slugForURL(p) + "/" + path
	}
	return "/c/" + path + "/" + strconv.FormatInt(c.ID, 10)
}

func slugForURL(c category.Category) string {
	if strings.TrimSpace(c.Slug) != "" {
		return c.Slug
	}
	return strconv.FormatInt(c.ID, 10) + "-category"
}

// Badge is CategoryBadge.html_for(category) in the browser style: "" for
// the uncategorized category. Category icons need the SVG sprite.
func Badge(c category.Category, all map[int64]category.Category, uncategorizedID int64, emojiSet string) string {
	if c.Uncategorized(uncategorizedID) {
		return ""
	}
	parent, hasParent := all[c.ParentCategoryID]
	hasParent = hasParent && c.ParentCategoryID != 0
	style := "--style-square"
	switch c.StyleType {
	case styleIcon:
		style = "--style-icon"
	case styleEmoji:
		style = "--style-emoji"
	}
	parentClass := ""
	if hasParent {
		parentClass = "--has-parent"
	}
	styles := "--category-badge-color: #" + badgeEscaper.Replace(c.Color) + "; --category-badge-text-color: #" + badgeEscaper.Replace(c.TextColor) + ";"
	if hasParent {
		styles += " --parent-category-badge-color: #" + badgeEscaper.Replace(parent.Color) + ";"
	}
	var b strings.Builder
	b.WriteString("<span data-category-id='" + strconv.FormatInt(c.ID, 10) + "' style='" + styles + "'")
	if hasParent {
		b.WriteString(" data-parent-category-id='" + strconv.FormatInt(parent.ID, 10) + "'")
	}
	b.WriteString(" data-drop-close='true' class='badge-category " + style + " " + parentClass + "'>")
	switch {
	case c.StyleType == styleIcon && c.Icon != nil && strings.TrimSpace(*c.Icon) != "":
		b.WriteString(assets.RawSVG(*c.Icon))
	case c.StyleType == styleEmoji && c.Emoji != nil && strings.TrimSpace(*c.Emoji) != "":
		b.WriteString(assets.CodesToImg(emojiSet, ":"+*c.Emoji+":"))
	}
	b.WriteString("<span class='badge-category__name'>" + badgeEscaper.Replace(c.Name) + "</span></span>")
	return "<a class='badge-category__wrapper ' href='" + badgeEscaper.Replace(URL(c, all)) + "'>" + b.String() + "</a>"
}
