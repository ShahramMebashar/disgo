// Package bench measures per-endpoint latency and memory for the Spec §9 performance gate.
package bench

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// EndpointResult is the median-of-runs outcome for one endpoint.
type EndpointResult struct {
	Unit     string        `json:"unit"`
	RefP95   time.Duration `json:"ref_p95_ns"`
	DisgoP95 time.Duration `json:"disgo_p95_ns"`
	Pass     bool          `json:"pass"`
	Note     string        `json:"note"`
	// Speedup is RefP95/DisgoP95 (0 without a valid measurement).
	Speedup float64 `json:"speedup"`
	// Profile (from bench/endpoints.yaml) records the DB-time share and the
	// dominant cost; required for endpoints below TargetSpeedup.
	Profile string `json:"profile,omitempty"`
	// The lowest and highest per-run p95 of each side: the run-to-run spread
	// around the medians above.
	RefP95Min   time.Duration `json:"ref_p95_min_ns,omitempty"`
	RefP95Max   time.Duration `json:"ref_p95_max_ns,omitempty"`
	DisgoP95Min time.Duration `json:"disgo_p95_min_ns,omitempty"`
	DisgoP95Max time.Duration `json:"disgo_p95_max_ns,omitempty"`
	// DisgoProfile averages the test build's profiling headers over the
	// runs (cmd/bench -db-time only).
	DisgoProfile *Profile `json:"disgo_profile,omitempty"`
	// Mean response body sizes of the last run of each side.
	RefBodyBytes   int64 `json:"ref_body_bytes,omitempty"`
	DisgoBodyBytes int64 `json:"disgo_body_bytes,omitempty"`
	// RSS in bytes at the end of the endpoint's runs (0 when the endpoint failed).
	RefRSSBytes   uint64 `json:"ref_rss_bytes"`
	DisgoRSSBytes uint64 `json:"disgo_rss_bytes"`
	// GeneratedAt is when this endpoint was measured; Attempts counts its
	// measurements in this results file (a -merge -replace adds one).
	GeneratedAt string `json:"generated_at,omitempty"`
	Attempts    int    `json:"attempts,omitempty"`
	Params
	// Template and TemplateOID identify the fixture the databases were
	// reset from (its pg_database OID changes when it is rebuilt).
	Template    string `json:"template,omitempty"`
	TemplateOID uint32 `json:"template_oid,omitempty"`
	// Replaced are the earlier results of this endpoint that -merge
	// -replace overwrote, oldest first; the report lists them.
	Replaced []EndpointResult `json:"replaced,omitempty"`
}

// Params are a measurement's run parameters, part of its evidence.
type Params struct {
	Runs        int           `json:"runs,omitempty"`
	Duration    time.Duration `json:"duration_ns,omitempty"`
	Concurrency int           `json:"concurrency,omitempty"`
	Warmup      time.Duration `json:"warmup_ns,omitempty"`
}

// GateParams are the parameters a gate run uses (spec §9, ADR 0006, the
// maintainer's decision of 2026-12-08): the median of 3 runs of 10 s with 16
// clients after a 5 s warm-up per side.
var GateParams = Params{Runs: 3, Duration: 10 * time.Second, Concurrency: 16, Warmup: 5 * time.Second}

// String is the parameters as the report prints them.
func (p Params) String() string {
	return fmt.Sprintf("%d runs x %v, %d clients, %v warm-up", p.Runs, p.Duration, p.Concurrency, p.Warmup)
}

// TargetSpeedup is the Spec §1 goal; endpoints below it must carry a profile.
const TargetSpeedup = 10.0

// Gate is the pass verdict recomputed from the p95 values: the 2x floor, and
// either the 10x target or a recorded profile. A zero p95 means the endpoint
// produced no valid measurement and never passes.
func (r EndpointResult) Gate() bool {
	if r.RefP95 <= 0 || r.DisgoP95 <= 0 || !Passes(r.RefP95, r.DisgoP95) {
		return false
	}
	return Speedup(r.RefP95, r.DisgoP95) >= TargetSpeedup || ValidProfile(r.Profile)
}

var profileRe = regexp.MustCompile(`^db \d{1,3}%: \S.*`)

// ValidProfile reports whether s, after trimming, is a profile: the DB-time
// share and the dominant cost, "db 70%: topic list query".
func ValidProfile(s string) bool { return profileRe.MatchString(strings.TrimSpace(s)) }

// Speedup is ref/disgo; 0 when either side has no measurement.
func Speedup(ref, disgo time.Duration) float64 {
	if ref <= 0 || disgo <= 0 {
		return 0
	}
	return float64(ref) / float64(disgo)
}

// Results is the bench results file.
type Results struct {
	Commit      string `json:"commit"`
	GeneratedAt string `json:"generated_at"`
	Quick       bool   `json:"quick,omitempty"`  // quick mode: never gate evidence
	Native      bool   `json:"native,omitempty"` // Disgo ran natively (biased)
	// PortForward: the load came from the host through Docker's port-forward
	// (diagnostic; its bandwidth ceiling caps large responses).
	PortForward bool `json:"port_forward,omitempty"`
	// DBTime: Disgo ran the test build to report DB time (cmd/bench
	// -db-time); a profiling run, never gate evidence.
	DBTime        bool             `json:"db_time,omitempty"`
	Endpoints     []EndpointResult `json:"endpoints"`
	RefRSSBytes   uint64           `json:"ref_rss_bytes"`   // last endpoint with a measurement
	DisgoRSSBytes uint64           `json:"disgo_rss_bytes"` // last endpoint with a measurement
}

// Passes applies the 2x floor: Disgo p95 x 2 <= reference p95, within a 3% band.
func Passes(ref, disgo time.Duration) bool {
	return int64(disgo)*2*100 <= int64(ref)*103
}

// LoadResults reads a bench results file.
func LoadResults(path string) (Results, error) {
	var r Results
	b, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

// P95 is the nearest-rank 95th percentile. Any error or non-2xx sample is an error.
func P95(samples []Sample) (time.Duration, error) {
	if len(samples) == 0 {
		return 0, fmt.Errorf("no samples")
	}
	lat := make([]time.Duration, 0, len(samples))
	for i, s := range samples {
		if s.Err != nil {
			return 0, fmt.Errorf("sample %d: %w", i, s.Err)
		}
		if s.Status < 200 || s.Status > 299 {
			return 0, fmt.Errorf("sample %d: status %d", i, s.Status)
		}
		lat = append(lat, s.Latency)
	}
	slices.Sort(lat)
	rank := int(math.Ceil(0.95 * float64(len(lat))))
	return lat[rank-1], nil
}

// Spread is the lowest and highest of xs; zeros for no input.
func Spread(xs []time.Duration) (lo, hi time.Duration) {
	if len(xs) == 0 {
		return 0, 0
	}
	return slices.Min(xs), slices.Max(xs)
}

// RunResult is one load run as the in-network runner (cmd/benchload)
// reports it: the p95, or why the run has none.
type RunResult struct {
	P95     time.Duration `json:"p95_ns"`
	Samples int           `json:"samples"`
	Error   string        `json:"error,omitempty"`
	// Profile averages the test build's profiling headers (nil without them).
	Profile *Profile `json:"profile,omitempty"`
	// BodyBytes is the mean response body size.
	BodyBytes int64 `json:"body_bytes"`
}

// Profile is the mean of the responses' profiling headers (Disgo's test
// build, X-Disgo-DB-Time and friends): the evidence behind an endpoint's
// `profile:` line in bench/endpoints.yaml.
type Profile struct {
	DBTime     time.Duration `json:"db_time_ns"`
	ServerTime time.Duration `json:"server_time_ns"`
	Queries    float64       `json:"queries"`
	Samples    int           `json:"samples"`
}

// DBShare is the DB time as a share (0-1) of the server time.
func (p Profile) DBShare() float64 {
	if p.ServerTime <= 0 {
		return 0
	}
	return float64(p.DBTime) / float64(p.ServerTime)
}

// MeanProfile averages the profiles, weighted by their samples; nil when
// none has a sample.
func MeanProfile(ps ...*Profile) *Profile {
	var db, srv, q float64
	n := 0
	for _, p := range ps {
		if p == nil || p.Samples == 0 {
			continue
		}
		w := float64(p.Samples)
		db, srv, q = db+w*float64(p.DBTime), srv+w*float64(p.ServerTime), q+w*p.Queries
		n += p.Samples
	}
	if n == 0 {
		return nil
	}
	return &Profile{DBTime: time.Duration(db / float64(n)), ServerTime: time.Duration(srv / float64(n)), Queries: q / float64(n), Samples: n}
}

// Summarize is a run's RunResult.
func Summarize(samples []Sample) RunResult {
	p, err := P95(samples)
	r := RunResult{P95: p, Samples: len(samples)}
	if err != nil {
		r.Error = err.Error()
	}
	var ps []*Profile
	for _, s := range samples {
		if s.Server != nil {
			ps = append(ps, &Profile{DBTime: s.Server.DBTime, ServerTime: s.Server.ServerTime, Queries: float64(s.Server.Queries), Samples: 1})
		}
	}
	r.Profile = MeanProfile(ps...)
	var bytes int64
	for _, s := range samples {
		bytes += s.Bytes
	}
	if len(samples) > 0 {
		r.BodyBytes = bytes / int64(len(samples))
	}
	return r
}

// BodyDivergence is a note when the two sides' mean body sizes differ by
// more than 2x (or one is empty): they are probably not serving the same
// page, so the latencies do not compare. "" otherwise.
func BodyDivergence(ref, disgo int64) string {
	lo, hi := min(ref, disgo), max(ref, disgo)
	if hi == 0 || lo > 0 && hi <= 2*lo {
		return ""
	}
	return fmt.Sprintf("body sizes diverge: ref %d B, disgo %d B", ref, disgo)
}

// Median returns the median (mean of the two middle values for even counts); 0 for no input.
func Median(xs []time.Duration) time.Duration {
	if len(xs) == 0 {
		return 0
	}
	c := slices.Clone(xs)
	slices.Sort(c)
	if len(c)%2 == 0 {
		return (c[len(c)/2-1] + c[len(c)/2]) / 2
	}
	return c[len(c)/2]
}
