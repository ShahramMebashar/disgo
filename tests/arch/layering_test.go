package arch

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDomainDoesNotImportFrameworkOrOuterLayers(t *testing.T) {
	deps := goListDeps(t, "app/domain/...") // runs `go list -deps -f '{{.ImportPath}}' app/domain/...` from repo root
	if len(deps) == 0 {
		t.Fatal("no domain packages found")
	}
	for _, d := range deps {
		for _, banned := range []string{"go.laravel.com", "app/compat", "app/store"} {
			if d == banned || strings.HasPrefix(d, banned+"/") {
				t.Errorf("domain depends on %s", d)
			}
		}
	}
}

// goListDeps returns the import paths of pattern and its dependencies, run from
// the module root. It returns nil if go list fails, so the caller reports
// "no domain packages found" rather than a raw exec error.
func goListDeps(t *testing.T, pattern string) []string {
	t.Helper()
	root := repoRoot(t)
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", pattern)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var deps []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			deps = append(deps, line)
		}
	}
	return deps
}

// repoRoot walks up from the test's working directory to the directory holding go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above test directory")
		}
		dir = parent
	}
}

func TestCompatFilesCarryDerivedNotice(t *testing.T) {
	root := repoRoot(t)
	n := 0
	err := filepath.WalkDir(filepath.Join(root, "compat"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "doc.go" {
			return nil
		}
		// compat/testapi is the disgotest-only harness API, not Discourse-derived.
		if strings.HasPrefix(filepath.ToSlash(p), filepath.ToSlash(filepath.Join(root, "compat", "testapi"))+"/") {
			return nil
		}
		n++
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, want := range []string{"Derived from Discourse", "GPLv2"} {
			if !strings.Contains(string(b), want) {
				rel, _ := filepath.Rel(root, p)
				t.Errorf("%s lacks %q derived-file notice", rel, want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no compat files found")
	}
}
