package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"app/oracle/bench"
)

// The two sides of every measurement.
const (
	sideRef   = "ref"
	sideDisgo = "disgo"
)

// In-network base URLs: the compose service names, which the bench-runner
// container resolves on the compose network.
const (
	refInNetwork   = "http://discourse-bench:3000"
	disgoInNetwork = "http://disgo-bench:8000"
)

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

// target is where a side's load goes and the headers it carries. In-network,
// the Host header is the one the host-side URL sends (localhost:9393,
// localhost:8100), so TrustHosts, the reference's hostname and both anon
// cache keys see what a port-forwarded request shows them.
func (c *config) target(e endpoint, side string) (string, http.Header) {
	base, inNetwork := c.ref, refInNetwork
	if side == sideDisgo {
		base, inNetwork = c.disgo, disgoInNetwork
	}
	h := e.header()
	if !c.hostLoad() {
		if h == nil {
			h = http.Header{}
		}
		if u, err := url.Parse(base); err == nil {
			h.Set("Host", u.Host)
		}
		base = inNetwork
	}
	return strings.TrimRight(base, "/") + e.Path, h
}

// hostLoad: the load comes from the host (the -via-port-forward and native
// diagnostics), not from the bench-runner.
func (c *config) hostLoad() bool { return c.portForward || c.native }

// load runs one load of side for d: its p95 and the profiling headers' means.
func (c *config) load(ctx context.Context, e endpoint, side string, d time.Duration) (bench.RunResult, error) {
	u, h := c.target(e, side)
	if c.hostLoad() {
		return runResult(bench.Summarize(bench.Load(ctx, u, h, c.concurrency, d, c.reqTimeout)))
	}
	out, err := exec.CommandContext(ctx, "docker", c.runnerArgs(u, h, d)...).Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return bench.RunResult{}, fmt.Errorf("bench-runner: %w: %s", err, ee.Stderr)
		}
		return bench.RunResult{}, fmt.Errorf("bench-runner: %w", err)
	}
	return parseRun(out)
}

// composeArgs address the bench compose project.
func composeArgs() []string {
	return []string{"compose", "-p", "disgo-oracle", "-f", "oracle/docker-compose.yml", "--profile", "bench"}
}

// runnerArgs is the docker command line of one in-network load run.
func (c *config) runnerArgs(u string, h http.Header, d time.Duration) []string {
	args := append(composeArgs(), "run", "--rm", "--no-deps", "-T", "bench-runner",
		"-url", u, "-concurrency", strconv.Itoa(c.concurrency), "-duration", d.String(), "-request-timeout", c.reqTimeout.String())
	for _, k := range sortedKeys(h) {
		for _, v := range h[k] {
			args = append(args, "-header", k+": "+v)
		}
	}
	return args
}

func sortedKeys(h http.Header) []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// parseRun reads the runner's last stdout line, a bench.RunResult.
func parseRun(out []byte) (bench.RunResult, error) {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	var r bench.RunResult
	if err := json.Unmarshal(lines[len(lines)-1], &r); err != nil {
		return r, fmt.Errorf("bench-runner output %q: %w", out, err)
	}
	return runResult(r)
}

// runResult turns a run that has no p95 into an error.
func runResult(r bench.RunResult) (bench.RunResult, error) {
	if r.Error != "" {
		return r, fmt.Errorf("%s (%d samples)", r.Error, r.Samples)
	}
	return r, nil
}
