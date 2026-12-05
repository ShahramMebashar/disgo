package main

import (
	"strings"
	"testing"
)

func TestResetRejectsBadNames(t *testing.T) {
	err := run([]string{"reset", "-fixture", "Bad-Name", "-db", "disgo_ref"})
	if err == nil || !strings.Contains(err.Error(), "invalid fixture name") {
		t.Fatalf("err = %v, want invalid fixture name", err)
	}
	err = run([]string{"reset", "-fixture", "basic", "-db", "other"})
	if err == nil || !strings.Contains(err.Error(), "-db") {
		t.Fatalf("err = %v, want -db error", err)
	}
}
