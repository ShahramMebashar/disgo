package i18n

import (
	"fmt"
	"io/fs"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadRebrand reads the ordered literal {from, to} map at name in fsys
// (generated from oracle/rebrand.yaml by cmd/vendorlocales) and returns the
// function applying every replacement in order.
func LoadRebrand(fsys fs.FS, name string) (func(string) string, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	var entries []struct {
		From string `yaml:"from"`
		To   string `yaml:"to"`
	}
	if err := yaml.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return func(s string) string {
		for _, e := range entries {
			s = strings.ReplaceAll(s, e.From, e.To)
		}
		return s
	}, nil
}
