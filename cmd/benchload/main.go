// Command benchload is the in-network load generator of the performance
// bench (ADR 0006): one load run against a URL, its result as JSON
// (bench.RunResult) on stdout. cmd/bench runs it in the bench-runner
// container, on the compose network, so neither side's traffic crosses
// Docker's port-forward.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"app/oracle/bench"
)

// headers is a repeatable -header "Name: value" flag.
type headers http.Header

func (h headers) String() string { return fmt.Sprint(http.Header(h)) }

func (h headers) Set(v string) error {
	name, value, ok := strings.Cut(v, ":")
	if !ok || strings.TrimSpace(name) == "" {
		return fmt.Errorf("header %q is not Name: value", v)
	}
	http.Header(h).Add(strings.TrimSpace(name), strings.TrimSpace(value))
	return nil
}

func main() {
	h := headers{}
	u := flag.String("url", "", "URL to load")
	concurrency := flag.Int("concurrency", 16, "concurrent clients")
	duration := flag.Duration("duration", 8*time.Second, "load duration")
	timeout := flag.Duration("request-timeout", 3*time.Second, "per-request timeout")
	flag.Var(h, "header", `request header "Name: value" (repeatable; Host sets the Host)`)
	flag.Parse()
	if *u == "" {
		fmt.Fprintln(os.Stderr, "benchload: -url is required")
		os.Exit(2)
	}
	res := bench.Summarize(bench.Load(context.Background(), *u, http.Header(h), *concurrency, *duration, *timeout))
	if err := json.NewEncoder(os.Stdout).Encode(res); err != nil {
		fmt.Fprintln(os.Stderr, "benchload:", err)
		os.Exit(1)
	}
}
