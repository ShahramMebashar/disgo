package settings

import (
	"encoding/json"
	"sync"
	"testing"
)

// basicPreload is Disgo's and the reference's siteSettings and
// themeSiteSettingOverrides on the basic fixture, decoded by key once for the
// generated per-setting tests in zz_markers_test.go.
var basicPreload = sync.OnceValues(func() (got, want map[string]json.RawMessage) {
	got, want = map[string]json.RawMessage{}, map[string]json.RawMessage{}
	v := basicValues(nil)
	client, err := ClientJSON(Defs, v, testUploads)
	if err != nil {
		panic(err)
	}
	theme, err := ThemeOverridesJSON(Defs, v, nil)
	if err != nil {
		panic(err)
	}
	for _, src := range [][2][]byte{
		{client, []byte(golden(nil, "site_settings_client_basic.json"))},
		{theme, []byte(golden(nil, "theme_site_setting_overrides_basic.json"))},
	} {
		if err := json.Unmarshal(src[0], &got); err != nil {
			panic(err)
		}
		if err := json.Unmarshal(src[1], &want); err != nil {
			panic(err)
		}
	}
	return got, want
})

func assertClientSetting(t *testing.T, name string) {
	t.Helper()
	assertPreloaded(t, name)
}

func assertThemeSetting(t *testing.T, name string) {
	t.Helper()
	d, ok := New(Defs, nil, nil).Def(name)
	if !ok || !d.Themeable {
		t.Fatalf("%s is not a themeable setting", name)
	}
	assertPreloaded(t, name)
}

func assertPreloaded(t *testing.T, name string) {
	t.Helper()
	got, want := basicPreload()
	w, ok := want[name]
	if !ok {
		t.Fatalf("%s missing from the reference preload", name)
	}
	if g := got[name]; string(g) != string(w) {
		t.Errorf("%s = %s, reference %s", name, g, w)
	}
}
