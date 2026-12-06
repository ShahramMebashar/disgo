// Command diffcheck replays the oracle corpus against reference Discourse and Disgo.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"app/database/migrations"
	"app/oracle/harness"

	"gopkg.in/yaml.v3"
)

func loadYAML[T any](path string) (T, error) {
	var v T
	raw, err := os.ReadFile(path)
	if err != nil {
		return v, err
	}
	return v, yaml.Unmarshal(raw, &v)
}

func main() {
	corpus := flag.String("corpus", "oracle/corpus", "corpus directory")
	ref := flag.String("ref", "http://127.0.0.1:9292", "reference Discourse URL")
	disgo := flag.String("disgo", "http://127.0.0.1:8000", "Disgo URL")
	pg := flag.String("pg", "postgres://postgres:disgo@127.0.0.1:55432/postgres", "admin Postgres URL")
	out := flag.String("out", "oracle-results.json", "results JSON path")
	volatile := flag.String("volatile", "oracle/volatile.yaml", "volatile columns file")
	idkeys := flag.String("idkeys", "oracle/idkeys.yaml", "id keys file")
	rebrand := flag.String("rebrand", "oracle/rebrand.yaml", "rebrand map applied to reference responses")
	flag.Parse()

	if err := run(*corpus, *ref, *disgo, *pg, *out, *volatile, *idkeys, *rebrand); err != nil {
		fmt.Fprintln(os.Stderr, "diffcheck:", err)
		os.Exit(2)
	}
}

func run(corpus, ref, disgo, pg, out, volatile, idkeys, rebrandPath string) error {
	vol, err := loadYAML[map[string][]string](volatile)
	if err != nil {
		return err
	}
	keys, err := loadYAML[map[string]string](idkeys)
	if err != nil {
		return err
	}
	rebrand, err := harness.LoadRebrand(rebrandPath)
	if err != nil {
		return err
	}
	cases, err := harness.LoadCorpus(corpus)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if err := probeTestAPI(ctx, disgo); err != nil {
		return err
	}
	cfg := withHooks(harness.Config{
		RefURL: ref, DisgoURL: disgo, AdminPG: pg, Volatile: vol, IDKeys: keys, Migrations: migrationNames(), Rebrand: rebrand,
	})
	results, runErr := harness.Run(ctx, cfg, cases)
	if results == nil {
		results = []harness.Result{}
	}
	b, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, append(b, '\n'), 0o644); err != nil {
		return err
	}
	if runErr != nil {
		return runErr
	}
	failed := 0
	for _, r := range results {
		if !r.Pass {
			failed++
			fmt.Printf("FAIL %s (%d differences)\n", r.Case, len(r.Differences))
		}
	}
	fmt.Printf("%d cases, %d failed\n", len(results), failed)
	if failed > 0 {
		os.Exit(1)
	}
	return nil
}

// withHooks adds the per-side drain, reset and settings hooks: the
// disgo-oracle plugin endpoints on the reference, /__test/* on Disgo.
func withHooks(cfg harness.Config) harness.Config {
	ref, disgo := cfg.RefURL, cfg.DisgoURL
	cfg.Drain = func(ctx context.Context, side string) error {
		// The reference drains itself (Jobs.run_immediately!).
		if side != "disgo" {
			return nil
		}
		return postOK(ctx, disgo+"/__test/drain")
	}
	cfg.Reset = func(ctx context.Context, side string) error {
		if side == "ref" {
			return postOK(ctx, ref+"/disgo-oracle/reset")
		}
		return postOK(ctx, disgo+"/__test/reset")
	}
	cfg.Settings = func(ctx context.Context, side string, values harness.Settings) error {
		if side == "ref" {
			return postJSON(ctx, ref+"/disgo-oracle/settings", values)
		}
		return postJSON(ctx, disgo+"/__test/settings", values)
	}
	return cfg
}

func migrationNames() []string {
	names := make([]string, 0, len(migrations.All))
	for _, m := range migrations.All {
		names = append(names, m.Name)
	}
	return names
}
