package emoji_test

import (
	"testing"

	"app/domain/emoji"
)

// parity:serializer:listable_topic_serializer
func TestGsubToUnicode(t *testing.T) {
	cases := map[string]string{
		"Welcome to Discourse! :wave:": "Welcome to Discourse! \U0001F44B",
		":waving_hand:t3: :wave:t3:":   "\U0001F44B\U0001F3FC :wave:t3:",
		":+1: and :thumbsup:":          "\U0001F44D and \U0001F44D",
		":nope_not_an_emoji: :tm:":     ":nope_not_an_emoji: \u2122",
		"no colons":                    "no colons",
		":heart:":                      "\u2764",
	}
	for in, want := range cases {
		if got := emoji.GsubToUnicode(in, ""); got != want {
			t.Errorf("GsubToUnicode(%q) = %q, want %q", in, got, want)
		}
	}
	if got := emoji.GsubToUnicode("a :wave: b", "smile|wave"); got != "a  b" {
		t.Errorf("denied emoji = %q", got)
	}
	if !emoji.HasCode("x :wave: y") || emoji.HasCode("x : y") {
		t.Error("HasCode")
	}
}
