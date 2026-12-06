package parity

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestClientSettingsReadsClientFlag(t *testing.T) {
	yml := `
required:
  title:
    client: true
    default: "Discourse"
  site_description:
    default: ""
basic:
  plain_scalar: 3
  top_menu:
    client: true
    type: list
  secret_thing:
    client: false
`
	plugin := "chat:\n  chat_enabled:\n    client: true\n  title:\n    client: true\n"
	got, err := ClientSettings([]byte(yml), []byte(plugin))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"chat_enabled", "title", "top_menu"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSettingsFilesListsCoreThenPlugins(t *testing.T) {
	got, err := SettingsFiles("testdata/ref")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"config/site_settings.yml", "plugins/poll/config/settings.yml"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

// The M1 site_setting rules are the core and bundled-plugin client settings
// of the pinned reference; regenerate them with
// `go run ./cmd/parity client-settings`.
func TestM1SiteSettingRulesAreTheClientSettings(t *testing.T) {
	ref := filepath.Join("..", "_reference", "discourse")
	if _, err := os.Stat(filepath.Join(ref, "config", "site_settings.yml")); os.IsNotExist(err) {
		t.Skip("no _reference/discourse checkout")
	}
	ymls, err := ReadSettingsFiles(ref)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ClientSettings(ymls...)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := LoadMilestones("milestones.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range ms {
		if m.ID != "M1" {
			continue
		}
		for _, r := range m.Rules {
			if r.Kind == SiteSetting {
				got = append(got, r.Match)
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("M1 site_setting rules out of date (%d vs %d); run `go run ./cmd/parity client-settings`\ngot  %s\nwant %s",
			len(got), len(want), strings.Join(got, ","), strings.Join(want, ","))
	}
}
