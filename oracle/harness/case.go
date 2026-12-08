// Package harness is the differential test harness comparing the reference
// Discourse with Disgo. Test tooling only.
package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Request is the HTTP request replayed against both apps.
type Request struct {
	Method  string            `yaml:"method"`
	Path    string            `yaml:"path"`
	Body    string            `yaml:"body"`
	Headers map[string]string `yaml:"headers"`
}

// Compare selects which parts of the responses and database are compared.
type Compare struct {
	Status  bool     `yaml:"status"`
	Headers []string `yaml:"headers"`
	Body    string   `yaml:"body"` // json | text | html | html+preload | js | none
	DB      bool     `yaml:"db"`
	// VolatileHeaders are compared headers whose value depends on the
	// environment the reference was set up in, not on the request: an
	// HTTP date there is compared as "<http-date>" (its format only). Each
	// use needs a comment in the case saying why.
	VolatileHeaders []string `yaml:"volatile_headers"`
}

// Case is one oracle corpus entry.
type Case struct {
	ID      string   `yaml:"id"`
	Units   []string `yaml:"units"`
	Expect  string   `yaml:"expect"`  // match (default) | mismatch
	Fixture string   `yaml:"fixture"` // template name; default snapshot
	// Settings are site setting overrides applied on both sides after the
	// template reset and before the request (Config.Settings).
	Settings Settings `yaml:"settings"`
	// WarmRef are reference paths fetched (GET, as a browser) after the reset
	// and before the request: the reference compiles stylesheets only while
	// rendering a page, so a fresh container 404s them until then.
	WarmRef []string `yaml:"warm_ref"`
	// Before are requests replayed against each side, in order, before the
	// compared request (a repeat of it, to reach a cache, or a rate limit).
	Before  []Request `yaml:"before"`
	Request Request   `yaml:"request"`
	Compare Compare   `yaml:"compare"`
	// RefStatus is the status the reference must answer (0: any). A match
	// case that compares no body or database needs it unless the reference
	// answers 2xx or 3xx: two identical errors would otherwise pass vacuously.
	RefStatus int `yaml:"ref_status"`
	// DisgoStatus is the status Disgo must answer (0: any). A pin that does
	// not hold fails the case even when it expects a mismatch, so a
	// negative control cannot pass on an error page.
	DisgoStatus int `yaml:"disgo_status"`
}

// LoadCorpus reads every *.yaml/*.yml under dir (one case per file).
func LoadCorpus(dir string) ([]Case, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && (strings.HasSuffix(p, ".yaml") || strings.HasSuffix(p, ".yml")) {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	seen := map[string]string{}
	var cases []Case
	for _, f := range files {
		c, err := loadCase(f)
		if err != nil {
			return nil, err
		}
		if prev, ok := seen[c.ID]; ok {
			return nil, fmt.Errorf("duplicate case id %q in %s and %s", c.ID, prev, f)
		}
		seen[c.ID] = f
		cases = append(cases, c)
	}
	return cases, nil
}

// loadCase parses and validates one case file, applying defaults.
func loadCase(f string) (Case, error) {
	var c Case
	raw, err := os.ReadFile(f)
	if err != nil {
		return c, err
	}
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return c, fmt.Errorf("%s: %w", f, err)
	}
	if c.ID == "" {
		return c, fmt.Errorf("%s: missing id", f)
	}
	if len(c.Units) == 0 {
		return c, fmt.Errorf("%s: case %q has empty units", f, c.ID)
	}
	if c.Fixture == "" {
		c.Fixture = "snapshot"
	}
	if _, err := TemplateFor(c.Fixture); err != nil {
		return c, fmt.Errorf("%s: %w", f, err)
	}
	if err := validateCase(f, &c); err != nil {
		return c, err
	}
	if c.Request.Method == "" {
		c.Request.Method = "GET"
	}
	for i := range c.Before {
		if c.Before[i].Method == "" {
			c.Before[i].Method = "GET"
		}
	}
	return c, nil
}

// validateCase applies the expect default and checks expect and compare.
func validateCase(f string, c *Case) error {
	if c.Expect == "" {
		c.Expect = "match"
	}
	if c.Expect != "match" && c.Expect != "mismatch" {
		return fmt.Errorf("%s: invalid expect %q", f, c.Expect)
	}
	switch c.Compare.Body {
	case "", "json", "text", "html", "html+preload", "js", "none":
	default:
		return fmt.Errorf("%s: invalid compare.body %q", f, c.Compare.Body)
	}
	for _, p := range c.WarmRef {
		if !strings.HasPrefix(p, "/") {
			return fmt.Errorf("%s: warm_ref path %q must start with /", f, p)
		}
	}
	cmp := c.Compare
	if !cmp.Status && len(cmp.Headers) == 0 && (cmp.Body == "" || cmp.Body == "none") && !cmp.DB {
		return fmt.Errorf("%s: case %q compares nothing", f, c.ID)
	}
	return nil
}

// CorpusSHA256 fingerprints the corpus in dir: every case file's path
// (relative, slash-separated) and contents, in path order.
func CorpusSHA256(dir string) (string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (strings.HasSuffix(p, ".yaml") || strings.HasSuffix(p, ".yml")) {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		rel, _ := filepath.Rel(dir, f)
		h.Write(fmt.Appendf(nil, "%s\x00%d\x00", filepath.ToSlash(rel), len(b)))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ResultsFile is what cmd/diffcheck writes: the results stamped with the
// commit they stand for (parity.TreeCommit), the commit the Disgo binary
// reported, and the corpus they ran.
type ResultsFile struct {
	Commit       string   `json:"commit"`
	DisgoCommit  string   `json:"disgo_commit"`
	CorpusSHA256 string   `json:"corpus_sha256"`
	Results      []Result `json:"results"`
}
