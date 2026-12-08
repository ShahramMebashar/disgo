package parity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Untracked files of any kind make the tree dirty; evidence-only paths
// (the plan, the gate checklist, bench reports) never do.
func TestTreeCommitCountsUntrackedFilesButNotEvidence(t *testing.T) {
	d, run, _, _ := newRepo(t)
	head := run("rev-parse", "HEAD")
	if c, err := TreeCommit(d); err != nil || c != head {
		t.Fatalf("clean tree = %q %v, want %s", c, err, head)
	}
	write(t, filepath.Join(d, "parity/gates/M1.md"), "Signed-off-by: someone\n")
	if c, _ := TreeCommit(d); c != head {
		t.Fatalf("an evidence-only change made the tree dirty: %q", c)
	}
	write(t, filepath.Join(d, "oracle/corpus/new.yaml"), "id: x\n")
	c, _ := TreeCommit(d)
	if c != head+"-dirty" {
		t.Fatalf("an untracked corpus file must make the tree dirty: %q", c)
	}
	if fs, _ := DirtyFiles(d); len(fs) != 1 || fs[0] != "oracle/corpus/new.yaml" {
		t.Fatalf("DirtyFiles = %v", fs)
	}
	if err := os.Remove(filepath.Join(d, "oracle/corpus/new.yaml")); err != nil {
		t.Fatal(err)
	}
	run("mv", "code.go", "moved.go")
	if fs, _ := DirtyFiles(d); len(fs) != 1 || fs[0] != "moved.go" {
		t.Fatalf("a staged rename = %v", fs)
	}
}

// A tagged HEAD still stamps a parsable commit (`--long` keeps the -g<sha>
// suffix a bare tag name would drop), and that stamp stands for HEAD.
func TestTreeCommitOnATaggedHead(t *testing.T) {
	d, run, _, _ := newRepo(t)
	head := run("rev-parse", "HEAD")
	run("tag", "-a", "v9.9", "-m", "v9.9")
	c, err := TreeCommit(d)
	if err != nil || c != "v9.9-0-g"+head {
		t.Fatalf("TreeCommit = %q %v, want v9.9-0-g%s", c, err, head)
	}
	if sha, dirty, err := BenchCommitSHA(c); err != nil || dirty || sha != head {
		t.Fatalf("BenchCommitSHA(%q) = %q %v %v", c, sha, dirty, err)
	}
	if ps, err := StampStale(d, "oracle", c); err != nil || len(ps) != 0 {
		t.Fatalf("StampStale = %v %v", ps, err)
	}
}

func TestStampStale(t *testing.T) {
	d, run, _, _ := newRepo(t)
	first := run("rev-parse", "HEAD")
	if ps, err := StampStale(d, "oracle", first); err != nil || len(ps) != 0 {
		t.Fatalf("fresh stamp: %v %v", ps, err)
	}
	for stamp, want := range map[string]string{"": "oracle", first + "-dirty": "dirty tree"} {
		if ps, _ := StampStale(d, "oracle", stamp); len(ps) != 1 || !strings.Contains(ps[0], want) {
			t.Errorf("stamp %q: %v, want %q", stamp, ps, want)
		}
	}
	write(t, filepath.Join(d, "docs/parity/bench-M1.md"), "report\n")
	run("add", ".")
	run("commit", "-qm", "report")
	if ps, _ := StampStale(d, "oracle", first); len(ps) != 0 {
		t.Fatalf("an evidence-only commit staled the stamp: %v", ps)
	}
	write(t, filepath.Join(d, "code.go"), "package main // changed\n")
	run("commit", "-qam", "code")
	if ps, _ := StampStale(d, "oracle", first); len(ps) != 1 || !strings.Contains(ps[0], "code.go") || !strings.Contains(ps[0], "make ci-oracle") {
		t.Fatalf("a code commit must stale the stamp: %v", ps)
	}
}
