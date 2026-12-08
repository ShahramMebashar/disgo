package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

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
// merge results of another commit or mode, other run parameters, or a
// fixture template rebuilt since (oid reads a template's current OID). A
// missing file merges nothing.
func mergeable(path string, now bench.Results, p bench.Params, oid func(string) (uint32, error)) ([]bench.EndpointResult, error) {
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
	for _, r := range old.Endpoints {
		if r.Params != p {
			return nil, fmt.Errorf("-merge: %s measured %s with %s; this run uses %s", path, r.Unit, r.Params, p)
		}
		if r.Template == "" {
			continue // failed before the reset: no fixture to compare
		}
		cur, err := oid(r.Template)
		if err != nil {
			return nil, err
		}
		if cur != r.TemplateOID {
			return nil, fmt.Errorf("-merge: %s measured %s on %s OID %d; the template is now OID %d (rebuilt)", path, r.Unit, r.Template, r.TemplateOID, cur)
		}
	}
	return old.Endpoints, nil
}

// checkReplace refuses to measure an endpoint the results file already
// holds unless replace is set: a re-run must be explicit, never a silent
// best-of-N.
func checkReplace(prev []bench.EndpointResult, eps []endpoint, replace bool) error {
	if replace {
		return nil
	}
	have := map[string]bool{}
	for _, r := range prev {
		have[r.Unit] = true
	}
	for _, e := range eps {
		if have[e.Unit] {
			return fmt.Errorf("-merge: the results already hold %s; pass -replace to measure it again (the report lists the replaced result)", e.Unit)
		}
	}
	return nil
}

// mergeResults orders results as the endpoints file does. A newly measured
// endpoint replaces its earlier result, which it keeps in Replaced, and
// counts the attempt; results of units no longer in the file are dropped.
func mergeResults(eps []endpoint, prev, measured []bench.EndpointResult) []bench.EndpointResult {
	by := map[string]bench.EndpointResult{}
	for _, r := range prev {
		by[r.Unit] = r
	}
	for _, r := range measured {
		r.Attempts = 1
		if old, ok := by[r.Unit]; ok {
			r.Attempts = max(old.Attempts, 1) + 1
			earlier := old.Replaced
			old.Replaced = nil
			r.Replaced = append(earlier, old)
		}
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
	r := bench.EndpointResult{Unit: e.Unit, Profile: strings.TrimSpace(e.Profile), Params: c.params(),
		GeneratedAt: time.Now().UTC().Format(time.RFC3339)}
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
