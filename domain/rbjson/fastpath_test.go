package rbjson

import (
	"bytes"
	"testing"
)

// The plain-string fast path writes exactly what Go's encoder would, and
// every string the encoder would change takes the slow path.
func TestWriteStringFastPathMatchesEncoder(t *testing.T) {
	for _, s := range []string{"", "plain", "with space", "café ☃ \U0001F600", `quote"`, `back\slash`, "tab\t", "nl\n",
		"<b>&amp;</b>", "line sep", "para sep", "bad\xffutf8", "\x7f", "/slash/", "emoji :wave:"} {
		for _, html := range []bool{true, false} {
			want := goString(s, html)
			if needsEscape(s, html) {
				if bytes.Equal(want, []byte(`"`+s+`"`)) {
					t.Errorf("needsEscape(%q, %v): the encoder leaves it as is", s, html)
				}
				continue
			}
			var got bytes.Buffer
			writeString(&got, s, html)
			if !bytes.Equal(got.Bytes(), want) {
				t.Errorf("writeString(%q, %v) = %s, encoder %s", s, html, got.Bytes(), want)
			}
		}
	}
}

// Oj and the json gem write backspace and form feed as \b and \f, other
// control characters as \u00XX (checked against the pinned reference image).
func TestControlCharactersEncodeLikeOj(t *testing.T) {
	for _, html := range []bool{true, false} {
		b, err := Encode("a\bb\fc\x01d", html)
		if err != nil {
			t.Fatal(err)
		}
		if want := `"a\bb\fc\u0001d"`; string(b) != want {
			t.Errorf("html %v: got %s, want %s", html, b, want)
		}
	}
}
