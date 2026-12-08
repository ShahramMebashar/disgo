package bench

import (
	"testing"
	"time"
)

func TestP95RejectsErrorsAndNon2xx(t *testing.T) {
	if _, err := P95([]Sample{{Latency: 1, Status: 200}, {Latency: 1, Status: 500}}); err == nil {
		t.Fatal("5xx must fail")
	}
	if _, err := P95([]Sample{{Latency: 1, Status: 200}, {Err: errTest}}); err == nil {
		t.Fatal("transport error must fail")
	}
	if _, err := P95(nil); err == nil {
		t.Fatal("no samples must fail")
	}
}

func TestP95Value(t *testing.T) {
	var s []Sample
	for i := 100; i >= 1; i-- {
		s = append(s, Sample{Latency: time.Duration(i) * time.Millisecond, Status: 200})
	}
	got, err := P95(s)
	if err != nil || got != 95*time.Millisecond {
		t.Fatalf("got %v, %v; want 95ms", got, err)
	}
}

func TestMedianOdd(t *testing.T) {
	if got := Median([]time.Duration{3, 1, 2}); got != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestParseMemUsage(t *testing.T) {
	for in, want := range map[string]uint64{"12.5MiB / 1GiB": 13107200, "1KiB / 2GiB": 1024, "2GiB / 4GiB": 2 << 30, "100B / 1GiB": 100} {
		got, err := parseMemUsage(in)
		if err != nil || got != want {
			t.Fatalf("%q: got %d, %v; want %d", in, got, err, want)
		}
	}
	if _, err := parseMemUsage("junk"); err == nil {
		t.Fatal("junk must fail")
	}
}

func TestMedianEven(t *testing.T) {
	if got := Median([]time.Duration{4, 1, 3, 2}); got != 2 {
		t.Fatalf("got %v, want 2 (mean of 2 and 3, truncated)", got)
	}
}

func TestParseMemUsageDecimalUnits(t *testing.T) {
	for in, want := range map[string]uint64{"3kB / 1GiB": 3000, "2MB / 1GiB": 2000000} {
		if got, err := parseMemUsage(in); err != nil || got != want {
			t.Fatalf("%q: got %d, %v", in, got, err)
		}
	}
}

func TestGateRejectsUnmeasured(t *testing.T) {
	if (EndpointResult{}).Gate() {
		t.Fatal("zero p95 must not pass")
	}
	if !(EndpointResult{RefP95: 100, DisgoP95: 5}).Gate() {
		t.Fatal("20x faster Disgo must pass")
	}
}

func TestPassesRequires2x(t *testing.T) { // 2x floor with the +-3% band
	if !Passes(1000, 515) {
		t.Fatal("2x within band must pass")
	}
	if Passes(1000, 516) {
		t.Fatal("just over 2x band must fail")
	}
}

func TestGateNeedsProfileBelow10x(t *testing.T) {
	r := EndpointResult{RefP95: 1000, DisgoP95: 400}
	if r.Gate() {
		t.Fatal("below 10x without profile must fail")
	}
	r.Profile = "db 70%: topic list query"
	if !r.Gate() {
		t.Fatal("profiled must pass")
	}
	r2 := EndpointResult{RefP95: 1000, DisgoP95: 90}
	if !r2.Gate() {
		t.Fatal("11x passes without profile")
	}
	r3 := EndpointResult{RefP95: 1000, DisgoP95: 600, Profile: "x"}
	if r3.Gate() {
		t.Fatal("profile never rescues a miss of the 2x floor")
	}
}

func TestSpeedup(t *testing.T) {
	if got := Speedup(1000, 100); got != 10 {
		t.Fatalf("got %v", got)
	}
	if Speedup(1000, 0) != 0 {
		t.Fatal("zero disgo p95 has no speedup")
	}
}

func TestGateValidatesProfile(t *testing.T) {
	for _, p := range []string{"", "  ", "x", "db 70%: ", "db %: q", "db 1000%: q", "70%: q", "db 70% q"} {
		r := EndpointResult{RefP95: 1000, DisgoP95: 400, Profile: p}
		if r.Gate() {
			t.Fatalf("profile %q must not count", p)
		}
	}
	for _, p := range []string{"db 70%: topic list query", "  db 5%: json encode \n"} {
		r := EndpointResult{RefP95: 1000, DisgoP95: 400, Profile: p}
		if !r.Gate() {
			t.Fatalf("profile %q must count", p)
		}
	}
}

func TestSummarizeRecordsMeanBodyBytes(t *testing.T) {
	r := Summarize([]Sample{{Latency: 1, Status: 200, Bytes: 100}, {Latency: 1, Status: 200, Bytes: 300}})
	if r.BodyBytes != 200 {
		t.Fatalf("BodyBytes = %d, want 200", r.BodyBytes)
	}
}

// Two sides answering bodies of very different sizes are probably not
// serving the same page (an error page, a redirect, another layout).
func TestBodyDivergence(t *testing.T) {
	for _, c := range []struct {
		ref, disgo int64
		flagged    bool
	}{{1000, 1100, false}, {1000, 600, false}, {1000, 400, true}, {400, 1000, true}, {0, 10, true}, {0, 0, false}} {
		if got := BodyDivergence(c.ref, c.disgo) != ""; got != c.flagged {
			t.Errorf("BodyDivergence(%d, %d) flagged %v, want %v", c.ref, c.disgo, got, c.flagged)
		}
	}
}
