// Package slug is Discourse's Slug.for with the default ascii generator.
//
// Derived from Discourse (GPLv2): lib/slug.rb, and the ActiveSupport
// parameterize and I18n transliteration it relies on.
package slug

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const maxLength = 255

var (
	emojiCodeRe   = regexp.MustCompile(`:([\w\-+]+(?::t\d)?):`) // Emoji::EMOJI_CODE_REGEXP
	separatorRe   = regexp.MustCompile(`(?i)[^a-z0-9\-_]+`)
	digitsOnlyRe  = regexp.MustCompile(`\A\d*\z`)
	edgeDashesRe  = regexp.MustCompile(`\A-+|-+\z`)
	repeatedDash  = regexp.MustCompile(`-{2,}`)
	approximation = map[rune]string{
		'Æ': "AE", 'æ': "ae", 'Ð': "D", 'ð': "d", 'Ø': "O", 'ø': "o", 'Þ': "TH", 'þ': "th",
		'ß': "ss", 'Đ': "D", 'đ': "d", 'Ħ': "H", 'ħ': "h", 'ı': "i", 'Ĳ': "IJ", 'ĳ': "ij",
		'ĸ': "k", 'Ŀ': "L", 'ŀ': "l", 'Ł': "L", 'ł': "l", 'ŉ': "'n", 'Ŋ': "NG", 'ŋ': "ng",
		'Œ': "OE", 'œ': "oe", 'Ŧ': "T", 'ŧ': "t",
	}
)

// For is Slug.for(string, default) with the ascii slug_generation_method:
// emoji codes dropped, the string parameterized, digit-only slugs refused.
func For(s, fallback string) string {
	if strings.TrimSpace(s) != "" && strings.Contains(s, ":") {
		s = emojiCodeRe.ReplaceAllString(s, "")
	}
	out := prettify(parameterize(strings.ReplaceAll(s, "'", "")))
	if strings.TrimSpace(out) == "" {
		return fallback
	}
	return out
}

// parameterize is ActiveSupport's String#parameterize: transliterated to
// ASCII, runs of other characters as "-", trimmed and downcased.
func parameterize(s string) string {
	s = separatorRe.ReplaceAllString(transliterate(s), "-")
	s = repeatedDash.ReplaceAllString(s, "-")
	return strings.ToLower(strings.Trim(s, "-"))
}

// transliterate is I18n.transliterate's default approximations: accents
// dropped, the Latin ligatures spelled out, anything else "?".
func transliterate(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < utf8.RuneSelf:
			b.WriteRune(r)
		case approximation[r] != "":
			b.WriteString(approximation[r])
		default:
			base := ""
			for _, d := range norm.NFD.String(string(r)) {
				if !unicode.Is(unicode.Mn, d) {
					base += string(d)
				}
			}
			if base != "" && len(base) == utf8.RuneLen([]rune(base)[0]) && []rune(base)[0] < utf8.RuneSelf {
				b.WriteString(base)
			} else {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}

// prettify is Slug.prettify_slug.
func prettify(s string) string {
	if digitsOnlyRe.MatchString(s) {
		return ""
	}
	s = strings.ReplaceAll(s, "_", "-")
	if utf8.RuneCountInString(s) > maxLength {
		s = string([]rune(s)[:maxLength])
	}
	s = repeatedDash.ReplaceAllString(s, "-")
	s = edgeDashesRe.ReplaceAllString(s, "")
	if digitsOnlyRe.MatchString(s) {
		return ""
	}
	return s
}
