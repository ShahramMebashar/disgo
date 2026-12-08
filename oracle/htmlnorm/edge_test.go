package htmlnorm

import (
	"testing"
	"testing/iotest"
)

func TestNormalizeReportsReadErrors(t *testing.T) {
	if _, err := Normalize(iotest.ErrReader(iotest.ErrTimeout)); err == nil {
		t.Fatal("a failing reader must be an error")
	}
}

func TestTagStartsAtEndOfInput(t *testing.T) {
	if !tagStarts("<html", "<html") || tagStarts("<htmlx", "<html") {
		t.Fatal("tagStarts boundary")
	}
}

// A child only the Disgo side has is reported at its own path; doctypes
// compare with their public identifiers; whitespace-only text collapses to
// one space and adjacent text (split by a dropped comment) merges.
func TestDiffEdges(t *testing.T) {
	d := mustDiff(t, `<div><p>a</p></div>`, `<div><p>a</p><p>b</p></div>`)
	if len(d) != 1 {
		t.Fatalf("extra Disgo child: %+v", d)
	}
	d = mustDiff(t, `<!DOCTYPE html><html><body></body></html>`,
		`<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "x"><html><body></body></html>`)
	if len(d) != 1 {
		t.Fatalf("doctype difference: %+v", d)
	}
	requireEqual(t, `<span>a<!-- c -->b</span>`, `<span>ab</span>`)
	if collapse("") != "" || collapse(" \n ") != " " {
		t.Fatal("collapse of empty and whitespace-only text")
	}
}
