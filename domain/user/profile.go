// Derived from Discourse app/models/user_profile.rb (bio_excerpt, bio_processed, bio_summary), app/serializers/user_card_serializer.rb (website_name), app/models/user_action.rb (types, private_types) and app/controllers/user_actions_controller.rb (index params) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package user

import (
	"net/url"
	"slices"
	"strings"

	"app/domain/excerpt"
	"app/domain/guardian"
	"app/domain/rburi"
	"app/domain/topicquery"
)

// WebsiteName is UserCardSerializer#website_name: the website's host
// without www. and its path; "" when URI() raises or finds no host.
func WebsiteName(website string) string {
	if !rburi.Valid(website) {
		return ""
	}
	u, err := url.Parse(website)
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.") + u.EscapedPath()
}

// BioExcerpt is UserProfile#bio_excerpt(350, keep_newlines:,
// keep_emoji_images:); trusted is has_trust_level?(1) && !suspended?, else
// links are stripped. nil without a bio.
func BioExcerpt(cooked *string, trusted bool) *string {
	return bioExcerpt(cooked, trusted, 350, excerpt.Options{KeepNewlines: true, KeepEmojiImages: true})
}

func bioExcerpt(cooked *string, trusted bool, length int, o excerpt.Options) *string {
	if cooked == nil || strings.TrimSpace(*cooked) == "" {
		return nil
	}
	e := strings.TrimSuffix(excerpt.Of(*cooked, length, o), "<br>")
	if strings.TrimSpace(e) != "" && !trusted {
		e = excerpt.StripLinks(e)
	}
	return &e
}

// BioProcessed is UserProfile#bio_processed: the cooked bio, its links
// stripped unless trusted.
func BioProcessed(cooked *string, trusted bool) *string {
	if cooked == nil || strings.TrimSpace(*cooked) == "" || trusted {
		return cooked
	}
	s := excerpt.StripLinks(*cooked)
	return &s
}

// BioSummary is UserProfile#bio_summary: a 500 character plain text excerpt.
func BioSummary(cooked *string, trusted bool) string {
	e := bioExcerpt(cooked, trusted, 500, excerpt.Options{StripLinks: true, TextEntities: true})
	if e == nil {
		return ""
	}
	return *e
}

// actionTypes are UserAction.types' values in order.
var actionTypes = []int{1, 2, 4, 5, 6, 7, 9, 11, 12, 13, 15, 16, 17}

// PublicActionTypes is UserAction.types.values - UserAction.private_types.
func PublicActionTypes() []int {
	private := guardian.PrivateActionTypes()
	var out []int
	for _, t := range actionTypes {
		if !slices.Contains(private, t) {
			out = append(out, t)
		}
	}
	return out
}

// ActionTypes is user_actions#index's (filter || "").split(",").map(&:to_i).
func ActionTypes(filter string) []int {
	parts := strings.Split(filter, ",")
	for len(parts) > 0 && parts[len(parts)-1] == "" { // String#split drops trailing empty fields
		parts = parts[:len(parts)-1]
	}
	var out []int
	for _, p := range parts {
		out = append(out, int(topicquery.ToI(p)))
	}
	return out
}

// StreamPage is user_actions#index's offset ([0, offset.to_i].max) and
// limit ([fetch(:limit, 30).to_i, 100].min).
func StreamPage(offset, limit string, hasLimit bool) (int, int) {
	off := max(0, int(topicquery.ToI(offset)))
	lim := 30
	if hasLimit {
		lim = int(topicquery.ToI(limit))
	}
	return off, min(lim, 100)
}
