package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"app/oracle/bench"
)

// selectEndpoints keeps the endpoints whose unit is in only (all when only
// is empty); a unit in only that names no endpoint is an error.
func selectEndpoints(eps []endpoint, only map[string]bool) ([]endpoint, error) {
	if len(only) == 0 {
		return eps, nil
	}
	var out []endpoint
	seen := map[string]bool{}
	for _, e := range eps {
		if only[e.Unit] {
			out = append(out, e)
			seen[e.Unit] = true
		}
	}
	for u := range only {
		if !seen[u] {
			return nil, fmt.Errorf("-only: no endpoint has unit %q", u)
		}
	}
	return out, nil
}

// mergeable returns the endpoints of the results file at path, refusing to
// merge results of another commit or mode. A missing file merges nothing.
func mergeable(path string, now bench.Results) ([]bench.EndpointResult, error) {
	old, err := bench.LoadResults(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if old.Commit != now.Commit || old.Quick != now.Quick || old.Native != now.Native || old.PortForward != now.PortForward || old.DBTime != now.DBTime {
		return nil, fmt.Errorf("-merge: %s is from commit %s (quick %v, native %v, port-forward %v, db-time %v); this run is %s (quick %v, native %v, port-forward %v, db-time %v)",
			path, old.Commit, old.Quick, old.Native, old.PortForward, old.DBTime, now.Commit, now.Quick, now.Native, now.PortForward, now.DBTime)
	}
	return old.Endpoints, nil
}

// mergeResults orders results as the endpoints file does: a newly measured
// endpoint replaces its earlier result, and results of units no longer in
// the file are dropped.
func mergeResults(eps []endpoint, prev, measured []bench.EndpointResult) []bench.EndpointResult {
	by := map[string]bench.EndpointResult{}
	for _, r := range prev {
		by[r.Unit] = r
	}
	for _, r := range measured {
		by[r.Unit] = r
	}
	var out []bench.EndpointResult
	for _, e := range eps {
		if r, ok := by[e.Unit]; ok {
			out = append(out, r)
		}
	}
	return out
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
