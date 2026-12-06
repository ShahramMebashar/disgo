package parity

import (
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"
)

// ClientSettings returns, sorted, the settings of a Discourse settings file
// (config/site_settings.yml layout: area -> name -> scalar default or a map)
// flagged `client: true`, i.e. those serialized to the Ember app in
// siteSettings (lib/site_setting_extension.rb client_settings). The milestone
// rule language matches unit ids only, so M1 lists these explicitly.
func ClientSettings(yml []byte) ([]string, error) {
	var areas map[string]map[string]any
	if err := yaml.Unmarshal(yml, &areas); err != nil {
		return nil, fmt.Errorf("site settings: %w", err)
	}
	var out []string
	for _, settings := range areas {
		for name, v := range settings {
			if m, ok := v.(map[string]any); ok && m["client"] == true {
				out = append(out, name)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}
