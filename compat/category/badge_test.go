package category

import (
	"strings"
	"testing"

	"app/domain/category"
)

// A hostile slug, name or colour stays inside its attribute.
func TestBadgeEscapes(t *testing.T) {
	c := category.Category{ID: 5, Name: `<b>n</b>`, Slug: `x'><script>`, Color: `F'>`, TextColor: "FFF"}
	got := Badge(c, map[int64]category.Category{5: c}, 1, "twitter")
	for _, raw := range []string{"<script>", "x'>", "<b>", "F'>"} {
		if strings.Contains(got, raw) {
			t.Errorf("badge holds raw %q: %s", raw, got)
		}
	}
	if !strings.Contains(got, `href='/c/x&#39;&gt;&lt;script&gt;/5'`) {
		t.Errorf("href not escaped: %s", got)
	}
	plain := category.Category{ID: 4, Name: "General", Slug: "general", Color: "0088CC", TextColor: "FFFFFF"}
	if want := `href='/c/general/4'`; !strings.Contains(Badge(plain, nil, 1, "twitter"), want) {
		t.Errorf("valid slug changed")
	}
}
