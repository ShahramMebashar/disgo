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
	"app/parity"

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

type config struct {
	ref, disgo, adminPG, refContainer, disgoContainer, refDB, disgoDB, tmp, stampFile string
	runs, concurrency                                                                 int
	duration, warmup, reqTimeout                                                      time.Duration
	native, quick, portForward, dbTime                                                bool
	only                                                                              map[string]bool
	merge, replace                                                                    bool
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
	flag.BoolVar(&c.portForward, "via-port-forward", false, "diagnostic: generate the load from the host through Docker's port-forward instead of the in-network bench-runner (its ~270 MB/s ceiling caps large responses; never backs a gate)")
	flag.BoolVar(&c.dbTime, "db-time", false, "profiling run: build the Disgo image with -tags disgotest and average its X-Disgo-DB-Time, X-Disgo-DB-Queries and X-Disgo-Server-Time headers per endpoint (the evidence behind each profile: line); writes bench-dbtime.json, which never backs a gate")
	only := flag.String("only", "", "comma-separated units of bench/endpoints.yaml to run (default: every endpoint)")
	flag.BoolVar(&c.merge, "merge", false, "merge into the existing results file (same commit and mode) instead of replacing it: a long gate run split into bounded steps with -only")
	flag.BoolVar(&c.replace, "replace", false, "with -merge, measure an endpoint the results already hold again; the old result stays in the file and the report")
	flag.BoolVar(&c.quick, "quick", false, "smoke run: 3 runs, 8s duration, 5s warm-up; writes bench-quick.json, which never backs a gate")
	flag.IntVar(&c.runs, "runs", bench.GateParams.Runs, "runs per endpoint (median taken)")
	flag.IntVar(&c.concurrency, "concurrency", bench.GateParams.Concurrency, "concurrent clients")
	flag.DurationVar(&c.duration, "duration", bench.GateParams.Duration, "load duration per run")
	flag.DurationVar(&c.warmup, "warmup", bench.GateParams.Warmup, "discarded warm-up per side per endpoint")
	flag.DurationVar(&c.reqTimeout, "request-timeout", 5*time.Second, "per-request timeout; a timed-out request fails the endpoint (must be well below -duration)")
	flag.StringVar(&c.adminPG, "admin-pg", "postgres://postgres:disgo@127.0.0.1:55432/postgres", "admin Postgres URL")
	flag.StringVar(&c.refContainer, "ref-container", "disgo-oracle-discourse-bench-1", "reference container name")
	flag.StringVar(&c.disgoContainer, "disgo-container", "disgo-oracle-disgo-bench-1", "containerized Disgo name")
	flag.StringVar(&c.stampFile, "stamp", "oracle/out/bench-stamp.json", "template stamp: skip database reset and restarts while the templates are unchanged")
	flag.StringVar(&c.refDB, "ref-db", "disgo_bench", "reference database")
	flag.StringVar(&c.disgoDB, "disgo-db", "disgo_app", "Disgo database")
	out := flag.String("out", "bench-results.json", "results JSON")
	report := flag.String("report", "docs/parity/bench-M1.md", "markdown report")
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
	if c.dbTime {
		if !set["out"] {
			*out = "bench-dbtime.json"
		}
		if !set["report"] {
			*report = "docs/parity/bench-dbtime-M1.md"
		}
	}
	if *only != "" {
		c.only = map[string]bool{}
		for _, u := range strings.Split(*only, ",") {
			c.only[strings.TrimSpace(u)] = true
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

// benchCommit is `git describe --always --dirty --abbrev=40`, where only
// changes outside parity.EvidenceOnly count as dirty (a split run's earlier
// step rewrites docs/parity/bench-*.md; the maintainer ticks and signs the
// plan and gate checklist), marked dirty also for untracked .go files, which describe
// misses (M0b follow-up N2).
func benchCommit() string {
	o, err := exec.Command("git", "describe", "--always", "--abbrev=40").Output()
	if err != nil {
		return ""
	}
	commit := strings.TrimSpace(string(o))
	args := []string{"diff", "--quiet", "HEAD", "--", "."}
	for _, p := range parity.EvidenceOnly() {
		args = append(args, ":(exclude)"+p)
	}
	changed := exec.Command("git", args...).Run() != nil
	if us, err := parity.UntrackedGoFiles("."); changed || err == nil && len(us) > 0 {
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

// imageTags are the Go build tags of the Disgo image: the default build,
// or the test build for a -db-time profiling run.
func (c *config) imageTags() string {
	if c.dbTime {
		return "disgotest"
	}
	return ""
}

// checkTags refuses an image built with other tags than the run needs: a
// gate run never measures the test build.
func checkTags(label, want string) error {
	if label == "<no value>" {
		label = ""
	}
	if label != want {
		return fmt.Errorf("disgo image build tags %q, want %q", label, want)
	}
	return nil
}

// buildAndVerifyImage builds the Disgo image for commit, recreates the
// container, and verifies the running container's revision and tags labels.
func buildAndVerifyImage(c *config, commit string) error {
	cmd := exec.Command("docker", "compose", "-p", "disgo-oracle", "-f", "oracle/docker-compose.yml", "--profile", "bench", "up", "-d", "--build", "disgo-bench")
	cmd.Env = append(os.Environ(), "DISGO_COMMIT="+commit, "DISGO_TAGS="+c.imageTags())
	if o, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build disgo image: %v\n%s", err, o)
	}
	if !c.portForward {
		if o, err := exec.Command("docker", append(composeArgs(), "build", "bench-runner")...).CombinedOutput(); err != nil {
			return fmt.Errorf("build bench-runner image: %v\n%s", err, o)
		}
	}
	o, err := exec.Command("docker", "inspect", "-f", `{{index .Config.Labels "org.opencontainers.image.revision"}}|{{index .Config.Labels "app.disgo.tags"}}`, c.disgoContainer).Output()
	if err != nil {
		return fmt.Errorf("inspect %s: %w", c.disgoContainer, err)
	}
	rev, tags, _ := strings.Cut(strings.TrimSpace(string(o)), "|")
	if err := checkRevision(rev, commit); err != nil {
		return err
	}
	return checkTags(tags, c.imageTags())
}

// prepareDisgo builds the native binary, or the verified container image.
func prepareDisgo(c *config, commit string) error {
	if !c.native {
		return buildAndVerifyImage(c, commit)
	}
	if o, err := exec.Command("go", "build", "-tags", c.imageTags(), "-o", c.tmp, ".").CombinedOutput(); err != nil {
		return fmt.Errorf("build disgo: %v\n%s", err, o)
	}
	return nil
}

func run(c *config, epsFile, out, report string) error {
	if c.reqTimeout <= 0 || 2*c.reqTimeout > c.duration {
		return fmt.Errorf("-request-timeout %v must be positive and at most half of -duration %v", c.reqTimeout, c.duration)
	}
	all, err := loadEndpoints(epsFile)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "disgo-bench")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	c.tmp = filepath.Join(dir, "disgo")
	eps, err := selectEndpoints(all, c.only)
	if err != nil {
		return err
	}
	res := bench.Results{GeneratedAt: time.Now().UTC().Format(time.RFC3339), Quick: c.quick, Native: c.native,
		PortForward: c.portForward && !c.native, DBTime: c.dbTime}
	res.Commit = benchCommit()
	var prev []bench.EndpointResult
	if c.merge {
		oid := func(tpl string) (uint32, error) { return templateOID(context.Background(), c.adminPG, tpl) }
		if prev, err = mergeable(out, res, c.params(), oid); err != nil {
			return err
		}
	}
	if err := checkReplace(prev, eps, c.replace); err != nil {
		return err
	}
	if err := prepareDisgo(c, res.Commit); err != nil {
		return err
	}
	ctx := context.Background()
	var measured []bench.EndpointResult
	for _, e := range eps {
		measured = append(measured, measure(ctx, c, e))
	}
	res.Endpoints = mergeResults(all, prev, measured)
	return finish(c, res, out, report)
}

// finish writes the results and the report, then fails if an endpoint
// misses the gate.
func finish(c *config, res bench.Results, out, report string) error {
	failed := 0
	for _, r := range res.Endpoints {
		if !r.Gate() {
			failed++
		}
		if r.RefRSSBytes > 0 {
			res.RefRSSBytes, res.DisgoRSSBytes = r.RefRSSBytes, r.DisgoRSSBytes
		}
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

func (c *config) params() bench.Params {
	return bench.Params{Runs: c.runs, Duration: c.duration, Concurrency: c.concurrency, Warmup: c.warmup}
}

func loadEndpoints(file string) ([]endpoint, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var eps []endpoint
	return eps, yaml.Unmarshal(b, &eps)
}

// prepareDatabases makes both databases fresh copies of e's fixture
// template (a no-op while the stamp says they are) and returns the template.
func prepareDatabases(ctx context.Context, c *config, e endpoint) (string, error) {
	if e.Method != "" && e.Method != http.MethodGet {
		return "", fmt.Errorf("only GET is benchmarked, got %s", e.Method)
	}
	tpl, err := harness.TemplateFor(e.Fixture)
	if err != nil {
		return "", err
	}
	fresh, err := templateUnchanged(ctx, c, tpl)
	if err != nil || fresh {
		return tpl, err
	}
	return tpl, resetAndRestart(ctx, c, tpl)
}

func measureInto(ctx context.Context, c *config, e endpoint, r *bench.EndpointResult) error {
	tpl, err := prepareDatabases(ctx, c, e)
	if err != nil {
		return err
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
	_, _ = c.load(ctx, e, sideRef, c.warmup)
	_, _ = c.load(ctx, e, sideDisgo, c.warmup)
	var refs, dgs []time.Duration
	var profiles []*bench.Profile
	for i := range c.runs {
		rr, err := c.load(ctx, e, sideRef, c.duration)
		if err != nil {
			return fmt.Errorf("reference run %d: %w", i+1, err)
		}
		if r.RefRSSBytes, err = bench.ContainerRSS(c.refContainer); err != nil {
			return err
		}
		dr, err := c.load(ctx, e, sideDisgo, c.duration)
		if err != nil {
			return fmt.Errorf("disgo run %d: %w", i+1, err)
		}
		profiles = append(profiles, dr.Profile)
		if r.DisgoRSSBytes, err = disgoRSS(c, cmd); err != nil {
			return err
		}
		refs, dgs = append(refs, rr.P95), append(dgs, dr.P95)
		r.RefBodyBytes, r.DisgoBodyBytes = rr.BodyBytes, dr.BodyBytes
	}
	if d := bench.BodyDivergence(r.RefBodyBytes, r.DisgoBodyBytes); d != "" {
		r.Note = strings.TrimPrefix(r.Note+"; "+d, "; ")
	}
	r.DisgoProfile = bench.MeanProfile(profiles...)
	r.RefP95, r.DisgoP95 = bench.Median(refs), bench.Median(dgs)
	r.RefP95Min, r.RefP95Max = bench.Spread(refs)
	r.DisgoP95Min, r.DisgoP95Max = bench.Spread(dgs)
	s, err := currentStamp(ctx, c, tpl)
	if err != nil {
		return err
	}
	r.Template, r.TemplateOID = tpl, s.OID
	return saveStamp(c, s)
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
