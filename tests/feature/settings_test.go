package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	domain "app/domain/settings"
	store "app/store/settings"
	"app/tests"
)

func readGolden(t *testing.T, name string, dst any) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "domain", "settings", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if dst != nil {
		if err := json.Unmarshal(b, dst); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func mustExec(t *testing.T, ctx context.Context, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(ctx, query, args...); err != nil {
		t.Fatal(err)
	}
}

// seedBasicSettings stores the reference basic fixture's site_settings rows,
// uploads and optimized images, as captured by oracle/bin/capture-settings-keys.
func seedBasicSettings(t *testing.T, ctx context.Context) {
	t.Helper()
	var rows []struct {
		Name     string
		DataType int `json:"data_type"`
		Value    string
	}
	readGolden(t, "site_settings_rows_basic.json", &rows)
	for _, r := range rows {
		mustExec(t, ctx, `insert into site_settings (name, data_type, value, created_at, updated_at) values (?, ?, ?, now(), now())`, r.Name, r.DataType, r.Value)
	}
	var uploads map[int64]domain.Upload
	readGolden(t, "uploads_basic.json", &uploads)
	for id, u := range uploads {
		mustExec(t, ctx, `insert into uploads (id, user_id, original_filename, filesize, url, width, height, sha1, extension, created_at, updated_at)
			values (?, -1, 'f.png', 1, ?, ?, ?, md5(?), 'png', now(), now())`, id, u.URL, u.Width, u.Height, fmt.Sprint(id))
	}
	var optimized []struct {
		UploadID      int64 `json:"upload_id"`
		Width, Height int
		URL           string
	}
	readGolden(t, "optimized_images_basic.json", &optimized)
	for _, o := range optimized {
		mustExec(t, ctx, `insert into optimized_images (upload_id, width, height, url, sha1, extension, created_at, updated_at)
			values (?, ?, ?, ?, 'x', '.png', now(), now())`, o.UploadID, o.Width, o.Height, o.URL)
	}
}

func TestSettingsProviderMatchesReferenceBasic(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	seedBasicSettings(t, ctx)

	snap, err := store.Load(ctx, "http://localhost")
	if err != nil {
		t.Fatal(err)
	}
	got, err := domain.ClientJSON(domain.Defs, snap, snap)
	if err != nil {
		t.Fatal(err)
	}
	if want := readGolden(t, "site_settings_client_basic.json", nil); string(got) != string(want) {
		t.Errorf("siteSettings differs from the reference:\nwant %.400s\ngot  %.400s", want, got)
	}
	up, err := domain.UpcomingChangesJSON(domain.Defs, snap, snap.Groups)
	if err != nil {
		t.Fatal(err)
	}
	if want := readGolden(t, "upcoming_changes_basic.json", nil); string(up) != string(want) {
		t.Errorf("upcomingChanges differs from the reference:\nwant %s\ngot  %s", want, up)
	}
}

func TestSettingsProviderReadsGroupsAndThemeRows(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	mustExec(t, ctx, `insert into site_setting_groups (name, group_ids, created_at, updated_at) values ('enable_unified_new', '1|2', now(), now())`)
	mustExec(t, ctx, `insert into theme_site_settings (theme_id, name, data_type, value, created_at, updated_at) values (7, 'search_experience', 7, 'search_field', now(), now())`)

	snap, err := store.Load(ctx, "http://localhost")
	if err != nil {
		t.Fatal(err)
	}
	up, err := domain.UpcomingChangesJSON(domain.Defs, snap, snap.Groups)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]bool
	if err := json.Unmarshal(up, &m); err != nil {
		t.Fatal(err)
	}
	if m["enable_unified_new"] {
		t.Error("enable_unified_new limited to groups 1|2 must be off for anonymous")
	}

	theme, err := store.ThemeValues(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	got, err := domain.ThemeOverridesJSON(domain.Defs, snap, theme)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"enable_welcome_banner":true,"search_experience":"search_field"}`; string(got) != want {
		t.Errorf("themeSiteSettingOverrides = %s, want %s", got, want)
	}
}

func TestSettingsProviderEmptyGroupIDsMeanNoGroups(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	mustExec(t, ctx, `insert into site_setting_groups (name, group_ids, created_at, updated_at) values ('enable_unified_new', '', now(), now())`)

	snap, err := store.Load(ctx, "http://localhost")
	if err != nil {
		t.Fatal(err)
	}
	if ids := snap.Groups["enable_unified_new"]; len(ids) != 0 {
		t.Errorf("group_ids '' = %v, want none (Ruby \"\".split(\"|\") is [])", ids)
	}
	up, err := domain.UpcomingChangesJSON(domain.Defs, snap, snap.Groups)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]bool
	if err := json.Unmarshal(up, &m); err != nil {
		t.Fatal(err)
	}
	if !m["enable_unified_new"] {
		t.Error("enable_unified_new with empty group_ids must stay enabled for anonymous")
	}
}
