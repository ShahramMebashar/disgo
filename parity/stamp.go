package parity

import (
	"fmt"
	"os/exec"
	"strings"
)

// DirtyFiles lists what makes the work tree at root differ from HEAD:
// changed tracked files and untracked, non-ignored files, except the
// EvidenceOnly paths. `git describe --dirty` misses the untracked ones.
func DirtyFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git status: %w", err)
	}
	var files []string
	entries := strings.Split(string(out), "\x00")
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 4 {
			continue
		}
		if e[0] == 'R' || e[0] == 'C' {
			i++ // the rename's or copy's source path follows
		}
		if f := e[3:]; !isEvidenceOnly(f) {
			files = append(files, f)
		}
	}
	return files, nil
}

// TreeCommit is the commit evidence produced at root now stands for:
// `git describe --long --always --abbrev=40`, with "-dirty" when DirtyFiles lists
// anything.
func TreeCommit(root string) (string, error) {
	desc, err := git(root, "describe", "--long", "--always", "--abbrev=40")
	if err != nil {
		return "", err
	}
	dirty, err := DirtyFiles(root)
	if err != nil {
		return "", err
	}
	if len(dirty) > 0 {
		desc += "-dirty"
	}
	return desc, nil
}

// StampStale lists why evidence of kind stamped with commit (TreeCommit
// output) cannot stand for HEAD at root: no or an unparseable stamp, a
// dirty tree, or a change since outside the EvidenceOnly paths.
func StampStale(root, kind, commit string) ([]string, error) {
	head, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	var changed []string
	if sha, _, err := BenchCommitSHA(commit); err == nil && sha != head {
		out, err := git(root, "diff", "--name-only", "--no-renames", sha, head)
		if err != nil {
			return nil, fmt.Errorf("%s commit %s: %w", kind, sha, err)
		}
		changed = strings.Fields(out)
	}
	return commitProblems(kind, commit, head, changed), nil
}

// rerun is the command that produces each kind of evidence.
var rerun = map[string]string{"bench": "`make bench`", "test": "`make ci`", "oracle": "`make ci-oracle`", "e2e": "`make ci-e2e`"}

// commitProblems is StampStale's verdict once head and the files changed
// since the stamp's commit are known.
func commitProblems(kind, commit, head string, changed []string) []string {
	sha, dirty, err := BenchCommitSHA(commit)
	switch {
	case err != nil:
		return []string{fmt.Sprintf("%s: %v", kind, err)}
	case dirty:
		return []string{fmt.Sprintf("%s results come from a dirty tree (%s): rerun %s on a clean checkout", kind, commit, rerun[kind])}
	case sha != head:
		for _, f := range changed {
			if !isEvidenceOnly(f) {
				return []string{fmt.Sprintf("%s results are for commit %s, HEAD is %s (%s changed since): rerun %s", kind, sha, head, f, rerun[kind])}
			}
		}
	}
	return nil
}
