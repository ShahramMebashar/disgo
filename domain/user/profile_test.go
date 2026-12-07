package user_test

import (
	"slices"
	"testing"

	"app/domain/user"
)

func TestWebsiteName(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.example.com/zoe":   "example.com/zoe",
		"http://example.org":            "example.org",
		"example.com":                   "", // no host
		"https://exämple.com/x":         "", // URI() raises: non-ASCII
		"https://example.com/a b":       "", // URI() raises: a space
		"https://example.com/<x>":       "",
		"https://example.com/%E2%9C%93": "example.com/%E2%9C%93",
		"":                              "",
	} {
		if got := user.WebsiteName(in); got != want {
			t.Errorf("WebsiteName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBio(t *testing.T) {
	cooked := `<p><strong>Hi</strong> &amp; <a href="https://example.com">site</a></p>`
	if got := user.BioExcerpt(&cooked, true); got == nil || *got != `Hi &amp; <a href="https://example.com">site</a>` {
		t.Errorf("trusted BioExcerpt = %v", got)
	}
	if got := user.BioExcerpt(&cooked, false); got == nil || *got != `Hi &amp; site` {
		t.Errorf("untrusted BioExcerpt = %v", got)
	}
	if got := user.BioProcessed(&cooked, false); got == nil || *got != `<p><strong>Hi</strong> &amp; site</p>` {
		t.Errorf("untrusted BioProcessed = %v", got)
	}
	if got := user.BioSummary(&cooked, true); got != "Hi & site" {
		t.Errorf("BioSummary = %q", got)
	}
	if user.BioExcerpt(nil, true) != nil || user.BioSummary(nil, true) != "" {
		t.Error("no bio, no excerpt")
	}
}

// user_actions#index's filter and paging params as Ruby reads them.
func TestActivityParams(t *testing.T) {
	cases := map[string][]int{"": nil, "4,5": {4, 5}, "4,,x5": {4, 0, 0}, "4,5,": {4, 5}, " 6": {6}}
	for in, want := range cases {
		if got := user.ActionTypes(in); !slices.Equal(got, want) {
			t.Errorf("ActionTypes(%q) = %v, want %v", in, got, want)
		}
	}
	if off, lim := user.StreamPage("-3", "", false); off != 0 || lim != 30 {
		t.Errorf("defaults = %d, %d", off, lim)
	}
	if off, lim := user.StreamPage("30", "500", true); off != 30 || lim != 100 {
		t.Errorf("max = %d, %d", off, lim)
	}
	if want := []int{1, 4, 5, 12, 13, 15, 16, 17}; !slices.Equal(user.PublicActionTypes(), want) {
		t.Errorf("PublicActionTypes = %v", user.PublicActionTypes())
	}
}
