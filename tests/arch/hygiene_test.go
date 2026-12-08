package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var hygieneSkip = map[string]bool{"_reference": true, "node_modules": true, ".superpowers": true, "vendor": true,
	"testdata": true, ".git": true, "public": true, "storage": true, "oracle/out": true}

// walkSources calls fn for every file under the repository whose name ends
// in one of exts, skipping vendored, generated and reference trees.
func walkSources(t *testing.T, exts []string, fn func(rel, path string)) {
	t.Helper()
	root := repoRoot(t)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			if hygieneSkip[d.Name()] || hygieneSkip[filepath.ToSlash(rel)] || (p != root && strings.HasPrefix(d.Name(), ".") && d.Name() != ".github") {
				return filepath.SkipDir
			}
			return nil
		}
		for _, e := range exts {
			if strings.HasSuffix(p, e) || d.Name() == e {
				fn(filepath.ToSlash(rel), p)
				return nil
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// todoRe matches a to-do or fix-me marker and the issue link that may
// follow it, as in <marker>(#12). The words are split so this file passes.
var todoRe = regexp.MustCompile(`\b(` + "TO" + `DO|` + "FIX" + `ME)\b(?:\s*\((#\d+|https?://[^)]+)\))?`)

// Spec §9: no new to-do marker without a linked issue, in Go, TS, shell,
// YAML and Makefile sources.
func TestNoTODOWithoutLinkedIssue(t *testing.T) {
	walkSources(t, []string{".go", ".ts", ".tsx", ".sh", ".yml", ".yaml", "Makefile"}, func(rel, p string) {
		if strings.HasPrefix(rel, "domain/settings/zz_generated") || strings.HasPrefix(rel, "resources/locales/") {
			return
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			for _, m := range todoRe.FindAllStringSubmatch(line, -1) {
				if m[2] == "" {
					t.Errorf("%s:%d: %s without a linked issue", rel, i+1, m[1])
				}
			}
		}
	})
}

// Spec §9: every exported identifier in non-test Go code has a doc comment.
func TestExportedIdentifiersDocumented(t *testing.T) {
	walkSources(t, []string{".go"}, func(rel, p string) {
		if strings.HasSuffix(rel, "_test.go") {
			return
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		if ast.IsGenerated(f) || f.Name.Name == "main" {
			return
		}
		for _, name := range undocumented(f) {
			t.Errorf("%s: exported %s has no doc comment", rel, name)
		}
	})
}

func undocumented(f *ast.File) []string {
	var out []string
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() && d.Doc == nil && (d.Recv == nil || exportedRecv(d.Recv)) {
				out = append(out, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				for _, n := range specNames(s) {
					if n.IsExported() && d.Doc == nil && specDoc(s) == nil {
						out = append(out, n.Name)
					}
				}
			}
		}
	}
	return out
}

func exportedRecv(r *ast.FieldList) bool {
	t := r.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.IsExported()
		default:
			return false
		}
	}
}

func specNames(s ast.Spec) []*ast.Ident {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return []*ast.Ident{s.Name}
	case *ast.ValueSpec:
		return s.Names
	}
	return nil
}

func specDoc(s ast.Spec) *ast.CommentGroup {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return s.Doc
	case *ast.ValueSpec:
		if s.Doc != nil {
			return s.Doc
		}
		return s.Comment
	}
	return nil
}
