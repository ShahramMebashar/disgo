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
	got, err := ClientSettings([]byte(yml))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"title", "top_menu"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

// The M1 site_setting rules are the core client settings of the pinned
// reference; regenerate them with `go run ./cmd/parity client-settings`.
func TestM1SiteSettingRulesAreTheClientSettings(t *testing.T) {
	yml, err := os.ReadFile(filepath.Join("..", "_reference", "discourse", "config", "site_settings.yml"))
	if os.IsNotExist(err) {
		t.Skip("no _reference/discourse checkout")
	}
	if err != nil {
		t.Fatal(err)
	}
	want, err := ClientSettings(yml)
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
