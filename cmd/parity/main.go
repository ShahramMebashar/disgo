// Command parity maintains the Discourse parity inventory and enforces milestone order.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"app/parity"

	"gopkg.in/yaml.v3"
)

const usage = "usage: parity inventory|report|check|gate|client-settings|commit|test|stamp [flags]"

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
	case "commit":
		err = commit()
	case "test":
		err = testJSON(os.Args[2:])
	case "stamp":
		err = stamp(os.Args[2:])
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

// clientSettings prints the M1 site_setting rules: one per core or bundled-plugin setting flagged
// `client: true`. Paste the output over M1's site_setting rules in
// parity/milestones.yaml; parity tests fail while they are out of date.
func clientSettings(args []string) error {
	fs := flag.NewFlagSet("client-settings", flag.ExitOnError)
	ref := fs.String("ref", "_reference/discourse", "Discourse reference tree")
	_ = fs.Parse(args) // ExitOnError
	ymls, err := parity.ReadSettingsFiles(*ref)
	if err != nil {
		return err
	}
	names, err := parity.ClientSettings(ymls...)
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
	e2eJSON      string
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
	ej := fs.String("e2e-json", "", "stamped Playwright JSON report from oracle/bin/e2e (required for gate)")
	w := fs.Bool("write", false, "write PROGRESS.md")
	_ = fs.Parse(args) // ExitOnError
	if *tj == "" || *oj == "" {
		return nil, fmt.Errorf("-test-json and -oracle-json are required")
	}
	s := &state{root: *root, msFile: filepath.Join(*root, *msf), benchJSON: *bj, e2eJSON: *ej, write: *w}
	var err error
	if s.us, err = parity.LoadUnits(filepath.Join(*root, *units)); err != nil {
		return nil, err
	}
	if s.ms, err = parity.LoadMilestones(s.msFile); err != nil {
		return nil, err
	}
	s.us = parity.Assign(s.us, s.ms)
	s.ev, err = parity.LoadEvidence(*root, *tj, *oj, filepath.Join(*root, *corpus))
	if err != nil {
		return s, err
	}
	// Evidence stands for one commit and corpus: stale results never count.
	stale, err := s.ev.Stale(*root, filepath.Join(*root, *corpus))
	if err != nil {
		return s, err
	}
	if len(stale) > 0 {
		return s, fmt.Errorf("stale evidence:\n  %s", strings.Join(stale, "\n  "))
	}
	if *bj != "" {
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

// gateEvidence checks the evidence only the gate needs, from this exact
// code: the bench run (HEAD, clean tree, every endpoint; re-runs listed) and
// the e2e report.
func (s *state) gateEvidence() error {
	if s.benchJSON == "" {
		return fmt.Errorf("-bench-json is required for gate (run `make bench` at HEAD on a clean tree)")
	}
	if err := parity.BenchFresh(s.root, s.benchJSON, filepath.Join(s.root, "bench", "endpoints.yaml")); err != nil {
		return err
	}
	replaced, err := parity.BenchReplaced(s.benchJSON)
	if err != nil {
		return err
	}
	for _, r := range replaced {
		fmt.Println(r)
	}
	if s.e2eJSON == "" {
		return fmt.Errorf("-e2e-json is required for gate (run `make ci-e2e` at HEAD)")
	}
	summary, err := parity.E2EFresh(s.root, s.e2eJSON)
	if err != nil {
		return err
	}
	fmt.Println(summary)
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
	if err := s.gateEvidence(); err != nil {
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

// commit prints parity.TreeCommit: the commit evidence produced now stands
// for (build Disgo with it: -X app/buildinfo.Commit).
func commit() error {
	c, err := parity.TreeCommit(".")
	if err != nil {
		return err
	}
	fmt.Println(c)
	return nil
}

// testJSON runs `go test -json <args>` into -out, first line the stamp
// event (parity.StampAction). The tree must not change during the run.
func testJSON(args []string) error {
	fs := flag.NewFlagSet("test", flag.ExitOnError)
	out := fs.String("out", "test.json", "go test -json output file")
	_ = fs.Parse(args) // ExitOnError
	before, err := parity.TreeCommit(".")
	if err != nil {
		return err
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := fmt.Fprintf(f, "{\"Action\":%q,\"Output\":%q}\n", parity.StampAction, before); err != nil {
		return err
	}
	cmd := exec.Command("go", append([]string{"test", "-json"}, fs.Args()...)...)
	cmd.Stdout, cmd.Stderr = f, os.Stderr
	runErr := cmd.Run()
	if after, err := parity.TreeCommit("."); err != nil || after != before {
		return fmt.Errorf("the tree changed during the test run (%s, now %s %v)", before, after, err)
	}
	return runErr
}

// stamp wraps a JSON report (-in) with the commit it stands for (-commit,
// taken when the run began) into -out; the tree must still be at that commit.
func stamp(args []string) error {
	fs := flag.NewFlagSet("stamp", flag.ExitOnError)
	c := fs.String("commit", "", "commit the run stands for (`parity commit` before it began)")
	in := fs.String("in", "", "JSON report")
	out := fs.String("out", "", "stamped output file")
	_ = fs.Parse(args) // ExitOnError
	now, err := parity.TreeCommit(".")
	if err != nil {
		return err
	}
	if *c == "" || now != *c {
		return fmt.Errorf("the tree is %s, the run began at %q: not stamping", now, *c)
	}
	b, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	if !json.Valid(b) {
		return fmt.Errorf("%s is not JSON", *in)
	}
	return os.WriteFile(*out, fmt.Appendf(nil, "{\"commit\":%q,\"report\":%s}\n", *c, b), 0o644)
}
