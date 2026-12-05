// Package bench measures per-endpoint latency and memory for the Spec §9 performance gate.
package bench

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"time"
)

// EndpointResult is the median-of-runs outcome for one endpoint.
type EndpointResult struct {
	Unit     string        `json:"unit"`
	RefP95   time.Duration `json:"ref_p95_ns"`
	DisgoP95 time.Duration `json:"disgo_p95_ns"`
	Pass     bool          `json:"pass"`
	Note     string        `json:"note"`
	// RSS in bytes at the end of the endpoint's runs (0 when the endpoint failed).
	RefRSSBytes   uint64 `json:"ref_rss_bytes"`
	DisgoRSSBytes uint64 `json:"disgo_rss_bytes"`
}

// Gate is the pass verdict recomputed from the p95 values. A zero p95 means
// the endpoint produced no valid measurement and never passes.
func (r EndpointResult) Gate() bool {
	return r.RefP95 > 0 && r.DisgoP95 > 0 && Passes(r.RefP95, r.DisgoP95)
}

// Results is the bench results file.
type Results struct {
	Commit        string           `json:"commit"`
	GeneratedAt   string           `json:"generated_at"`
	Endpoints     []EndpointResult `json:"endpoints"`
	RefRSSBytes   uint64           `json:"ref_rss_bytes"`   // last endpoint with a measurement
	DisgoRSSBytes uint64           `json:"disgo_rss_bytes"` // last endpoint with a measurement
}

// Passes applies the gate: Disgo p95 within 3% of (or below) the reference p95.
func Passes(ref, disgo time.Duration) bool {
	return int64(disgo)*100 <= int64(ref)*103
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
