// Command fixture manages oracle fixture documents. Test tooling only.
//
// Subcommands:
//
//	tojson <file.yaml>   print the fixture, merged over _baseline.yaml from the
//	                     same directory, as JSON (the /disgo-oracle/seed body)
//	reset -fixture <name> -db disgo_ref|disgo_app
//	                     recreate the database from the fixture template
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"app/oracle/harness"
)

const defaultAdminPG = "postgres://postgres:disgo@127.0.0.1:55432/postgres"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fixture:", err)
		os.Exit(2)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: fixture tojson <file.yaml> | reset -fixture <name> -db <db>")
	}
	switch args[0] {
	case "tojson":
		if len(args) != 2 {
			return fmt.Errorf("usage: fixture tojson <file.yaml>")
		}
		return toJSON(args[1])
	case "reset":
		return reset(args[1:])
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

// baselineFile is merged under every fixture; see fixtures/_baseline.yaml.
const baselineFile = "_baseline.yaml"

func toJSON(path string) error {
	doc, err := loadFixture(path)
	if err != nil {
		return err
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(b))
	return err
}

// loadFixture reads a fixture and merges it over the baseline next to it.
func loadFixture(path string) (any, error) {
	doc, err := readYAML(path)
	if err != nil {
		return nil, err
	}
	base, err := readYAML(filepath.Join(filepath.Dir(path), baselineFile))
	if errors.Is(err, fs.ErrNotExist) {
		return doc, nil
	}
	if err != nil {
		return nil, err
	}
	merged := merge(base, doc)
	if m, ok := merged.(map[string]any); ok {
		if d, ok := doc.(map[string]any); ok {
			m["name"] = d["name"]
		}
	}
	return merged, nil
}

func readYAML(path string) (any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc, nil
}

// merge overlays over on base: maps merge key by key, lists concatenate
// (base first), anything else is replaced.
func merge(base, over any) any {
	switch b := base.(type) {
	case map[string]any:
		o, ok := over.(map[string]any)
		if !ok {
			break
		}
		out := make(map[string]any, len(b)+len(o))
		for k, v := range b {
			out[k] = v
		}
		for k, v := range o {
			if bv, ok := out[k]; ok {
				out[k] = merge(bv, v)
			} else {
				out[k] = v
			}
		}
		return out
	case []any:
		if o, ok := over.([]any); ok {
			return append(append([]any{}, b...), o...)
		}
	}
	if over == nil {
		return base
	}
	return over
}

func reset(args []string) error {
	fs := flag.NewFlagSet("reset", flag.ContinueOnError)
	fixture := fs.String("fixture", "", "fixture name (or snapshot)")
	db := fs.String("db", "", "target database: disgo_ref or disgo_app")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *db != "disgo_ref" && *db != "disgo_app" {
		return fmt.Errorf("-db must be disgo_ref or disgo_app, got %q", *db)
	}
	template, err := harness.TemplateFor(*fixture)
	if err != nil {
		return err
	}
	adminPG := os.Getenv("DISGO_ADMIN_PG")
	if adminPG == "" {
		adminPG = defaultAdminPG
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return harness.ResetDatabase(ctx, adminPG, *db, template)
}
