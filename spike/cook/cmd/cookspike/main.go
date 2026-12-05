// Command cookspike runs the reference PrettyText bundle in each candidate
// JS engine over the cooking corpus and writes spike/cook/results.json.
// Each engine runs in a fresh subprocess so its peak RSS is its own.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"app/oracle/harness"
	"app/spike/cook"
)

// Report is one engine's entry in results.json.
type Report struct {
	Engine   string                 `json:"engine"`
	Variant  string                 `json:"variant,omitempty"`
	Error    string                 `json:"error,omitempty"`
	InitMS   int64                  `json:"init_ms,omitempty"`
	RSSBytes uint64                 `json:"rss_bytes,omitempty"`
	Corpora  map[string]cook.Result `json:"corpora,omitempty"`
	Note     string                 `json:"note,omitempty"`
	Stats    map[string]any         `json:"stats,omitempty"`
	Soak     *Soak                  `json:"soak,omitempty"`
}

// Results is the results.json document.
type Results struct {
	Command     string   `json:"command"`
	GeneratedAt string   `json:"generated_at"`
	GoVersion   string   `json:"go_version"`
	Platform    string   `json:"platform"`
	Corpora     []string `json:"corpora"`
	Engines     []Report `json:"engines"`
}

type config struct {
	engines, corpus, out, bundle, ref, pg, child string
	sampleEngines                                string
	sample, recycle, soak, soakEvery             int
	seed                                         uint64
	resetOnly, noReset                           bool
}

func main() {
	var c config
	flag.StringVar(&c.engines, "engines", "goja,v8go,node", "comma-separated engines")
	flag.StringVar(&c.corpus, "corpus", "cook/corpus/spec.jsonl,cook/corpus/generated.jsonl", "comma-separated corpus files")
	flag.StringVar(&c.out, "out", "spike/cook/results.json", "results file")
	flag.StringVar(&c.bundle, "bundle", "spike/cook/bundle", "fetched bundle directory")
	flag.StringVar(&c.ref, "ref", "http://127.0.0.1:9292", "reference URL (for PrettyText.cleanup)")
	flag.StringVar(&c.pg, "pg", "postgres://postgres:disgo@127.0.0.1:55432/postgres", "admin postgres URL")
	flag.StringVar(&c.child, "child", "", "internal: run one engine and print its report")
	flag.IntVar(&c.sample, "sample", 0, "run only N entries of generated.jsonl (0 = all) for -sample-engines")
	flag.StringVar(&c.sampleEngines, "sample-engines", "", "comma-separated engines -sample applies to (empty = all)")
	flag.Uint64Var(&c.seed, "seed", 1, "seed for -sample (same sample for every engine)")
	flag.IntVar(&c.recycle, "recycle", 0, "v8go: re-create the isolate and context every N cooks (0 = never)")
	flag.IntVar(&c.soak, "soak", 0, "instead of scoring, cook generated.jsonl in a loop N times and sample RSS")
	flag.IntVar(&c.soakEvery, "soak-every", 5000, "soak: RSS sample interval in cooks")
	flag.BoolVar(&c.resetOnly, "reset-only", false, "reset the reference to the basic fixture and exit")
	flag.BoolVar(&c.noReset, "no-reset", false, "skip the reference reset")
	flag.Parse()
	if err := run(c); err != nil {
		fmt.Fprintln(os.Stderr, "cookspike:", err)
		os.Exit(1)
	}
}

func run(c config) error {
	if c.child != "" {
		rep := runChild(c)
		return json.NewEncoder(os.Stdout).Encode(rep)
	}
	if !c.noReset || c.resetOnly {
		if err := resetReference(c.ref, c.pg); err != nil {
			return err
		}
	}
	if c.resetOnly {
		return nil
	}
	res := Results{
		Command:     "cookspike " + strings.Join(os.Args[1:], " "),
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		GoVersion:   runtime.Version(),
		Platform:    runtime.GOOS + "/" + runtime.GOARCH,
		Corpora:     strings.Split(c.corpus, ","),
	}
	for _, name := range strings.Split(c.engines, ",") {
		fmt.Fprintf(os.Stderr, "== %s\n", name)
		res.Engines = append(res.Engines, spawn(c, name))
	}
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.out, append(b, '\n'), 0o644)
}

// spawn runs one engine in a fresh process; a failure becomes the report's error.
func spawn(c config, name string) Report {
	self, err := os.Executable()
	if err != nil {
		return Report{Engine: name, Error: err.Error()}
	}
	args := []string{"-child", name, "-corpus", c.corpus, "-bundle", c.bundle, "-ref", c.ref}
	if c.sample > 0 && (c.sampleEngines == "" || slices.Contains(strings.Split(c.sampleEngines, ","), name)) {
		args = append(args, "-sample", strconv.Itoa(c.sample), "-seed", strconv.FormatUint(c.seed, 10))
	}
	args = append(args, "-recycle", strconv.Itoa(c.recycle), "-soak", strconv.Itoa(c.soak), "-soak-every", strconv.Itoa(c.soakEvery))
	cmd := exec.Command(self, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)
	runErr := cmd.Run()
	var rep Report
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		msg := fmt.Sprintf("child: %v; %s", runErr, tail(stderr.String(), 2000))
		return Report{Engine: name, Error: msg}
	}
	return rep
}

func runChild(c config) Report {
	rep := Report{Engine: c.child, Variant: cook.EngineVariant(c.child)}
	b, err := cook.LoadBundle(c.bundle)
	if err != nil {
		rep.Error = "load bundle: " + err.Error()
		return rep
	}
	if c.soak > 0 {
		runSoak(c, b, &rep)
		return rep
	}
	start := time.Now()
	e, err := cook.NewEngine(c.child, b, cook.Config{Recycle: c.recycle})
	if err != nil {
		rep.Error = "init: " + err.Error()
		return rep
	}
	rep.InitMS = time.Since(start).Milliseconds()
	rep.Corpora = map[string]cook.Result{}
	opts := cook.Options{Cleanup: cleaner(c.ref)}
	for _, path := range strings.Split(c.corpus, ",") {
		entries, err := cook.LoadCorpus(path)
		if err != nil {
			rep.Error = err.Error()
			break
		}
		sampled := ""
		if c.sample > 0 && filepath.Base(path) == "generated.jsonl" {
			n := len(entries)
			entries = cook.Sample(entries, c.sample, c.seed)
			sampled = fmt.Sprintf("sampled %d/%d (seed %d)", len(entries), n, c.seed)
			rep.Note = "generated.jsonl " + sampled + " via -sample; engines outside -sample-engines ran it in full"
		}
		r, err := cook.RunCorpusWith(e, entries, opts)
		if err != nil {
			rep.Error = path + ": " + err.Error()
			break
		}
		r.Sample = sampled
		rep.Corpora[strings.TrimSuffix(filepath.Base(path), ".jsonl")] = r
		fmt.Fprintf(os.Stderr, "%s %s: %d/%d normalized-equal, p95 %s\n", c.child, path, r.NormalizedEqual, r.Total, r.P95)
	}
	if sr, ok := e.(cook.StatsReporter); ok {
		rep.Stats = sr.Stats()
	}
	if err := e.Close(); err != nil && rep.Error == "" {
		rep.Error = "close: " + err.Error()
	}
	rep.RSSBytes = peakRSS()
	for k, r := range rep.Corpora {
		r.RSSBytes = rep.RSSBytes
		rep.Corpora[k] = r
	}
	return rep
}

// peakRSS is this process's peak RSS plus its largest waited-for child's
// (the node sidecar).
func peakRSS() uint64 {
	var self, kids syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &self)
	_ = syscall.Getrusage(syscall.RUSAGE_CHILDREN, &kids)
	unit := uint64(1)
	if runtime.GOOS == "linux" {
		unit = 1024
	}
	return (uint64(self.Maxrss) + uint64(kids.Maxrss)) * unit
}

var client = &http.Client{Timeout: 5 * time.Minute}

// cleaner posts markdown outputs to the reference's PrettyText.cleanup.
func cleaner(ref string) func([]cook.CleanupItem) ([]string, error) {
	return func(items []cook.CleanupItem) ([]string, error) {
		body, err := json.Marshal(map[string]any{"items": items})
		if err != nil {
			return nil, err
		}
		b, err := post(ref+"/disgo-oracle/cleanup", body)
		if err != nil {
			return nil, err
		}
		var r struct {
			Cooked []string `json:"cooked"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, err
		}
		return r.Cooked, nil
	}
}

func post(url string, body []byte) ([]byte, error) {
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s: status %d: %.200s", url, resp.StatusCode, b)
	}
	return b, nil
}

// resetReference puts disgo_ref back to the basic fixture the corpus was
// recorded against (cleanup's mention lookup reads users and groups).
func resetReference(ref, pg string) error {
	tpl, err := harness.TemplateFor("basic")
	if err != nil {
		return err
	}
	if err := harness.ResetDatabase(context.Background(), pg, "disgo_ref", tpl); err != nil {
		return fmt.Errorf("reset disgo_ref: %w", err)
	}
	_, err = post(ref+"/disgo-oracle/reset", []byte("{}"))
	if err != nil {
		return errors.Join(errors.New("oracle reset"), err)
	}
	return nil
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}
