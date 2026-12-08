//go:build disgotest

package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestDrainReturnsZeroOnSyncQueue(t *testing.T) {
	tests.New(t).Post("/__test/drain", nil).AssertOK().AssertSee(`"drained":0`)
}

func TestBuildReportsTheRevision(t *testing.T) {
	tests.New(t).Get("/__test/build").AssertOK().AssertSee(`"revision":`)
}

func TestResetReturnsOK(t *testing.T) {
	tests.New(t).Post("/__test/reset", nil).AssertOK().AssertSee(`"reset":true`)
}

func TestResetKeepsDatabaseUsable(t *testing.T) {
	app := tests.New(t)
	app.Get("/srv/status").AssertOK()
	app.Post("/__test/reset", nil).AssertOK()
	app.Get("/srv/status").AssertOK().AssertSee("ok")
}

// The Disgo half of a corpus case's `settings:` overlay stores rows as
// SiteSetting.<name>= does.
func TestSettingsUpsertsSiteSettingRows(t *testing.T) {
	app := tests.New(t)
	ctx := app.Context()
	mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values ('title', 1, 'Old', now(), now())`)
	app.PostJSON("/__test/settings", map[string]any{"login_required": true, "title": "Forum", "max_tags_in_filter_list": 7}).
		AssertOK()
	app.AssertDatabaseHas("site_settings", db.Values{"name": "login_required", "data_type": 5, "value": "t"}).
		AssertDatabaseHas("site_settings", db.Values{"name": "title", "data_type": 1, "value": "Forum"}).
		AssertDatabaseHas("site_settings", db.Values{"name": "max_tags_in_filter_list", "data_type": 3, "value": "7"}).
		AssertDatabaseCount("site_settings", 3)
	app.PostJSON("/__test/settings", map[string]any{"no_such_setting": 1}).AssertStatus(422)
}
