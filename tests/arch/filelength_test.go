package arch

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const maxGoFileLines = 500

func TestHandWrittenGoFilesUnder500Lines(t *testing.T) {
	root := repoRoot(t)
	skip := map[string]bool{"_reference": true, "node_modules": true, ".superpowers": true, "vendor": true, "testdata": true, ".git": true}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skip[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		n, generated, err := countLines(p)
		if err != nil {
			return err
		}
		if !generated && n > maxGoFileLines {
			rel, _ := filepath.Rel(root, p)
			t.Errorf("%s has %d lines (max %d)", rel, n, maxGoFileLines)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// countLines returns the line count of path and whether it carries a "Code generated" header.
func countLines(path string) (int, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	n, generated := 0, false
	for sc.Scan() {
		n++
		if n <= 20 && strings.HasPrefix(sc.Text(), "// Code generated") {
			generated = true
		}
	}
	return n, generated, sc.Err()
}
