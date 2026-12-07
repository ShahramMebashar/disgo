package i18n

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"app/buildinfo"
)

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"server.en.yml": {Data: []byte(`en:
  greeting: "Hello %{name}"
  only_en: "English only"
  powered_by_html: 'Powered by <a href="https://www.discourse.org">Discourse</a>'
  topics:
    zero: "No topics"
    one: "1 topic"
    other: "%{count} topics"
  nested:
    key: "deep"
`)},
		"server.de.yml": {Data: []byte(`de:
  greeting: "Hallo %{name}"
  topics:
    one: "1 Thema"
    other: "%{count} Themen"
`)},
	}
}

func rebrand(s string) string {
	s = strings.ReplaceAll(s, `<a href="https://www.discourse.org">Discourse</a>`, `<a href="`+buildinfo.ProjectURL+`">Disgo</a>`)
	return strings.ReplaceAll(s, "Discourse", "Disgo")
}

func TestI18nFallbackAndPlural(t *testing.T) {
	b, err := Load(testFS(), rebrand)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		locale, key string
		args        map[string]any
		want        string
	}{
		{"de", "greeting", map[string]any{"name": "Ada"}, "Hallo Ada"},
		{"de", "only_en", nil, "English only"},
		{"de", "nested.key", nil, "deep"},
		{"xx", "greeting", map[string]any{"name": "Bo"}, "Hello Bo"},
		{"de", "topics", map[string]any{"count": 1}, "1 Thema"},
		{"de", "topics", map[string]any{"count": 2}, "2 Themen"},
		{"de", "topics", map[string]any{"count": 0}, "0 Themen"},
		{"en", "topics", map[string]any{"count": 0}, "No topics"},
		{"en", "topics", map[string]any{"count": 1}, "1 topic"},
		{"en", "topics", map[string]any{"count": 7}, "7 topics"},
		{"en", "missing.key", nil, "Translation missing: en.missing.key"},
	}
	for _, c := range cases {
		if got := b.T(c.locale, c.key, c.args); got != c.want {
			t.Errorf("T(%s, %s, %v) = %q, want %q", c.locale, c.key, c.args, got, c.want)
		}
	}
}

func TestServerStringsRebranded(t *testing.T) {
	b, err := Load(testFS(), rebrand)
	if err != nil {
		t.Fatal(err)
	}
	got := b.T("en", "powered_by_html", nil)
	if strings.Contains(got, "Discourse") || !strings.Contains(got, "Disgo") {
		t.Fatalf("not rebranded: %q", got)
	}
}

func TestLocalesListsLoadedFiles(t *testing.T) {
	b, err := Load(testFS(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(b.Locales(), ","); got != "de,en" {
		t.Fatalf("got %q", got)
	}
}

func TestRebrandTreePreservesNonStringValues(t *testing.T) {
	fsys := fstest.MapFS{"server.en.yml": {Data: []byte(`en:
  n: 3
  flag: true
  list:
    - "Discourse one"
    - 2
    - sub: "Discourse two"
`)}}
	b, err := Load(fsys, rebrand)
	if err != nil {
		t.Fatal(err)
	}
	m := b.trees["en"]
	if m["n"] != 3 || m["flag"] != true {
		t.Fatalf("scalars lost: %#v", m)
	}
	list, _ := m["list"].([]any)
	if len(list) != 3 || list[0] != "Disgo one" || list[1] != 2 || list[2].(map[string]any)["sub"] != "Disgo two" {
		t.Fatalf("list: %#v", m["list"])
	}
}

// I18n.l(time, format: :date_only) in the list's activity column.
func TestLocalizeDateOnly(t *testing.T) {
	b, err := Load(fstest.MapFS{"server.en.yml": {Data: []byte(`en:
  date:
    month_names: [~, January, February, March, April, May, June, July, August, September, October, November, December]
  time:
    formats:
      date_only: "%B %-d, %Y"
      short: "%m-%d-%Y"
`)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 5, 17, 30, 0, 0, time.UTC)
	if got := b.L("en", at, "date_only"); got != "December 5, 2026" {
		t.Errorf("date_only = %q", got)
	}
	if got := b.L("de", at, "short"); got != "12-05-2026" {
		t.Errorf("short (fallback) = %q", got)
	}
}

func TestLLongFormatHourMinute(t *testing.T) {
	b, err := Load(fstest.MapFS{"server.en.yml": {Data: []byte(`en:
  date:
    month_names: [~, January, February, March, April, May, June, July, August, September, October, November, December]
  time:
    formats:
      long: "%B %-d, %Y, %l:%M%P"
`)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 7, 18, 0, 37, 0, time.UTC)
	if got := b.L("en", at, "long"); got != "December 7, 2026,  6:00pm" {
		t.Errorf("long = %q", got)
	}
	if got := b.L("en", at.Add(-12*time.Hour), "long"); got != "December 7, 2026,  6:00am" {
		t.Errorf("long am = %q", got)
	}
}
