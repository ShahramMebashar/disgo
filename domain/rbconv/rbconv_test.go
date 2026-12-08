package rbconv_test

import (
	"math"
	"slices"
	"testing"

	"app/domain/rbconv"
)

func TestToI(t *testing.T) {
	for s, want := range map[string]int64{
		"": 0, "abc": 0, "12abc": 12, "  -7": -7, "+3": 3, "1_000": 1000, "1__0": 1, "_1": 0, "\t\n42": 42,
		"99999999999999999999999": math.MaxInt64, "-99999999999999999999999": math.MinInt64, "1e5": 1, "- 1": 0,
	} {
		if got := rbconv.ToI(s); got != want {
			t.Errorf("ToI(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestLeadingInt(t *testing.T) {
	if _, ok := rbconv.LeadingInt("x1"); ok {
		t.Error("LeadingInt(x1) ok")
	}
	if n, ok := rbconv.LeadingInt(" 5x"); !ok || n != 5 {
		t.Errorf("LeadingInt(' 5x') = %d %v", n, ok)
	}
}

func TestToF(t *testing.T) {
	for s, want := range map[string]float64{"": 0, "1.5x": 1.5, "2e3": 2000, "1_0.5": 10.5, "x": 0} {
		if got := rbconv.ToF(s); got != want {
			t.Errorf("ToF(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestInt4(t *testing.T) {
	for n, want := range map[int64]bool{0: true, math.MaxInt32: true, math.MinInt32: true, math.MaxInt32 + 1: false, math.MinInt32 - 1: false} {
		if got := rbconv.Int4(n); got != want {
			t.Errorf("Int4(%d) = %v, want %v", n, got, want)
		}
	}
}

func TestSplitAndJoin(t *testing.T) {
	if got := rbconv.Split("a||b||"); !slices.Equal(got, []string{"a", "", "b"}) {
		t.Errorf("Split = %q", got)
	}
	if got := rbconv.Split(""); len(got) != 0 {
		t.Errorf("Split(\"\") = %q", got)
	}
	if got := rbconv.JoinInts([]int{1, 2, 3}); got != "1, 2, 3" {
		t.Errorf("JoinInts = %q", got)
	}
}
