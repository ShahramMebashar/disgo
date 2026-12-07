// Package emoji is the part of Discourse's Emoji model that turns :code:
// emoji in plain text into Unicode.
//
// Derived from Discourse (GPLv2): app/models/emoji.rb (gsub_emoji_to_unicode,
// lookup_unicode, replacement_code).
package emoji

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	data "app/resources/emoji"
)

// fitzpatrickScale is Emoji::FITZPATRICK_SCALE.
var fitzpatrickScale = []rune{0x1f3fb, 0x1f3fc, 0x1f3fd, 0x1f3fe, 0x1f3ff}

// codeRe is Emoji::EMOJI_CODE_REGEXP.
var codeRe = regexp.MustCompile(`:([\w\-+]+(?::t\d)?):`)

// titleCodeRe is ListableTopicSerializer#include_unicode_title?'s pattern.
var titleCodeRe = regexp.MustCompile(`:[\w\-+]+:`)

var reverseMap = sync.OnceValue(loadReverseMap)

// loadReverseMap is lookup_unicode's @reverse_map: every standard emoji's
// Unicode, its skin tones for tonable emojis and its aliases.
func loadReverseMap() map[string]string {
	var db []struct{ Name, Code string }
	var tonable []string
	var aliases map[string][]string
	for name, dst := range map[string]any{"emojis.json": &db, "tonable_emojis.json": &tonable, "aliases.json": &aliases} {
		raw, err := data.Files.ReadFile(name)
		if err != nil {
			panic(err) // embedded at build time
		}
		if err := json.Unmarshal(raw, dst); err != nil {
			panic(err)
		}
	}
	m := make(map[string]string, len(db)*2)
	for _, e := range db {
		if e.Name == "tm" {
			continue
		}
		code := replacementCode(e.Code)
		m[e.Name] = code
		if !slices.Contains(tonable, e.Name) {
			continue
		}
		for i, scale := range fitzpatrickScale {
			cps := []rune(code)
			if len(cps) > 1 && cps[1] == 0xfe0f {
				cps = slices.Delete(cps, 1, 2)
			}
			cps = slices.Insert(cps, min(1, len(cps)), scale)
			m[e.Name+":t"+strconv.Itoa(i+2)] = string(cps)
		}
	}
	for key, names := range aliases {
		code, ok := m[key]
		if !ok {
			continue
		}
		for _, n := range names {
			m[n] = code
		}
	}
	return m
}

// replacementCode is Emoji.replacement_code: hyphen-separated hex code points.
func replacementCode(code string) string {
	var b strings.Builder
	for _, h := range strings.Split(code, "-") {
		n, _ := strconv.ParseInt(h, 16, 32)
		b.WriteRune(rune(n))
	}
	return b.String()
}

// HasCode is include_unicode_title?: the text holds a :code:.
func HasCode(s string) bool { return strings.Count(s, ":") >= 2 && titleCodeRe.MatchString(s) }

// GsubToUnicode is Emoji.gsub_emoji_to_unicode: each :code: of a standard
// emoji becomes its Unicode; a code on denyList (emoji_deny_list, pipe
// separated) becomes "", an unknown one stays.
func GsubToUnicode(s, denyList string) string {
	if !strings.Contains(s, ":") {
		return s
	}
	denied := strings.Split(denyList, "|")
	return codeRe.ReplaceAllStringFunc(s, func(match string) string {
		name := match[1 : len(match)-1]
		if denyList != "" && slices.Contains(denied, name) {
			return ""
		}
		if code, ok := reverseMap()[name]; ok {
			return code
		}
		return match
	})
}
