package category

import (
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestDescriptionTextAndExcerpt(t *testing.T) {
	c := Category{Description: ptr(`<p>Fish &amp; chips <img src="x.png"> don’t "mix" <b>well</b></p>`)}
	want := "Fish &amp; chips  don’t &quot;mix&quot; well"
	if got := *c.DescriptionText(); got != want {
		t.Errorf("description_text = %q, want %q", got, want)
	}
	long := Category{Description: ptr("<p>" + strings.Repeat("word ", 100) + "</p>")}
	got := *long.DescriptionExcerpt()
	if !strings.HasSuffix(got, "&hellip;") || len([]rune(strings.TrimSuffix(got, "&hellip;"))) > excerptLength {
		t.Errorf("excerpt not truncated at %d: %q", excerptLength, got)
	}
	if (Category{}).DescriptionText() != nil || (Category{}).DescriptionExcerpt() != nil {
		t.Error("no description, no text")
	}
}

func TestTopicURL(t *testing.T) {
	if got := (Category{}).TopicURL(); got != "/t/" {
		t.Errorf("no topic: %q", got)
	}
	if got := (Category{TopicID: ptr(int64(3)), TopicSlug: ptr("about-general")}).TopicURL(); got != "/t/about-general/3" {
		t.Errorf("topic url %q", got)
	}
}
