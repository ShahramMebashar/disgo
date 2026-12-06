package parity

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// SettingsFiles lists the setting definition files of a reference tree,
// relative to it: core config/site_settings.yml, then every bundled plugin's
// config/settings.yml in directory order (SiteSetting load order).
func SettingsFiles(refRoot string) ([]string, error) {
	files := []string{"config/site_settings.yml"}
	plugins, err := filepath.Glob(filepath.Join(refRoot, "plugins", "*", "config", "settings.yml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(plugins)
	for _, p := range plugins {
		rel, err := filepath.Rel(refRoot, p)
		if err != nil {
			return nil, err
		}
		files = append(files, filepath.ToSlash(rel))
	}
	return files, nil
}

// ReadSettingsFiles reads every file of SettingsFiles.
func ReadSettingsFiles(refRoot string) ([][]byte, error) {
	files, err := SettingsFiles(refRoot)
	if err != nil {
		return nil, err
	}
	out := make([][]byte, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(refRoot, f))
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// ClientSettings returns, sorted and deduplicated, the settings of Discourse
// settings files (area -> name -> scalar default or a map) flagged
// `client: true`, i.e. those serialized to the Ember app in siteSettings
// (lib/site_setting_extension.rb client_settings). The milestone rule language
// matches unit ids only, so M1 lists these explicitly.
func ClientSettings(ymls ...[]byte) ([]string, error) {
	seen := map[string]bool{}
	for _, yml := range ymls {
		var areas map[string]map[string]any
		if err := yaml.Unmarshal(yml, &areas); err != nil {
			return nil, fmt.Errorf("site settings: %w", err)
		}
		for _, settings := range areas {
			for name, v := range settings {
				if m, ok := v.(map[string]any); ok && m["client"] == true {
					seen[name] = true
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, nil
}
