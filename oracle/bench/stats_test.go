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
