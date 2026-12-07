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
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"app/oracle/bench"
	"app/oracle/harness"
	"app/parity"

	"github.com/jackc/pgx/v5"
	"gopkg.in/yaml.v3"
)

type endpoint struct {
	Unit    string `yaml:"unit"`
	Method  string `yaml:"method"`
	Path    string `yaml:"path"`
	Fixture string `yaml:"fixture"`
	// Profile records the DB-time share and dominant cost; required for
	// endpoints below the 10x target (spec §9).
	Profile string `yaml:"profile"`
	// UserAgent is sent identically to both sides. Unset, an HTML endpoint
	// (no .json extension) gets browserUA, so both sides render the page a
	// browser sees (the Go client's own user agent is a crawler to the
	// reference); a JSON endpoint keeps Go's default.
	UserAgent string `yaml:"user_agent"`
}

// browserUA is a current desktop Chrome.
const browserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36"

// header is what every benchmarked request of e carries, on both sides.
func (e endpoint) header() http.Header {
	ua := e.UserAgent
	if ua == "" && path.Ext(strings.SplitN(e.Path, "?", 2)[0]) != ".json" {
		ua = browserUA
	}
	if ua == "" {
		return nil
	}
	return http.Header{"User-Agent": {ua}}
}

// load runs one side's load for e; both sides go through it, so they send
// the same headers.
func (c *config) load(ctx context.Context, e endpoint, u string, d time.Duration) []bench.Sample {
	return bench.Load(ctx, u, e.header(), c.concurrency, d, c.reqTimeout)
}

type config struct {
	ref, disgo, adminPG, refContainer, disgoContainer, refDB, disgoDB, tmp, stampFile string
	runs, concurrency                                                                 int
	duration, warmup, reqTimeout                                                      time.Duration
	native, quick                                                                     bool
}

const (
	defaultDisgo       = "http://localhost:8100" // containerized Disgo behind the Docker port-forward
	defaultDisgoNative = "http://localhost:8000" // native process; TrustHosts under production needs Host localhost
	// Quick mode: a fast smoke run that never backs a gate.
	quickRuns     = 3
	quickDuration = 8 * time.Second
	quickWarmup   = 5 * time.Second
)

func main() {
	var c config
	eps := flag.String("endpoints", "bench/endpoints.yaml", "endpoints file")
	flag.StringVar(&c.ref, "ref", "http://localhost:9393", "reference base URL")
	flag.StringVar(&c.disgo, "disgo", "", "Disgo base URL (default "+defaultDisgo+", the containerized Disgo; with -disgo-native "+defaultDisgoNative+"; use localhost: TrustHosts under APP_ENV=production answers 400 to 127.0.0.1)")
	flag.BoolVar(&c.native, "disgo-native", false, "run Disgo as a native process instead of the container (biased: reference goes through Docker's port-forward, Disgo does not)")
	flag.BoolVar(&c.quick, "quick", false, "smoke run: 3 runs, 8s duration, 5s warm-up; writes bench-quick.json, which never backs a gate")
	flag.IntVar(&c.runs, "runs", 5, "runs per endpoint (median taken)")
	flag.IntVar(&c.concurrency, "concurrency", 16, "concurrent clients")
	flag.DurationVar(&c.duration, "duration", 20*time.Second, "load duration per run")
	flag.DurationVar(&c.warmup, "warmup", 10*time.Second, "discarded warm-up per side per endpoint")
	flag.DurationVar(&c.reqTimeout, "request-timeout", 5*time.Second, "per-request timeout; a timed-out request fails the endpoint (must be well below -duration)")
	flag.StringVar(&c.adminPG, "admin-pg", "postgres://postgres:disgo@127.0.0.1:55432/postgres", "admin Postgres URL")
	flag.StringVar(&c.refContainer, "ref-container", "disgo-oracle-discourse-bench-1", "reference container name")
	flag.StringVar(&c.disgoContainer, "disgo-container", "disgo-oracle-disgo-bench-1", "containerized Disgo name")
	flag.StringVar(&c.stampFile, "stamp", "oracle/out/bench-stamp.json", "template stamp: skip database reset and restarts while the templates are unchanged")
	flag.StringVar(&c.refDB, "ref-db", "disgo_bench", "reference database")
	flag.StringVar(&c.disgoDB, "disgo-db", "disgo_app", "Disgo database")
	out := flag.String("out", "bench-results.json", "results JSON")
	report := flag.String("report", "docs/parity/bench-M0b.md", "markdown report")
	flag.Parse()
	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if c.quick {
		c.runs, c.duration, c.warmup = quickRuns, quickDuration, quickWarmup
		if !set["request-timeout"] {
			c.reqTimeout = 3 * time.Second // at most half of the 8s quick duration
		}
		if !set["out"] {
			*out = "bench-quick.json"
		}
		if !set["report"] {
			*report = "bench-quick.md"
		}
	}
	if c.disgo == "" {
		c.disgo = defaultDisgo
		if c.native {
			c.disgo = defaultDisgoNative
		}
	}
	if err := run(&c, *eps, *out, *report); err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}

// benchCommit is `git describe --always --dirty --abbrev=40`, marked dirty
// also for untracked .go files, which describe misses (M0b follow-up N2).
func benchCommit() string {
	o, err := exec.Command("git", "describe", "--always", "--dirty", "--abbrev=40").Output()
	if err != nil {
		return ""
	}
	commit := strings.TrimSpace(string(o))
	if us, err := parity.UntrackedGoFiles("."); err == nil && len(us) > 0 && !strings.HasSuffix(commit, "-dirty") {
		commit += "-dirty"
	}
	return commit
}

// checkRevision refuses an image whose revision label differs from the commit
// the results will record.
func checkRevision(label, commit string) error {
	if commit == "" || label != commit {
		return fmt.Errorf("disgo image revision %q does not match bench commit %q: rebuild with `docker compose -p disgo-oracle -f oracle/docker-compose.yml --profile bench up -d --build disgo-bench`", label, commit)
	}
	return nil
}

// buildAndVerifyImage builds the Disgo image for commit, recreates the
// container, and verifies the running container's revision label.
func buildAndVerifyImage(c *config, commit string) error {
	cmd := exec.Command("docker", "compose", "-p", "disgo-oracle", "-f", "oracle/docker-compose.yml", "--profile", "bench", "up", "-d", "--build", "disgo-bench")
	cmd.Env = append(os.Environ(), "DISGO_COMMIT="+commit)
	if o, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build disgo image: %v\n%s", err, o)
	}
	o, err := exec.Command("docker", "inspect", "-f", `{{index .Config.Labels "org.opencontainers.image.revision"}}`, c.disgoContainer).Output()
	if err != nil {
		return fmt.Errorf("inspect %s: %w", c.disgoContainer, err)
	}
	return checkRevision(strings.TrimSpace(string(o)), commit)
}

// prepareDisgo builds the native binary, or the verified container image.
func prepareDisgo(c *config, commit string) error {
	if !c.native {
		return buildAndVerifyImage(c, commit)
	}
	if o, err := exec.Command("go", "build", "-o", c.tmp, ".").CombinedOutput(); err != nil {
		return fmt.Errorf("build disgo: %v\n%s", err, o)
	}
	return nil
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
	res := bench.Results{GeneratedAt: time.Now().UTC().Format(time.RFC3339), Quick: c.quick, Native: c.native}
	res.Commit = benchCommit()
	if err := prepareDisgo(c, res.Commit); err != nil {
		return err
	}
	ctx := context.Background()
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
	r := bench.EndpointResult{Unit: e.Unit, Profile: strings.TrimSpace(e.Profile)}
	if err := measureInto(ctx, c, e, &r); err != nil {
		r.RefP95, r.DisgoP95, r.Pass = 0, 0, false
		r.Note = err.Error()
		return r
	}
	r.Speedup = bench.Speedup(r.RefP95, r.DisgoP95)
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
	fresh, err := templateUnchanged(ctx, c, tpl)
	if err != nil {
		return err
	}
	if !fresh {
		if err := resetAndRestart(ctx, c, tpl); err != nil {
			return err
		}
	}
	cmd, exited, stop, err := maybeStartNative(c)
	if err != nil {
		return err
	}
	defer stop()
	refURL, disgoURL := strings.TrimRight(c.ref, "/")+e.Path, strings.TrimRight(c.disgo, "/")+e.Path
	if err := waitOK(ctx, refURL, 5*time.Minute, nil); err != nil {
		return err
	}
	if err := waitOK(ctx, disgoURL, 5*time.Minute, exited); err != nil {
		return err
	}
	c.load(ctx, e, refURL, c.warmup)
	c.load(ctx, e, disgoURL, c.warmup)
	var refs, dgs []time.Duration
	for i := range c.runs {
		rp, err := bench.P95(c.load(ctx, e, refURL, c.duration))
		if err != nil {
			return fmt.Errorf("reference run %d: %w", i+1, err)
		}
		if r.RefRSSBytes, err = bench.ContainerRSS(c.refContainer); err != nil {
			return err
		}
		dp, err := bench.P95(c.load(ctx, e, disgoURL, c.duration))
		if err != nil {
			return fmt.Errorf("disgo run %d: %w", i+1, err)
		}
		if r.DisgoRSSBytes, err = disgoRSS(c, cmd); err != nil {
			return err
		}
		refs, dgs = append(refs, rp), append(dgs, dp)
	}
	r.RefP95, r.DisgoP95 = bench.Median(refs), bench.Median(dgs)
	return saveStamp(c, stampFor(ctx, c, tpl))
}

// maybeStartNative starts the native Disgo in -disgo-native mode; otherwise
// the container is already up and exited never closes. stop is always safe to call.
func maybeStartNative(c *config) (cmd *exec.Cmd, exited <-chan struct{}, stop func(), err error) {
	if !c.native {
		return nil, make(<-chan struct{}), func() {}, nil
	}
	cmd, exited, err = startDisgo(c)
	if err != nil {
		return nil, nil, nil, err
	}
	return cmd, exited, func() { _ = cmd.Process.Signal(syscall.SIGTERM); <-exited }, nil
}

func disgoRSS(c *config, cmd *exec.Cmd) (uint64, error) {
	if c.native {
		return bench.ProcessRSS(cmd.Process.Pid)
	}
	return bench.ContainerRSS(c.disgoContainer)
}

// resetAndRestart recreates both databases from tpl and restarts the
// containers so no pool or cache outlives the dropped database.
func resetAndRestart(ctx context.Context, c *config, tpl string) error {
	_ = os.Remove(c.stampFile) // a failure below must not leave a stamp for a half-reset state
	for _, db := range []string{c.refDB, c.disgoDB} {
		if err := harness.ResetDatabase(ctx, c.adminPG, db, tpl); err != nil {
			return fmt.Errorf("reset %s: %w", db, err)
		}
	}
	names := []string{c.refContainer}
	if !c.native {
		names = append(names, c.disgoContainer)
	}
	if o, err := exec.Command("docker", append([]string{"restart"}, names...)...).CombinedOutput(); err != nil {
		return fmt.Errorf("restart %v: %v: %s", names, err, o)
	}
	return nil
}

// stamp records the template the databases were last reset from.
type stamp struct {
	Template string `json:"template"`
	OID      uint32 `json:"oid"`
	Native   bool   `json:"native"`
}

// sameStamp reports whether a recorded stamp still describes want: same
// template name and the template database was not rebuilt (same pg_database OID).
func sameStamp(have, want stamp) bool {
	return want.OID != 0 && have == want
}

func templateOID(ctx context.Context, adminPG, tpl string) (uint32, error) {
	conn, err := pgx.Connect(ctx, adminPG)
	if err != nil {
		return 0, fmt.Errorf("admin pg: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var oid uint32
	if err := conn.QueryRow(ctx, "SELECT oid FROM pg_database WHERE datname = $1", tpl).Scan(&oid); err != nil {
		return 0, fmt.Errorf("template %s: %w", tpl, err)
	}
	return oid, nil
}

func stampFor(ctx context.Context, c *config, tpl string) stamp {
	oid, _ := templateOID(ctx, c.adminPG, tpl)
	return stamp{Template: tpl, OID: oid, Native: c.native}
}

func containerRunning(name string) bool {
	o, err := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", name).Output()
	return err == nil && strings.TrimSpace(string(o)) == "true"
}

// templateUnchanged reports whether the reset and restarts can be skipped:
// the template (name and OID) is the one the databases were last reset from,
// and the containers are still up. Benchmarked endpoints are read-only GETs.
func templateUnchanged(ctx context.Context, c *config, tpl string) (bool, error) {
	want := stamp{Template: tpl, Native: c.native}
	var err error
	if want.OID, err = templateOID(ctx, c.adminPG, tpl); err != nil {
		return false, err
	}
	b, err := os.ReadFile(c.stampFile)
	if err != nil {
		return false, nil
	}
	var have stamp
	if json.Unmarshal(b, &have) != nil || !sameStamp(have, want) {
		return false, nil
	}
	if !containerRunning(c.refContainer) || (!c.native && !containerRunning(c.disgoContainer)) {
		return false, nil
	}
	return true, nil
}

func saveStamp(c *config, s stamp) error {
	if err := os.MkdirAll(filepath.Dir(c.stampFile), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(c.stampFile, b, 0o644)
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
	title, mode := "# M1 benchmark\n\n", "in-network (containerized Disgo and the reference behind the same Docker port-forward)"
	if res.Native {
		mode = "native (biased)"
	}
	if res.Quick {
		title = "# M1 benchmark (QUICK: smoke run, never backs a gate)\n\n"
	}
	sb.WriteString(title)
	fmt.Fprintf(&sb, "Commit `%s`, generated %s.\n\n", res.Commit, res.GeneratedAt)
	fmt.Fprintf(&sb, "Mode: %s.\n\n", mode)
	fmt.Fprintf(&sb, "Gate (spec §9, ADR 0006): Disgo p95 x 2 <= reference p95 (+3%% band) is the blocking floor; 10x is the target, and an endpoint below 10x must carry a profile. Median of %d runs, %d clients, %v per run, %v warm-up per side.\n", c.runs, c.concurrency, c.duration, c.warmup)
	sb.WriteString("Reference: official configuration (Sidekiq on, default workers, oracle plugin off).\n\n")
	sb.WriteString("| Unit | Ref p95 | Disgo p95 | Speedup | Gate | Ref RSS | Disgo RSS | Profile | Note |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range res.Endpoints {
		fmt.Fprintf(&sb, "| `%s` | %v | %v | %.1fx | %v | %.1f MiB | %.1f MiB | %s | %s |\n", r.Unit, r.RefP95, r.DisgoP95, r.Speedup, r.Gate(),
			float64(r.RefRSSBytes)/(1<<20), float64(r.DisgoRSSBytes)/(1<<20), cell(r.Profile), cell(r.Note))
	}
	sb.WriteString("\nRSS: reference = whole container (pitchfork workers + sidekiq); Disgo = ")
	if res.Native {
		sb.WriteString("server process.\n\n")
	} else {
		sb.WriteString("whole container.\n\n")
	}
	sb.WriteString("## Measurement caveats\n\n")
	if res.Native {
		sb.WriteString("- Native mode: the reference runs behind Docker's port-forward (and a VM on macOS) while Disgo runs natively on loopback. This inflates reference latency and so flatters Disgo; native results never back a gate.\n")
	} else {
		sb.WriteString("- Both sides are measured from the host through Docker's port-forward, in the same compose network and against the same Postgres.\n")
	}
	sb.WriteString("- The load generator shares the host with both sides.\n")
	sb.WriteString("\n## How this benchmark runs\n\n")
	sb.WriteString("The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. `make bench-quick` is a smoke run. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the gate run requires it.\n")
	return sb.String()
}

func cell(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "/"), "\n", " ") }
