package settings

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type emptyValues struct{}

func (emptyValues) Get(string) (string, bool) { return "", false }

// testUploads is the basic fixture's uploads and optimized images, served at http://localhost.
var testUploads = mustGoldenUploads()

func TestClientJSONKeyOrderMatchesReference(t *testing.T) {
	// golden: testdata/site_settings_client_keys.txt — key list captured from the reference preload (basic fixture)
	got := keysInOrder(t, mustClientJSON(t, Defs, emptyValues{}, testUploads))
	assertEqualLines(t, golden(t, "site_settings_client_keys.txt"), got)
}

func TestClientJSONSkipsThemeableAndTypesValues(t *testing.T) {
	m := clientMap(t, mustClientJSON(t, Defs, MapValues{"allow_username_in_share_links": "f"}, testUploads))
	for _, themeable := range []string{"search_experience", "enable_welcome_banner"} {
		if _, ok := m[themeable]; ok {
			t.Errorf("themeable %s in client JSON", themeable)
		}
	}
	if got := string(m["suggested_topics"]); got != "5" {
		t.Errorf("suggested_topics = %s, want JSON number 5", got)
	}
	if got := string(m["allow_username_in_share_links"]); got != "false" {
		t.Errorf("allow_username_in_share_links = %s, want false", got)
	}
}

func TestUploadSettingResolvesToURL(t *testing.T) {
	m := clientMap(t, mustClientJSON(t, Defs, emptyValues{}, testUploads))
	if got := string(m["logo"]); got != `"/images/discourse-logo-sketch.png"` {
		t.Errorf("logo = %s", got)
	}
	m = clientMap(t, mustClientJSON(t, Defs, MapValues{"logo": "8", "selectable_avatars": "1|8"}, testUploads))
	if got := string(m["logo"]); got != `"/uploads/default/original/1X/fefde1dafd8c529f488f2e7671a631f59823fd89.png"` {
		t.Errorf("logo override = %s", got)
	}
	want := `"/uploads/default/original/1X/55984b3217f6041cae0732f6a53b2df57bb4dcef.png|/uploads/default/original/1X/fefde1dafd8c529f488f2e7671a631f59823fd89.png"`
	if got := string(m["selectable_avatars"]); got != want {
		t.Errorf("selectable_avatars = %s", got)
	}
}

func TestUpcomingStableEnabledByDefault(t *testing.T) {
	on := upcomingMap(t, emptyValues{})
	if on["boards_enabled"] != true {
		t.Errorf("boards_enabled default = %v, want true", on["boards_enabled"])
	}
	off := upcomingMap(t, MapValues{"boards_enabled": "f"})
	if off["boards_enabled"] != false {
		t.Errorf("boards_enabled with DB f = %v, want false", off["boards_enabled"])
	}
}

func TestGeneratedFileIsCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "_reference", "discourse", "config", "site_settings.yml")); err != nil {
		t.Skip("no _reference/discourse checkout")
	}
	cmd := exec.Command("go", "run", "./cmd/gensettings", "-check")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gensettings -check: %v\n%s", err, out)
	}
}

func TestClientJSONMatchesReferenceBasic(t *testing.T) {
	got := mustClientJSON(t, Defs, basicValues(t), testUploads)
	assertSameJSON(t, golden(t, "site_settings_client_basic.json"), string(got))
}

func TestThemeOverridesMatchReferenceBasic(t *testing.T) {
	got, err := ThemeOverridesJSON(Defs, basicValues(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, golden(t, "theme_site_setting_overrides_basic.json"), string(got))
}

func TestThemeOverridesUseThemeRows(t *testing.T) {
	got, err := ThemeOverridesJSON(Defs, emptyValues{}, MapValues{"enable_welcome_banner": "f"})
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, `{"enable_welcome_banner":false,"search_experience":"search_icon"}`, string(got))
}

func TestUpcomingChangesMatchReferenceBasic(t *testing.T) {
	got, err := UpcomingChangesJSON(Defs, basicValues(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, golden(t, "upcoming_changes_basic.json"), string(got))
}

func TestUpcomingChangeGroupsLimitAnonymous(t *testing.T) {
	m := upcomingMapGroups(t, emptyValues{}, map[string][]int{"enable_unified_new": {1, 2}})
	if m["enable_unified_new"] != false {
		t.Errorf("enable_unified_new restricted to staff groups = %v, want false for anon", m["enable_unified_new"])
	}
	m = upcomingMapGroups(t, emptyValues{}, map[string][]int{"enable_unified_new": {4}})
	if m["enable_unified_new"] != true {
		t.Errorf("enable_unified_new restricted to anonymous_users = %v, want true", m["enable_unified_new"])
	}
	m = upcomingMapGroups(t, emptyValues{}, map[string][]int{"dashboard_improvements": {1, 2}})
	if m["dashboard_improvements"] != true {
		t.Errorf("permanent dashboard_improvements ignores groups, got %v", m["dashboard_improvements"])
	}
}

func TestUpcomingDefaultOverrideFollowsChange(t *testing.T) {
	m := clientMap(t, mustClientJSON(t, Defs, MapValues{"enable_unified_new": "f"}, testUploads))
	if got := string(m["top_menu"]); got != `"latest|new|unread|hot|categories"` {
		t.Errorf("top_menu with enable_unified_new off = %s", got)
	}
}

func TestTypedGetters(t *testing.T) {
	s := New(Defs, MapValues{"title": "Forum", "suggested_topics": "7"}, nil)
	if s.String("title") != "Forum" || s.Int("suggested_topics") != 7 || !s.Bool("allow_username_in_share_links") {
		t.Errorf("getters: %q %d %v", s.String("title"), s.Int("suggested_topics"), s.Bool("allow_username_in_share_links"))
	}
	if s.String("default_locale") != "en" {
		t.Errorf("default_locale = %q", s.String("default_locale"))
	}
}

func TestLocaleDefaultApplies(t *testing.T) {
	m := clientMap(t, mustClientJSON(t, Defs, MapValues{"default_locale": "ja"}, testUploads))
	if got := string(m["min_post_length"]); got != "8" {
		t.Errorf("min_post_length for ja = %s, want 8", got)
	}
}

func mustClientJSON(t *testing.T, defs []Def, v Values, uploads UploadURLs) []byte {
	t.Helper()
	b, err := ClientJSON(defs, v, uploads)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func keysInOrder(t *testing.T, b []byte) string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(b))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return strings.Join(keys, "\n") + "\n"
}

func assertEqualLines(t *testing.T, want, got string) {
	t.Helper()
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl {
			t.Fatalf("line %d: want %q, got %q (want %d lines, got %d)", i+1, wl, gl, len(w), len(g))
		}
	}
}

// assertSameJSON compares byte for byte, reporting the first differing key.
func assertSameJSON(t *testing.T, want, got string) {
	t.Helper()
	if want == got {
		return
	}
	wm, gm := map[string]json.RawMessage{}, map[string]json.RawMessage{}
	_ = json.Unmarshal([]byte(want), &wm)
	_ = json.Unmarshal([]byte(got), &gm)
	for k, w := range wm {
		if g, ok := gm[k]; !ok || string(g) != string(w) {
			t.Errorf("%s: want %s, got %s", k, w, g)
		}
	}
	for k, g := range gm {
		if _, ok := wm[k]; !ok {
			t.Errorf("%s: unexpected, got %s", k, g)
		}
	}
	if !t.Failed() {
		t.Errorf("same members, different encoding or order:\nwant %.300s\ngot  %.300s", want, got)
	}
}

func clientMap(t *testing.T, b []byte) map[string]json.RawMessage {
	t.Helper()
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func upcomingMap(t *testing.T, v Values) map[string]any {
	t.Helper()
	return upcomingMapGroups(t, v, nil)
}

func upcomingMapGroups(t *testing.T, v Values, groups map[string][]int) map[string]any {
	t.Helper()
	b, err := UpcomingChangesJSON(Defs, v, groups)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// golden reads testdata/name; t may be nil (package-level fixtures), then it panics.
func golden(t testing.TB, name string) string {
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		if t == nil {
			panic(err)
		}
		t.Fatal(err)
	}
	return string(b)
}

// basicValues is the basic fixture's site_settings rows.
func basicValues(t testing.TB) MapValues {
	var rows []struct{ Name, Value string }
	if err := json.Unmarshal([]byte(golden(t, "site_settings_rows_basic.json")), &rows); err != nil {
		panic(err)
	}
	v := MapValues{}
	for _, r := range rows {
		v[r.Name] = r.Value
	}
	return v
}

type goldenUploads struct {
	uploads   map[int64]Upload
	optimized map[[3]int64]string
}

func (g goldenUploads) Upload(id int64) (Upload, bool) {
	u, ok := g.uploads[id]
	return u, ok
}

func (g goldenUploads) Optimized(id int64, width, height int) (string, bool) {
	u, ok := g.optimized[[3]int64{id, int64(width), int64(height)}]
	return u, ok
}

func (goldenUploads) FullURL(url string) string { return "http://localhost" + url }

func mustGoldenUploads() goldenUploads {
	g := goldenUploads{uploads: map[int64]Upload{}, optimized: map[[3]int64]string{}}
	var ups map[int64]Upload
	var opts []struct {
		UploadID      int64 `json:"upload_id"`
		Width, Height int64
		URL           string
	}
	for name, dst := range map[string]any{"uploads_basic.json": &ups, "optimized_images_basic.json": &opts} {
		b, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(b, dst); err != nil {
			panic(err)
		}
	}
	g.uploads = ups
	for _, o := range opts {
		g.optimized[[3]int64{o.UploadID, o.Width, o.Height}] = o.URL
	}
	return g
}

// TestClientJSONEncodesLikeOj: siteSettings goes through MultiJson/Oj, which
// leaves U+2028, U+2029 and <>& raw. The golden is the title member of the
// reference preload with title set to the value below. The layout's
// escape_unicode (app/helpers/application_helper.rb:246-255) has already
// replaced U+2028 with "&#x2028;" in it, so the same step is applied here.
func TestClientJSONEncodesLikeOj(t *testing.T) {
	m := clientMap(t, mustClientJSON(t, Defs, MapValues{"title": "A\u2028B\u2029C<d>&e\"f\\g/h\u0001i\u00e9"}, testUploads))
	got := strings.ReplaceAll(`"title":`+string(m["title"]), "\u2028", "&#x2028;")
	if want := golden(t, "site_settings_title_special.txt"); got != want {
		t.Errorf("title member:\nwant %q\ngot  %q", want, got)
	}
}

func TestOjStringKeepsEscapedBackslashBeforeU2028Text(t *testing.T) {
	in := "a" + `\` + "u2028\u2028"
	b, err := encode(in, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := "\"a" + `\\` + "u2028\u2028\""; string(b) != want {
		t.Errorf("got %q, want %q", b, want)
	}
}

// A stored enum value outside its literal choices (only a direct DB write
// can make one) reads as the default: callers interpolate some enums into SQL.
func TestEnumOutsideChoicesReadsAsDefault(t *testing.T) {
	s := New(Defs, MapValues{"top_page_default_timeframe": "x_score; drop table topics; --"}, nil)
	if got := s.String("top_page_default_timeframe"); got != "yearly" {
		t.Errorf("top_page_default_timeframe = %q, want the default yearly", got)
	}
	s = New(Defs, MapValues{"top_page_default_timeframe": "weekly"}, nil)
	if got := s.String("top_page_default_timeframe"); got != "weekly" {
		t.Errorf("top_page_default_timeframe = %q, want weekly", got)
	}
}
