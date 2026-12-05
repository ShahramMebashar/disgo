// Command fixture manages oracle fixture documents. Test tooling only.
//
// Subcommands:
//
//	tojson <file.yaml>   print the fixture as JSON (the /disgo-oracle/seed body)
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fixture:", err)
		os.Exit(2)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: fixture tojson <file.yaml>")
	}
	switch args[0] {
	case "tojson":
		if len(args) != 2 {
			return fmt.Errorf("usage: fixture tojson <file.yaml>")
		}
		return toJSON(args[1])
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
