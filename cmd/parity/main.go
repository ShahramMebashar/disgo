// Command parity maintains the Discourse parity inventory and enforces milestone order.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"app/parity"

	"gopkg.in/yaml.v3"
)

const usage = "usage: parity inventory|report|check|gate|client-settings [flags]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "inventory":
		err = inventory(os.Args[2:])
	case "report":
		err = report(os.Args[2:])
	case "check":
		err = check(os.Args[2:])
	case "gate":
		err = gate(os.Args[2:])
	case "client-settings":
		err = clientSettings(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "parity:", err)
		os.Exit(1)
	}
}

func inventory(args []string) error {
	fs := flag.NewFlagSet("inventory", flag.ExitOnError)
	ref := fs.String("ref", "_reference/discourse", "Discourse reference tree")
	routes := fs.String("routes", "parity/sources/routes.json", "routes.json")
	units := fs.String("units", "parity/units", "units directory")
	ms := fs.String("milestones", "parity/milestones.yaml", "milestones file")
	_ = fs.Parse(args) // ExitOnError
	return parity.RunInventory(*ref, *routes, *units, *ms)
}

// clientSettings prints the M1 site_setting rules: one per core setting flagged
// `client: true`. Paste the output over M1's site_setting rules in
// parity/milestones.yaml; parity tests fail while they are out of date.
func clientSettings(args []string) error {
	fs := flag.NewFlagSet("client-settings", flag.ExitOnError)
	ref := fs.String("ref", "_reference/discourse", "Discourse reference tree")
	_ = fs.Parse(args) // ExitOnError
	yml, err := os.ReadFile(filepath.Join(*ref, "config", "site_settings.yml"))
	if err != nil {
		return err
	}
	names, err := parity.ClientSettings(yml)
	if err != nil {
		return err
	}
	for _, n := range names {
		fmt.Printf("    - {kind: site_setting, match: %s}\n", n)
	}
	return nil
}

type state struct {
	root, msFile string
	benchJSON    string
	us           []parity.Unit
	ms           []parity.Milestone
	ev           parity.Evidence
	write        bool
}

func load(name string, args []string) (*state, error) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	root := fs.String("root", ".", "repo root")
	units := fs.String("units", "parity/units", "units directory (relative to root)")
	msf := fs.String("milestones", "parity/milestones.yaml", "milestones file (relative to root)")
	tj := fs.String("test-json", "", "go test -json output")
	oj := fs.String("oracle-json", "", "oracle results JSON")
	corpus := fs.String("corpus", "oracle/corpus", "oracle corpus directory (relative to root)")
	bj := fs.String("bench-json", "", "bench results JSON (optional for report/check; required for gate)")
	w := fs.Bool("write", false, "write PROGRESS.md")
	_ = fs.Parse(args) // ExitOnError
	if *tj == "" || *oj == "" {
		return nil, fmt.Errorf("-test-json and -oracle-json are required")
	}
	s := &state{root: *root, msFile: filepath.Join(*root, *msf), benchJSON: *bj, write: *w}
	var err error
	if s.us, err = parity.LoadUnits(filepath.Join(*root, *units)); err != nil {
		return nil, err
	}
	if s.ms, err = parity.LoadMilestones(s.msFile); err != nil {
		return nil, err
	}
	s.us = parity.Assign(s.us, s.ms)
	s.ev, err = parity.LoadEvidence(*root, *tj, *oj, filepath.Join(*root, *corpus))
	if err == nil && *bj != "" {
		err = s.ev.AddBenchFile(*bj)
	}
	return s, err
}

func (s *state) progress() string { return filepath.Join(s.root, "PROGRESS.md") }

func report(args []string) error {
	s, err := load("report", args)
	if err != nil {
		return err
	}
	out := parity.Report(s.us, s.ms, s.ev)
	if s.write {
		return os.WriteFile(s.progress(), []byte(out), 0o644)
	}
	fmt.Print(out)
	return nil
}

func check(args []string) error {
	s, err := load("check", args)
	if err != nil {
		return err
	}
	ps := parity.Check(s.us, s.ms, s.ev, s.root)
	for _, p := range ps {
		fmt.Fprintln(os.Stderr, p)
	}
	n := len(ps)
	if b, err := os.ReadFile(s.progress()); err != nil || string(b) != parity.Report(s.us, s.ms, s.ev) {
		fmt.Fprintln(os.Stderr, "PROGRESS.md is out of date: run `go run ./cmd/parity report -write`")
		n++
	}
	if n > 0 {
		return fmt.Errorf("%d problem(s)", n)
	}
	return nil
}

func gate(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: parity gate <milestone> [flags]")
	}
	id := args[0]
	s, err := load("gate", args[1:])
	if err != nil {
		return err
	}
	// The gate needs bench evidence from this exact code: HEAD, clean tree, every endpoint.
	if s.benchJSON == "" {
		return fmt.Errorf("-bench-json is required for gate (run `make bench` at HEAD on a clean tree)")
	}
	if err := parity.BenchFresh(s.root, s.benchJSON, filepath.Join(s.root, "bench", "endpoints.yaml")); err != nil {
		return err
	}
	next, rep, err := parity.Gate(id, s.us, s.ms, s.ev, s.root)
	if err != nil {
		return err
	}
	var tag string
	for _, m := range s.ms {
		if m.ID == id {
			tag = m.Tag
		}
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(next); err != nil {
		return err
	}
	b := buf.Bytes()
	docs := filepath.Join(s.root, "docs", "parity", id+".md")
	if err := os.MkdirAll(filepath.Dir(docs), 0o755); err != nil {
		return err
	}
	idx := filepath.Join(s.root, "docs", "superpowers", "plans", "README.md")
	progress := parity.Report(s.us, next, s.ev)
	for _, p := range [][2]string{{docs, rep}, {idx, parity.PlansIndex(next)}, {s.progress(), progress}, {s.msFile, string(b)}} {
		if err := os.WriteFile(p[0], []byte(p[1]), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("git tag -s %s -m %q\n", tag, id)
	return nil
}
