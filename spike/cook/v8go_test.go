//go:build v8go

package cook

import (
	"os"
	"strings"
	"testing"
)

func TestV8goRecyclesAndStillCooks(t *testing.T) {
	if _, err := os.Stat("bundle/cook-options.json"); err != nil {
		t.Skip("bundle not fetched; run spike/cook/fetch-bundle.sh")
	}
	b, err := LoadBundle("bundle")
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewV8go(b, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = e.Close() }()
	for range 5 {
		out, err := e.Cook("**hi**", nil, NewHelperReplay(nil))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "<strong>hi</strong>") {
			t.Fatalf("out = %q", out)
		}
	}
	if got := e.Stats()["recycles"]; got != 2 {
		t.Fatalf("recycles = %v, want 2", got)
	}
}
