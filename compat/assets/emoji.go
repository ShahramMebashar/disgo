// Derived from Discourse app/models/emoji.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"regexp"
	"strings"
)

// emojiCodeRe is Emoji::EMOJI_CODE_REGEXP.
var emojiCodeRe = regexp.MustCompile(`:([\w\-+]+(?::t\d)?):`)

// escapeOnceRe matches the character references html_escape_once keeps.
var escapeOnceRe = regexp.MustCompile(`&(?:[a-zA-Z][a-zA-Z0-9]*|#[0-9]+|#[xX][0-9a-fA-F]+);`)

// htmlEscapeOnce is ERB::Util.html_escape_once: escape HTML except the
// character references already in s.
func htmlEscapeOnce(s string) string {
	var b strings.Builder
	last := 0
	for _, m := range escapeOnceRe.FindAllStringIndex(s, -1) {
		b.WriteString(htmlEscape(s[last:m[0]]))
		b.WriteString(s[m[0]:m[1]])
		last = m[1]
	}
	b.WriteString(htmlEscape(s[last:]))
	return b.String()
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// htmlEscape is ERB::Util.html_escape.
func htmlEscape(s string) string { return htmlEscaper.Replace(s) }

// CodesToImg is Emoji.codes_to_img for standard emojis: each :code: the
// vendored set holds becomes an <img>, the rest is escaped once. Custom
// emojis and aliases are not resolved.
func CodesToImg(set, s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	var b strings.Builder
	last := 0
	for _, m := range emojiCodeRe.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(htmlEscapeOnce(s[last:m[0]]))
		code := s[m[2]:m[3]]
		if url := EmojiImage(set, code); url != "" {
			b.WriteString(`<img src="` + htmlEscape(url) + `" title="` + htmlEscape(code) + `" class="emoji" alt="` +
				htmlEscape(code) + `" loading="lazy" width="20" height="20">`)
		} else {
			b.WriteString(htmlEscapeOnce(s[m[0]:m[1]]))
		}
		last = m[1]
	}
	b.WriteString(htmlEscapeOnce(s[last:]))
	return b.String()
}
