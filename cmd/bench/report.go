package main

import (
	"fmt"
	"strings"
	"time"

	"app/oracle/bench"
)

func render(c *config, res bench.Results) string {
	var sb strings.Builder
	title, mode := "# M1 benchmark\n\n", "in-network (the bench-runner container loads both containerized sides by service name on the compose network)"
	switch {
	case res.Native:
		mode = "native (biased diagnostic)"
	case res.PortForward:
		mode = "via port-forward (diagnostic: the host loads both containers through Docker's port-forward, whose bandwidth caps large responses)"
	}
	if res.Quick {
		title = "# M1 benchmark (QUICK: smoke run, never backs a gate)\n\n"
	}
	if res.DBTime {
		title = "# M1 DB-time profile (test build, never backs a gate)\n\n"
	}
	sb.WriteString(title)
	fmt.Fprintf(&sb, "Commit `%s`, generated %s.\n\n", res.Commit, res.GeneratedAt)
	if res.DBTime {
		sb.WriteString("Diagnostic evidence only: Disgo ran the test build (`-tags disgotest`), which reports each request's database time; its latencies are not the gate's. The DB shares below are the source of every `profile:` line in `bench/endpoints.yaml` (`parity check` compares them).\n\n")
	}
	fmt.Fprintf(&sb, "Mode: %s.\n\n", mode)
	fmt.Fprintf(&sb, "Gate (spec §9, ADR 0006): Disgo p95 x 2 <= reference p95 (+3%% band) is the blocking floor; 10x is the target, and an endpoint below 10x must carry a profile. Median of %d runs, %d clients, %v per run, %v warm-up per side.\n", c.runs, c.concurrency, c.duration, c.warmup)
	sb.WriteString("Reference: official configuration (Sidekiq on, default workers, oracle plugin off).\n\n")
	sb.WriteString("| Unit | Ref p95 | Ref spread | Disgo p95 | Disgo spread | Speedup | Gate | Ref RSS | Disgo RSS | Parameters | Fixture | Measured | Attempts | Profile | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range res.Endpoints {
		row(&sb, r)
	}
	sb.WriteString("\nSpread: the lowest and highest per-run p95 around the median. Attempts: how many times the endpoint was measured into this file (`-merge -replace`).\n")
	renderReplaced(&sb, res)
	if res.DBTime {
		renderProfiles(&sb, res)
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
	} else if res.PortForward {
		sb.WriteString("- Both sides are measured from the host through Docker's port-forward; its bandwidth (~270 MB/s on Docker Desktop for macOS) caps large responses. Port-forward results never back a gate.\n")
	} else {
		sb.WriteString("- Both sides are measured from the bench-runner container on the compose network, against the same Postgres; no traffic crosses Docker's port-forward.\n")
	}
	sb.WriteString("- The load generator shares the machine (the Docker VM) with both sides.\n")
	sb.WriteString("\n## How this benchmark runs\n\n")
	sb.WriteString("The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. `make bench-quick` is a smoke run. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the gate run requires it.\n")
	return sb.String()
}

func cell(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "/"), "\n", " ") }

// renderProfiles tabulates the test build's profiling headers: the evidence
// behind the profile: lines of bench/endpoints.yaml.
func renderProfiles(sb *strings.Builder, res bench.Results) {
	sb.WriteString("\n## DB time (X-Disgo-DB-Time)\n\nMeans over every Disgo response of the runs. Server time runs from Disgo's first middleware to the built response (it excludes writing the body); the DB share is DB time over server time.\n\n")
	sb.WriteString("| Unit | Disgo p95 | Server time | DB time | DB share | Queries | Responses |\n|---|---|---|---|---|---|---|\n")
	for _, r := range res.Endpoints {
		p := r.DisgoProfile
		if p == nil {
			fmt.Fprintf(sb, "| `%s` | %v | - | - | - | - | 0 |\n", r.Unit, r.DisgoP95)
			continue
		}
		fmt.Fprintf(sb, "| `%s` | %v | %v | %v | %.0f%% | %.1f | %d |\n", r.Unit, r.DisgoP95, p.ServerTime.Round(time.Microsecond), p.DBTime.Round(time.Microsecond), 100*p.DBShare(), p.Queries, p.Samples)
	}
}

func row(sb *strings.Builder, r bench.EndpointResult) {
	fmt.Fprintf(sb, "| `%s` | %v | %v–%v | %v | %v–%v | %.1fx | %v | %.1f MiB | %.1f MiB | %s | %s (OID %d) | %s | %d | %s | %s |\n", r.Unit,
		r.RefP95, r.RefP95Min, r.RefP95Max, r.DisgoP95, r.DisgoP95Min, r.DisgoP95Max, r.Speedup, r.Gate(),
		float64(r.RefRSSBytes)/(1<<20), float64(r.DisgoRSSBytes)/(1<<20), r.Params, r.Template, r.TemplateOID, r.GeneratedAt, r.Attempts,
		cell(r.Profile), cell(r.Note))
}

// renderReplaced lists every result a -merge -replace overwrote, so no
// re-run is hidden.
func renderReplaced(sb *strings.Builder, res bench.Results) {
	var n int
	for _, r := range res.Endpoints {
		n += len(r.Replaced)
	}
	if n == 0 {
		sb.WriteString("\nNo result was replaced: every endpoint was measured once.\n")
		return
	}
	sb.WriteString("\n## Replaced results\n\nEarlier measurements of an endpoint that a later `-merge -replace` overwrote, oldest first.\n\n")
	sb.WriteString("| Unit | Ref p95 | Ref spread | Disgo p95 | Disgo spread | Speedup | Gate | Ref RSS | Disgo RSS | Parameters | Fixture | Measured | Attempts | Profile | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range res.Endpoints {
		for _, old := range r.Replaced {
			row(sb, old)
		}
	}
}
