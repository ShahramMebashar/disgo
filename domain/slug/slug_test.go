package slug_test

import (
	"testing"

	"app/domain/slug"
)

// Slug.for with the default ascii method, as the anon fixture's titles slug.
func TestFor(t *testing.T) {
	for in, want := range map[string]string{
		"Profiles test thread with several authors":          "profiles-test-thread-with-several-authors",
		"<script>alert('title')</script> escaping in titles": "script-alert-title-script-escaping-in-titles",
		"Family emoji 👨‍👩‍👧 joined with ZWJ":                 "family-emoji-joined-with-zwj",
		"عنوان باللغة العربية لاختبار النص من اليمين":        "topic",
		"Café crème :smile: déjà vu":                         "cafe-creme-deja-vu",
		"Straße & Æsir":                                      "strasse-aesir",
		"2024":                                               "topic",
		"First Like":                                         "first-like",
		"under_score -- dashes":                              "under-score-dashes",
	} {
		if got := slug.For(in, "topic"); got != want {
			t.Errorf("For(%q) = %q, want %q", in, got, want)
		}
	}
	if got := slug.For("", "-"); got != "-" {
		t.Errorf("blank = %q", got)
	}
}
