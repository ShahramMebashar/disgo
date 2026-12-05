// Command fixture manages oracle fixture documents. Test tooling only.
//
// Subcommands:
//
//	tojson <file.yaml>   print the fixture as JSON (the /disgo-oracle/seed body)
//	reset -fixture <name> -db disgo_ref|disgo_app
//	                     recreate the database from the fixture template
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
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

func toJSON(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(b))
	return err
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
