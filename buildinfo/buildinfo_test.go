package buildinfo

import "testing"

func TestRevisionPrefersLinkerCommit(t *testing.T) {
	old := Commit
	t.Cleanup(func() { Commit = old })
	Commit = "v1.2.3-4-gabcdef"
	if got := Revision(); got != "v1.2.3-4-gabcdef" {
		t.Fatalf("Revision() = %q", got)
	}
}
