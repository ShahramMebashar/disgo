// Package cook is the M0b JS-runtime spike: it runs the reference PrettyText
// bundle in candidate engines over the recorded cooking corpus (ADR 0005).
package cook

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"app/oracle/htmlnorm"
)

// Engine cooks raw markdown with the reference bundle. Cook returns what
// __PrettyText.cook returns (PrettyText.markdown's output, before the Ruby
// cleanup half of PrettyText.cook).
type Engine interface {
	Name() string
	Cook(raw string, opts map[string]any, helpers HelperReplay) (string, error)
	Close() error
}

// Entry is one corpus line (cook/corpus/*.jsonl).
type Entry struct {
	ID          string         `json:"id"`
	Source      string         `json:"source"`
	Raw         string         `json:"raw"`
	Opts        map[string]any `json:"opts"`
	Cooked      string         `json:"cooked"`
	Error       string         `json:"error"`
	HelperCalls []HelperCall   `json:"helper_calls"`
}

// Mismatch is one entry whose engine output differs from the reference.
type Mismatch struct {
	ID          string                `json:"id"`
	Raw         string                `json:"raw"`
	Ref         string                `json:"ref"`
	Got         string                `json:"got"`
	Error       string                `json:"error,omitempty"`
	Differences []htmlnorm.Difference `json:"differences,omitempty"`
	HelperMiss  []string              `json:"helper_misses,omitempty"`
}

// Result summarises one engine over one corpus.
type Result struct {
	Engine          string        `json:"engine"`
	Total           int           `json:"total"`
	Exact           int           `json:"exact"`
	NormalizedEqual int           `json:"normalized_equal"`
	Errors          int           `json:"errors"`
	P50             time.Duration `json:"p50_ns"`
	P95             time.Duration `json:"p95_ns"`
	RSSBytes        uint64        `json:"rss_bytes"`
	HelperMisses    int           `json:"helper_misses"`
	Mismatches      []Mismatch    `json:"mismatches,omitempty"`
	Sample          string        `json:"sample,omitempty"`
}

// Sample picks n entries by a PCG seeded with seed, keeping corpus order, so
// every engine given the same seed cooks the same entries.
func Sample(entries []Entry, n int, seed uint64) []Entry {
	if n <= 0 || n >= len(entries) {
		return entries
	}
	idx := rand.New(rand.NewPCG(seed, 0)).Perm(len(entries))[:n]
	slices.Sort(idx)
	out := make([]Entry, n)
	for k, i := range idx {
		out[k] = entries[i]
	}
	return out
}

// CleanupItem is one markdown output to pass through PrettyText.cleanup.
type CleanupItem struct {
	HTML string         `json:"html"`
	Opts map[string]any `json:"opts"`
}

// Options tunes RunCorpusWith.
type Options struct {
	// Cleanup applies the Ruby half of PrettyText.cook to engine outputs,
	// outside the timed section. Nil compares engine output as is.
	Cleanup func([]CleanupItem) ([]string, error)
	// MaxMismatches caps Result.Mismatches (0 means 25).
	MaxMismatches int
}

// LoadCorpus reads a JSONL corpus file.
func LoadCorpus(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, len(out)+1, err)
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

// RunCorpus cooks every entry and compares with the reference output.
func RunCorpus(e Engine, entries []Entry) Result {
	r, _ := RunCorpusWith(e, entries, Options{})
	return r
}

type outcome struct {
	html   string
	err    error
	misses []string
}

// RunCorpusWith is RunCorpus with a cleanup step and options.
func RunCorpusWith(e Engine, entries []Entry, o Options) (Result, error) {
	outs := make([]outcome, len(entries))
	durs := make([]time.Duration, len(entries))
	for i, en := range entries {
		h := NewHelperReplay(en.HelperCalls)
		start := time.Now()
		html, err := e.Cook(en.Raw, en.Opts, h)
		durs[i] = time.Since(start)
		outs[i] = outcome{html: html, err: err, misses: h.Misses()}
	}
	if o.Cleanup != nil {
		if err := cleanupAll(outs, entries, o.Cleanup); err != nil {
			return Result{Engine: e.Name()}, err
		}
	}
	return score(e.Name(), entries, outs, durs, o), nil
}

func cleanupAll(outs []outcome, entries []Entry, fn func([]CleanupItem) ([]string, error)) error {
	const batch = 200
	var idx []int
	var items []CleanupItem
	flush := func() error {
		if len(items) == 0 {
			return nil
		}
		got, err := fn(items)
		if err != nil {
			return err
		}
		if len(got) != len(items) {
			return fmt.Errorf("cleanup returned %d items for %d", len(got), len(items))
		}
		for k, i := range idx {
			outs[i].html = got[k]
		}
		idx, items = idx[:0], items[:0]
		return nil
	}
	for i := range outs {
		if outs[i].err != nil {
			continue
		}
		idx = append(idx, i)
		items = append(items, CleanupItem{HTML: outs[i].html, Opts: entries[i].Opts})
		if len(items) == batch {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	return flush()
}

func score(name string, entries []Entry, outs []outcome, durs []time.Duration, o Options) Result {
	maxMis := o.MaxMismatches
	if maxMis == 0 {
		maxMis = 25
	}
	r := Result{Engine: name, Total: len(entries)}
	for i, en := range entries {
		out := outs[i]
		r.HelperMisses += len(out.misses)
		if out.err != nil {
			r.Errors++
		}
		exact, norm, m := compare(en, out)
		if exact {
			r.Exact++
		}
		if norm {
			r.NormalizedEqual++
		} else if len(r.Mismatches) < maxMis {
			r.Mismatches = append(r.Mismatches, m)
		}
	}
	r.P50, r.P95 = percentile(durs, 50), percentile(durs, 95)
	return r
}

// compare reports exact and normalized equality, and the mismatch record.
func compare(en Entry, out outcome) (exact, norm bool, m Mismatch) {
	m = Mismatch{ID: en.ID, Raw: en.Raw, Ref: en.Cooked, Got: out.html, HelperMiss: out.misses}
	if out.err != nil {
		m.Error = out.err.Error()
	}
	if en.Error != "" {
		ok := out.err != nil
		if !ok {
			m.Error = "reference errored (" + en.Error + "), engine did not"
		}
		return ok, ok, m
	}
	if out.err != nil {
		return false, false, m
	}
	diffs, err := htmlnorm.Diff(en.Cooked, out.html)
	if err != nil {
		m.Error = "htmlnorm: " + err.Error()
		return false, false, m
	}
	m.Differences = diffs
	return out.html == en.Cooked, len(diffs) == 0, m
}

func percentile(d []time.Duration, p int) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := slices.Clone(d)
	slices.Sort(s)
	i := (len(s)*p + 99) / 100
	if i < 1 {
		i = 1
	}
	return s[i-1]
}
