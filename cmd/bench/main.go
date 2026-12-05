// Command bench runs the Spec §9 per-endpoint p95 gate: Disgo against the reference Discourse.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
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
	duration, warmup, reqTimeout                           time.Duration
}

func main() {
	var c config
	eps := flag.String("endpoints", "bench/endpoints.yaml", "endpoints file")
	flag.StringVar(&c.ref, "ref", "http://127.0.0.1:9393", "reference base URL")
	flag.StringVar(&c.disgo, "disgo", "http://localhost:8000", "Disgo base URL (use localhost: TrustHosts under APP_ENV=production answers 400 to 127.0.0.1)")
	flag.IntVar(&c.runs, "runs", 5, "runs per endpoint (median taken)")
	flag.IntVar(&c.concurrency, "concurrency", 16, "concurrent clients")
	flag.DurationVar(&c.duration, "duration", 20*time.Second, "load duration per run")
	flag.DurationVar(&c.warmup, "warmup", 10*time.Second, "discarded warm-up per side per endpoint")
	flag.DurationVar(&c.reqTimeout, "request-timeout", 5*time.Second, "per-request timeout; a timed-out request fails the endpoint (must be well below -duration)")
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
	if c.reqTimeout <= 0 || 2*c.reqTimeout > c.duration {
		return fmt.Errorf("-request-timeout %v must be positive and at most half of -duration %v", c.reqTimeout, c.duration)
	}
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
	res := bench.Results{GeneratedAt: time.Now().UTC().Format(time.RFC3339)}
	if o, err := exec.Command("git", "describe", "--always", "--dirty", "--abbrev=40").Output(); err == nil {
		res.Commit = strings.TrimSpace(string(o))
	}
	failed := 0
	for _, e := range eps {
		r := measure(ctx, c, e)
		if !r.Gate() {
			failed++
		}
		if r.RefRSSBytes > 0 {
			res.RefRSSBytes, res.DisgoRSSBytes = r.RefRSSBytes, r.DisgoRSSBytes
		}
		res.Endpoints = append(res.Endpoints, r)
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
	if failed > 0 {
		return fmt.Errorf("gate failed for %d endpoint(s); see %s", failed, out)
	}
	return nil
}

// measure resets both databases from the fixture template, restarts both
// servers, warms up, then takes the median p95 over c.runs interleaved runs.
// A failure is recorded in the result (Pass=false, Note) rather than returned.
func measure(ctx context.Context, c *config, e endpoint) bench.EndpointResult {
	r := bench.EndpointResult{Unit: e.Unit}
	if err := measureInto(ctx, c, e, &r); err != nil {
		r.RefP95, r.DisgoP95, r.Pass = 0, 0, false
		r.Note = err.Error()
		return r
	}
	r.Pass = r.Gate()
	r.Note = fmt.Sprintf("median of %d runs, %d clients, %v each", c.runs, c.concurrency, c.duration)
	return r
}

func measureInto(ctx context.Context, c *config, e endpoint, r *bench.EndpointResult) error {
	if e.Method != "" && e.Method != http.MethodGet {
		return fmt.Errorf("only GET is benchmarked, got %s", e.Method)
	}
	tpl, err := harness.TemplateFor(e.Fixture)
	if err != nil {
		return err
	}
	for _, db := range []string{c.refDB, c.disgoDB} {
		if err := harness.ResetDatabase(ctx, c.adminPG, db, tpl); err != nil {
			return fmt.Errorf("reset %s: %w", db, err)
		}
	}
	if o, err := exec.Command("docker", "restart", c.refContainer).CombinedOutput(); err != nil {
		return fmt.Errorf("restart %s: %v: %s", c.refContainer, err, o)
	}
	cmd, exited, err := startDisgo(c)
	if err != nil {
		return err
	}
	defer func() { _ = cmd.Process.Signal(syscall.SIGTERM); <-exited }()
	refURL, disgoURL := strings.TrimRight(c.ref, "/")+e.Path, strings.TrimRight(c.disgo, "/")+e.Path
	if err := waitOK(ctx, refURL, 5*time.Minute, nil); err != nil {
		return err
	}
	if err := waitOK(ctx, disgoURL, 5*time.Minute, exited); err != nil {
		return err
	}
	bench.Load(ctx, refURL, c.concurrency, c.warmup, c.reqTimeout)
	bench.Load(ctx, disgoURL, c.concurrency, c.warmup, c.reqTimeout)
	var refs, dgs []time.Duration
	for i := range c.runs {
		rp, err := bench.P95(bench.Load(ctx, refURL, c.concurrency, c.duration, c.reqTimeout))
		if err != nil {
			return fmt.Errorf("reference run %d: %w", i+1, err)
		}
		if r.RefRSSBytes, err = bench.ContainerRSS(c.refContainer); err != nil {
			return err
		}
		dp, err := bench.P95(bench.Load(ctx, disgoURL, c.concurrency, c.duration, c.reqTimeout))
		if err != nil {
			return fmt.Errorf("disgo run %d: %w", i+1, err)
		}
		if r.DisgoRSSBytes, err = bench.ProcessRSS(cmd.Process.Pid); err != nil {
			return err
		}
		refs, dgs = append(refs, rp), append(dgs, dp)
	}
	r.RefP95, r.DisgoP95 = bench.Median(refs), bench.Median(dgs)
	return nil
}

// startDisgo refuses to run when the port is already served, then starts the
// binary; exited is closed after the process has been reaped.
func startDisgo(c *config) (*exec.Cmd, <-chan struct{}, error) {
	u, err := url.Parse(c.disgo)
	if err != nil {
		return nil, nil, err
	}
	pgu, err := url.Parse(c.adminPG)
	if err != nil {
		return nil, nil, err
	}
	pgu.Path = "/" + c.disgoDB
	if conn, err := net.DialTimeout("tcp", "127.0.0.1:"+u.Port(), time.Second); err == nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("port %s already in use; refusing to benchmark a stray listener", u.Port())
	}
	cmd := exec.Command(c.tmp)
	cmd.Env = append(os.Environ(), "DATABASE_URL="+pgu.String(), "SERVER_PORT="+u.Port(), "APP_DEBUG=false", "APP_ENV=production")
	cmd.Stdout, cmd.Stderr = nil, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	return cmd, exited, nil
}

// waitOK polls u until it answers 200. exited (optional) aborts the wait when
// the process serving u dies.
func waitOK(ctx context.Context, u string, d time.Duration, exited <-chan struct{}) error {
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	deadline := time.After(d)
	var last error
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			err = fmt.Errorf("status %d", resp.StatusCode)
		}
		last = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-exited:
			return fmt.Errorf("%s: server process exited before becoming ready (last: %v)", u, last)
		case <-deadline:
			return fmt.Errorf("%s not ready after %v: %w", u, d, last)
		case <-time.After(time.Second):
		}
	}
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
	fmt.Fprintf(&sb, "Commit `%s`, generated %s.\n\n", res.Commit, res.GeneratedAt)
	fmt.Fprintf(&sb, "Gate: Disgo p95 <= reference p95 (+3%% band), median of %d runs, %d clients, %v per run, %v warm-up per side.\n", c.runs, c.concurrency, c.duration, c.warmup)
	sb.WriteString("Reference: official configuration (Sidekiq on, default workers, oracle plugin off).\n\n")
	sb.WriteString("| Unit | Ref p95 | Disgo p95 | Pass | Ref RSS | Disgo RSS | Note |\n|---|---|---|---|---|---|---|\n")
	for _, r := range res.Endpoints {
		fmt.Fprintf(&sb, "| `%s` | %v | %v | %v | %.1f MiB | %.1f MiB | %s |\n", r.Unit, r.RefP95, r.DisgoP95, r.Gate(),
			float64(r.RefRSSBytes)/(1<<20), float64(r.DisgoRSSBytes)/(1<<20), strings.ReplaceAll(r.Note, "|", "/"))
	}
	sb.WriteString("\nRSS: reference = whole container (pitchfork workers + sidekiq); Disgo = server process.\n\n")
	sb.WriteString("## Measurement caveats\n\n")
	sb.WriteString("- The reference runs behind Docker's port-forward (and a VM on macOS) while Disgo runs natively on loopback. This inflates reference latency and so flatters Disgo.\n")
	sb.WriteString("- The load generator shares the host with both sides.\n")
	sb.WriteString("- Running Disgo inside the same Docker network is planned for M1.\n")
	sb.WriteString("\n## How this benchmark runs\n\n")
	sb.WriteString("The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the M0b gate run requires it.\n")
	return sb.String()
}
