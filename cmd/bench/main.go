// Command bench runs the Spec §9 per-endpoint p95 gate: Disgo against the reference Discourse.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"app/oracle/bench"
	"app/oracle/harness"

	"gopkg.in/yaml.v3"
)

type endpoint struct {
	Unit    string `yaml:"unit"`
	Method  string `yaml:"method"`
	Path    string `yaml:"path"`
	Fixture string `yaml:"fixture"`
}

type config struct {
	ref, disgo, adminPG, refContainer, refDB, disgoDB, tmp string
	runs, concurrency                                      int
	duration, warmup                                       time.Duration
}

func main() {
	var c config
	eps := flag.String("endpoints", "bench/endpoints.yaml", "endpoints file")
	flag.StringVar(&c.ref, "ref", "http://127.0.0.1:9393", "reference base URL")
	flag.StringVar(&c.disgo, "disgo", "http://localhost:8000", "Disgo base URL (host must be allowed; 127.0.0.1 gets 400)")
	flag.IntVar(&c.runs, "runs", 5, "runs per endpoint (median taken)")
	flag.IntVar(&c.concurrency, "concurrency", 16, "concurrent clients")
	flag.DurationVar(&c.duration, "duration", 20*time.Second, "load duration per run")
	flag.DurationVar(&c.warmup, "warmup", 2*time.Second, "discarded warm-up per side per endpoint")
	flag.StringVar(&c.adminPG, "admin-pg", "postgres://postgres:disgo@127.0.0.1:55432/postgres", "admin Postgres URL")
	flag.StringVar(&c.refContainer, "ref-container", "disgo-oracle-discourse-bench-1", "reference container name")
	flag.StringVar(&c.refDB, "ref-db", "disgo_bench", "reference database")
	flag.StringVar(&c.disgoDB, "disgo-db", "disgo_app", "Disgo database")
	out := flag.String("out", "bench-results.json", "results JSON")
	report := flag.String("report", "docs/parity/bench-M0b.md", "markdown report")
	flag.Parse()
	if err := run(&c, *eps, *out, *report); err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}

func run(c *config, epsFile, out, report string) error {
	b, err := os.ReadFile(epsFile)
	if err != nil {
		return err
	}
	var eps []endpoint
	if err := yaml.Unmarshal(b, &eps); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "disgo-bench")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	c.tmp = filepath.Join(dir, "disgo")
	if o, err := exec.Command("go", "build", "-o", c.tmp, ".").CombinedOutput(); err != nil {
		return fmt.Errorf("build disgo: %v\n%s", err, o)
	}
	ctx := context.Background()
	res := bench.Results{}
	for _, e := range eps {
		if e.Method != "" && e.Method != http.MethodGet {
			return fmt.Errorf("%s: only GET is benchmarked", e.Unit)
		}
		r, ref, dg, err := measure(ctx, c, e)
		if err != nil {
			return fmt.Errorf("%s: %w", e.Unit, err)
		}
		res.Endpoints = append(res.Endpoints, r)
		res.RefRSSBytes, res.DisgoRSSBytes = ref, dg
	}
	if err := writeJSON(out, res); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(report), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(report, []byte(render(c, res)), 0o644); err != nil {
		return err
	}
	for _, r := range res.Endpoints {
		if !r.Pass {
			return fmt.Errorf("gate failed: %s: disgo p95 %v > ref p95 %v", r.Unit, r.DisgoP95, r.RefP95)
		}
	}
	return nil
}

// measure resets both databases from the fixture template, restarts both
// servers, warms up, then takes the median p95 over c.runs interleaved runs.
func measure(ctx context.Context, c *config, e endpoint) (bench.EndpointResult, uint64, uint64, error) {
	r := bench.EndpointResult{Unit: e.Unit}
	tpl, err := harness.TemplateFor(e.Fixture)
	if err != nil {
		return r, 0, 0, err
	}
	for _, db := range []string{c.refDB, c.disgoDB} {
		if err := harness.ResetDatabase(ctx, c.adminPG, db, tpl); err != nil {
			return r, 0, 0, fmt.Errorf("reset %s: %w", db, err)
		}
	}
	if o, err := exec.Command("docker", "restart", c.refContainer).CombinedOutput(); err != nil {
		return r, 0, 0, fmt.Errorf("restart %s: %v\n%s", c.refContainer, err, o)
	}
	cmd, err := startDisgo(c)
	if err != nil {
		return r, 0, 0, err
	}
	defer func() { _ = cmd.Process.Signal(syscall.SIGTERM); _ = cmd.Wait() }()
	refURL, disgoURL := strings.TrimRight(c.ref, "/")+e.Path, strings.TrimRight(c.disgo, "/")+e.Path
	for _, u := range []string{refURL, disgoURL} {
		if err := waitOK(ctx, u, 5*time.Minute); err != nil {
			return r, 0, 0, err
		}
	}
	bench.Load(ctx, refURL, c.concurrency, c.warmup)
	bench.Load(ctx, disgoURL, c.concurrency, c.warmup)
	var refs, dgs []time.Duration
	var refRSS, dgRSS uint64
	for i := range c.runs {
		rp, err := bench.P95(bench.Load(ctx, refURL, c.concurrency, c.duration))
		if err != nil {
			return r, 0, 0, fmt.Errorf("reference run %d: %w", i+1, err)
		}
		if refRSS, err = bench.ContainerRSS(c.refContainer); err != nil {
			return r, 0, 0, err
		}
		dp, err := bench.P95(bench.Load(ctx, disgoURL, c.concurrency, c.duration))
		if err != nil {
			return r, 0, 0, fmt.Errorf("disgo run %d: %w", i+1, err)
		}
		if dgRSS, err = bench.ProcessRSS(cmd.Process.Pid); err != nil {
			return r, 0, 0, err
		}
		refs, dgs = append(refs, rp), append(dgs, dp)
	}
	r.RefP95, r.DisgoP95 = bench.Median(refs), bench.Median(dgs)
	r.Pass = bench.Passes(r.RefP95, r.DisgoP95)
	r.Note = fmt.Sprintf("median of %d runs, %d clients, %v each", c.runs, c.concurrency, c.duration)
	return r, refRSS, dgRSS, nil
}

func startDisgo(c *config) (*exec.Cmd, error) {
	u, err := url.Parse(c.disgo)
	if err != nil {
		return nil, err
	}
	pgu, err := url.Parse(c.adminPG)
	if err != nil {
		return nil, err
	}
	pgu.Path = "/" + c.disgoDB
	cmd := exec.Command(c.tmp)
	cmd.Env = append(os.Environ(), "DATABASE_URL="+pgu.String(), "SERVER_PORT="+u.Port(), "APP_DEBUG=false", "APP_ENV=production")
	cmd.Stdout, cmd.Stderr = nil, os.Stderr
	return cmd, cmd.Start()
}

func waitOK(ctx context.Context, u string, d time.Duration) error {
	var last error
	for range int(d / time.Second) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			err = fmt.Errorf("status %d", resp.StatusCode)
		}
		last = err
		time.Sleep(time.Second)
	}
	return fmt.Errorf("%s not ready after %v: %w", u, d, last)
}

func writeJSON(path string, res bench.Results) error {
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func render(c *config, res bench.Results) string {
	var sb strings.Builder
	sb.WriteString("# M0b benchmark\n\n")
	fmt.Fprintf(&sb, "Gate: Disgo p95 <= reference p95 (+3%% band), median of %d runs, %d clients, %v per run.\n", c.runs, c.concurrency, c.duration)
	sb.WriteString("Reference: official configuration (Sidekiq on, default workers, oracle plugin off).\n\n")
	sb.WriteString("| Unit | Ref p95 | Disgo p95 | Pass |\n|---|---|---|---|\n")
	for _, r := range res.Endpoints {
		fmt.Fprintf(&sb, "| `%s` | %v | %v | %v |\n", r.Unit, r.RefP95, r.DisgoP95, r.Pass)
	}
	fmt.Fprintf(&sb, "\nRSS: reference %.1f MiB (container: pitchfork workers + sidekiq), Disgo %.1f MiB (server process).\n",
		float64(res.RefRSSBytes)/(1<<20), float64(res.DisgoRSSBytes)/(1<<20))
	return sb.String()
}
