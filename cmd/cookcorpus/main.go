// Command cookcorpus builds and records the cooking corpus from the reference oracle.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"app/oracle/harness"
)

// Input is one raw post to cook.
type Input struct {
	Source string         `json:"source"`
	Raw    string         `json:"raw"`
	Opts   map[string]any `json:"opts,omitempty"`
}

// HelperCall is one logged call the cooker made into the host application.
type HelperCall struct {
	Method string          `json:"method"`
	Args   json.RawMessage `json:"args"`
	Result json.RawMessage `json:"result"`
}

// Entry is one recorded corpus line.
type Entry struct {
	ID          string          `json:"id"`
	Source      string          `json:"source"`
	Raw         string          `json:"raw"`
	Opts        map[string]any  `json:"opts"`
	Cooked      *string         `json:"cooked"`
	Error       string          `json:"error"`
	HelperCalls json.RawMessage `json:"helper_calls"`
}

const (
	defaultRef = "http://127.0.0.1:9292"
	defaultPG  = "postgres://postgres:disgo@127.0.0.1:55432/postgres"
	corpusDir  = "cook/corpus"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: cookcorpus extract|generate|record")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "extract":
		err = cmdExtract()
	case "generate":
		err = cmdGenerate(os.Args[2:])
	case "probes":
		err = writeInputs(corpusDir+"/inputs-probes.json", probes())
	case "record":
		err = cmdRecord(os.Args[2:])
	default:
		err = fmt.Errorf("unknown subcommand %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cookcorpus:", err)
		os.Exit(1)
	}
}

func cmdExtract() error {
	cmd := exec.Command("docker", "compose", "-p", "disgo-oracle", "-f", "oracle/docker-compose.yml",
		"exec", "-T", "discourse", "ruby", "/disgo/extract_cook_inputs.rb")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("extractor: %w", err)
	}
	var ins []Input
	if err := json.Unmarshal(out.Bytes(), &ins); err != nil {
		return fmt.Errorf("extractor output: %w", err)
	}
	ins, dups := dedupe(ins)
	fmt.Fprintf(os.Stderr, "cookcorpus: kept=%d skipped_duplicate_raw_opts=%d\n", len(ins), dups)
	return writeInputs(corpusDir+"/inputs-spec.json", ins)
}

// dedupe drops exact (raw, opts) repeats, keeping the first source.
func dedupe(ins []Input) ([]Input, int) {
	seen := map[string]bool{}
	var out []Input
	dups := 0
	for _, in := range ins {
		id := entryID(in.Raw, in.Opts)
		if seen[id] {
			dups++
			continue
		}
		seen[id] = true
		out = append(out, in)
	}
	return out, dups
}

func cmdGenerate(args []string) error {
	fs := flag.NewFlagSet("generate", flag.ExitOnError)
	n := fs.Int("n", 10000, "number of posts")
	seed := fs.Uint64("seed", 1, "seed")
	_ = fs.Parse(args)
	return writeInputs(corpusDir+"/inputs-generated.json", generate(*n, *seed))
}

func writeInputs(path string, ins []Input) error {
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, in := range ins {
		line, err := json.Marshal(in)
		if err != nil {
			return err
		}
		b.Write(line)
		if i < len(ins)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]\n")
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func cmdRecord(args []string) error {
	fs := flag.NewFlagSet("record", flag.ExitOnError)
	in := fs.String("in", "", "inputs json")
	out := fs.String("out", "", "corpus jsonl")
	ref := fs.String("ref", defaultRef, "reference URL")
	pg := fs.String("pg", defaultPG, "admin postgres URL")
	sample := fs.Int("sample", 0, "with -verify: re-record only N inputs chosen by -seed")
	seed := fs.Uint64("seed", 1, "seed for -sample")
	verify := fs.Bool("verify", false, "compare re-recorded entries with -out instead of writing it; exit 1 on any difference")
	_ = fs.Parse(args)
	if *in == "" || *out == "" {
		return errors.New("record needs -in and -out")
	}
	if *sample > 0 && !*verify {
		return errors.New("-sample needs -verify (a partial recording would truncate the corpus)")
	}
	raw, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	var ins []Input
	if err := json.Unmarshal(raw, &ins); err != nil {
		return fmt.Errorf("%s: %w", *in, err)
	}
	ctx := context.Background()
	if *verify {
		if *sample > 0 {
			ins = sampleInputs(ins, *sample, *seed)
		}
		return verifyCorpus(ctx, *ref, *pg, *out, ins)
	}
	return writeCorpus(ctx, *ref, *pg, *out, ins)
}

func writeCorpus(ctx context.Context, ref, pg, out string, ins []Input) error {
	if err := resetReference(ctx, ref, pg); err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	start := time.Now()
	for i, input := range ins {
		e, err := recordOne(ctx, ref, input)
		if err != nil {
			_ = f.Close()
			return fmt.Errorf("input %d (%s): %w", i, input.Source, err)
		}
		line, err := json.Marshal(e)
		if err != nil {
			_ = f.Close()
			return err
		}
		_, _ = w.Write(line)
		_ = w.WriteByte('\n')
		if (i+1)%1000 == 0 {
			fmt.Fprintf(os.Stderr, "recorded %d/%d (%s)\n", i+1, len(ins), time.Since(start).Round(time.Second))
		}
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	fmt.Fprintf(os.Stderr, "recorded %d entries in %s\n", len(ins), time.Since(start).Round(time.Second))
	return f.Close()
}

func resetReference(ctx context.Context, ref, pg string) error {
	tpl, err := harness.TemplateFor("basic")
	if err != nil {
		return err
	}
	if err := harness.ResetDatabase(ctx, pg, "disgo_ref", tpl); err != nil {
		return fmt.Errorf("reset disgo_ref: %w", err)
	}
	// The single worker holds connections to the dropped database; make it reconnect.
	_, err = post(ctx, ref+"/disgo-oracle/reset", []byte("{}"))
	return err
}

var client = &http.Client{Timeout: 120 * time.Second}

func post(ctx context.Context, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// A cook exception is a 200 with "error"; any non-2xx is a request or infrastructure fault.
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s: status %d: %.200s", url, resp.StatusCode, b)
	}
	return b, nil
}

// entryID is sha256(raw + NUL + canonical opts JSON)[:16]; encoding/json sorts map keys.
func entryID(raw string, opts map[string]any) string {
	if opts == nil {
		opts = map[string]any{}
	}
	canon, _ := json.Marshal(opts)
	sum := sha256.Sum256([]byte(raw + "\x00" + string(canon)))
	return hex.EncodeToString(sum[:])[:16]
}

type cookResponse struct {
	Cooked      *string         `json:"cooked"`
	Error       *string         `json:"error"`
	HelperCalls json.RawMessage `json:"helper_calls"`
}

func recordOne(ctx context.Context, refURL string, in Input) (Entry, error) {
	opts := in.Opts
	if opts == nil {
		opts = map[string]any{}
	}
	body, err := json.Marshal(map[string]any{"raw": in.Raw, "opts": opts})
	if err != nil {
		return Entry{}, err
	}
	b, err := post(ctx, strings.TrimRight(refURL, "/")+"/disgo-oracle/cook", body)
	if err != nil {
		return Entry{}, err
	}
	var r cookResponse
	if err := json.Unmarshal(b, &r); err != nil {
		return Entry{}, fmt.Errorf("cook response: %w", err)
	}
	e := Entry{ID: entryID(in.Raw, opts), Source: in.Source, Raw: in.Raw, Opts: opts, Cooked: r.Cooked, HelperCalls: r.HelperCalls}
	if r.Error != nil {
		e.Error = *r.Error
	}
	if len(e.HelperCalls) == 0 || string(e.HelperCalls) == "null" {
		e.HelperCalls = json.RawMessage("[]")
	}
	return e, nil
}
