//go:build disgotest

package feature_test

import (
	"testing"

	"app/store/settings"
)

// A request reads the shared snapshot: the HTML list, which reads settings
// in the controller and the layout, loads them at most once, and later
// requests not at all while the site_settings rows are unchanged.
func TestSettingsLoadOncePerChange(t *testing.T) {
	c := listClient(t)
	settings.Forget()
	base := settings.LoadCount()
	n := func() int64 { return settings.LoadCount() - base }
	c.Get("/latest").AssertOK()
	if got := n(); got != 1 {
		t.Fatalf("first request: %d settings loads, want 1", got)
	}
	c.Get("/").AssertOK()
	c.Get("/latest.json").AssertOK()
	if got := n(); got != 1 {
		t.Fatalf("after repeat requests: %d settings loads, want 1", got)
	}
	mustExec(t, c.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at) values ('title', 1, 'Renamed forum', now(), now())`)
	c.Get("/latest").AssertOK().AssertSee("Renamed forum")
	if got := n(); got != 2 {
		t.Fatalf("after a change: %d settings loads, want 2", got)
	}
}
