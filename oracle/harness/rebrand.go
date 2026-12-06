package harness

import (
	"bytes"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// RebrandEntry is one literal replacement of oracle/rebrand.yaml.
type RebrandEntry struct {
	From   string `yaml:"from"`
	To     string `yaml:"to"`
	Source string `yaml:"source"` // file:line in _reference/discourse that emits From
	// Assets marks entries the vendored-asset rebrand pass also applies to .js/.css.
	Assets bool `yaml:"assets,omitempty"`
}

// Rebrand is the ordered rebrand map applied to reference responses before
// diffing: the reference always says "Discourse", Disgo never does.
type Rebrand []RebrandEntry

// LoadRebrand reads and validates a rebrand map.
func LoadRebrand(path string) (Rebrand, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Rebrand
	if err := yaml.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for i, e := range r {
		if e.From == "" || e.Source == "" {
			return nil, fmt.Errorf("%s: entry %d (%q) needs from and source", path, i, e.From)
		}
	}
	return r, nil
}

// Apply runs every replacement in order.
func (r Rebrand) Apply(b []byte) []byte {
	for _, e := range r {
		b = bytes.ReplaceAll(b, []byte(e.From), []byte(e.To))
	}
	return b
}

// ApplyString is Apply for header values.
func (r Rebrand) ApplyString(s string) string { return string(r.Apply([]byte(s))) }
