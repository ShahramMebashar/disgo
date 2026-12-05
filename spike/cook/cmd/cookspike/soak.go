package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"app/spike/cook"
)

// Soak is a long-run memory profile: one corpus cooked in a loop.
type Soak struct {
	Corpus         string         `json:"corpus"`
	Cooks          int            `json:"cooks"`
	Every          int            `json:"sample_every"`
	Errors         int            `json:"errors"`
	RSSBeforeInit  uint64         `json:"rss_before_init_bytes"`
	RSSAfterInit   uint64         `json:"rss_after_init_bytes"`
	Series         []RSSSample    `json:"series"`
	SteadyStateRSS uint64         `json:"steady_state_rss_bytes"`
	PeakRSS        uint64         `json:"peak_rss_bytes"`
	P50            time.Duration  `json:"p50_ns"`
	P95            time.Duration  `json:"p95_ns"`
	P99            time.Duration  `json:"p99_ns"`
	Max            time.Duration  `json:"max_ns"`
	Stats          map[string]any `json:"stats,omitempty"`
}

// RSSSample is the process's current RSS after Cooks cooks.
type RSSSample struct {
	Cooks    int     `json:"cooks"`
	RSSBytes uint64  `json:"rss_bytes"`
	Elapsed  float64 `json:"elapsed_s"`
}

// soakCorpus picks generated.jsonl from the corpus list, else the first file.
func soakCorpus(list string) string {
	files := strings.Split(list, ",")
	for _, f := range files {
		if strings.HasSuffix(f, "generated.jsonl") {
			return f
		}
	}
	return files[0]
}

func runSoak(c config, b *cook.Bundle, rep *Report) {
	path := soakCorpus(c.corpus)
	entries, err := cook.LoadCorpus(path)
	if err != nil || len(entries) == 0 {
		rep.Error = fmt.Sprintf("soak corpus %s: %v (%d entries)", path, err, len(entries))
		return
	}
	s := &Soak{Corpus: path, Cooks: c.soak, Every: c.soakEvery, RSSBeforeInit: currentRSS()}
	e, err := cook.NewEngine(c.child, b, cook.Config{Recycle: c.recycle})
	if err != nil {
		rep.Error = "init: " + err.Error()
		return
	}
	s.RSSAfterInit = currentRSS()
	durs := make([]time.Duration, 0, c.soak)
	start := time.Now()
	for i := range c.soak {
		en := entries[i%len(entries)]
		t0 := time.Now()
		if _, err := e.Cook(en.Raw, en.Opts, cook.NewHelperReplay(en.HelperCalls)); err != nil && en.Error == "" {
			s.Errors++
		}
		durs = append(durs, time.Since(t0))
		if (i+1)%c.soakEvery == 0 {
			smp := RSSSample{Cooks: i + 1, RSSBytes: currentRSS(), Elapsed: time.Since(start).Seconds()}
			s.Series = append(s.Series, smp)
			fmt.Fprintf(os.Stderr, "soak %s: %d cooks, rss %d MiB\n", c.child, smp.Cooks, smp.RSSBytes>>20)
		}
	}
	if sr, ok := e.(cook.StatsReporter); ok {
		s.Stats = sr.Stats()
	}
	_ = e.Close()
	finishSoak(s, durs)
	rep.Soak = s
}

// finishSoak fills the latency percentiles and the steady state: the
// largest sample in the second half of the run.
func finishSoak(s *Soak, durs []time.Duration) {
	slices.Sort(durs)
	at := func(p int) time.Duration { return durs[max((len(durs)*p+99)/100, 1)-1] }
	s.P50, s.P95, s.P99, s.Max = at(50), at(95), at(99), durs[len(durs)-1]
	for i, smp := range s.Series {
		if i >= len(s.Series)/2 {
			s.SteadyStateRSS = max(s.SteadyStateRSS, smp.RSSBytes)
		}
	}
	s.PeakRSS = peakRSS()
}

// currentRSS reads this process's resident set size from ps (bytes).
func currentRSS() uint64 {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		return 0
	}
	kb, _ := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	return kb * 1024
}
