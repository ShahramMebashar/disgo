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
	// Scope limits the entry to one rewrite pass ("locales": vendored client
	// locale bundles and server strings). Unscoped entries apply everywhere;
	// scoped ones only to their own pass, so a broad Discourse -> Disgo
	// replacement cannot touch HTML or JSON bodies.
	Scope string `yaml:"scope,omitempty"`
}

// ScopeLocales is the scope of entries for vendored locale bundles and server strings.
const ScopeLocales = "locales"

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

// Apply runs every unscoped replacement in order.
func (r Rebrand) Apply(b []byte) []byte { return r.ApplyScope(b, "") }

// ApplyScope runs, in order, every unscoped replacement plus those of scope.
func (r Rebrand) ApplyScope(b []byte, scope string) []byte {
	for _, e := range r {
		if e.Scope == "" || e.Scope == scope {
			b = bytes.ReplaceAll(b, []byte(e.From), []byte(e.To))
		}
	}
	return b
}

// ApplyString is Apply for header values.
func (r Rebrand) ApplyString(s string) string { return string(r.Apply([]byte(s))) }
