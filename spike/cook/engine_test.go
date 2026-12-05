package cook

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelperReplayAnswersRecordedCall(t *testing.T) {
	h := NewHelperReplay([]HelperCall{{Method: "format_username", Args: []byte(`["alice"]`), Result: []byte(`"alice"`)}})
	got, err := h.CallJSON("format_username", []byte(`["alice"]`))
	if err != nil {
		t.Fatalf("CallJSON: %v", err)
	}
	if string(got) != `"alice"` {
		t.Fatalf("got %s, want \"alice\"", got)
	}
	if len(h.Misses()) != 0 {
		t.Fatalf("misses = %v", h.Misses())
	}
}

func TestHelperReplayErrorsOnUnrecordedCall(t *testing.T) {
	h := NewHelperReplay([]HelperCall{{Method: "format_username", Args: []byte(`["alice"]`), Result: []byte(`"alice"`)}})
	if _, err := h.CallJSON("format_username", []byte(`["bob"]`)); err == nil {
		t.Fatal("want error for unrecorded args")
	}
	if len(h.Misses()) != 1 {
		t.Fatalf("misses = %v, want 1", h.Misses())
	}
}

type fakeEngine struct {
	out string
	err error
}

func (f fakeEngine) Name() string { return "fake" }
func (f fakeEngine) Cook(string, map[string]any, HelperReplay) (string, error) {
	return f.out, f.err
}
func (f fakeEngine) Close() error { return nil }

func TestRunCorpusCountsNormalizedEquality(t *testing.T) {
	ref := `<p><a href="/x" class="c">x</a></p>`
	e := fakeEngine{out: `<p><a class="c" href="/x">x</a></p>`}
	r := RunCorpus(e, []Entry{{ID: "a", Raw: "x", Cooked: ref}})
	if r.Total != 1 || r.NormalizedEqual != 1 || r.Exact != 0 {
		t.Fatalf("result = %+v", r)
	}
}

func TestRunCorpusMatchesReferenceErrors(t *testing.T) {
	e := fakeEngine{err: errors.New("boom")}
	r := RunCorpus(e, []Entry{{ID: "a", Raw: "x", Error: "MiniRacer::RuntimeError: boom"}})
	if r.NormalizedEqual != 1 || r.Errors != 1 {
		t.Fatalf("result = %+v", r)
	}
}

func TestGojaCooksBold(t *testing.T) {
	dir := filepath.Join("bundle")
	if _, err := os.Stat(filepath.Join(dir, "cook-options.json")); err != nil {
		t.Skip("bundle not fetched; run spike/cook/fetch-bundle.sh")
	}
	b, err := LoadBundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewGoja(b)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = e.Close() }()
	out, err := e.Cook("**hi**", nil, NewHelperReplay(nil))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<strong>hi</strong>") {
		t.Fatalf("out = %q", out)
	}
}

func TestSampleIsDeterministicAndOrdered(t *testing.T) {
	var es []Entry
	for i := range 100 {
		es = append(es, Entry{ID: string(rune('a' + i%26)), Raw: strings.Repeat("x", i)})
	}
	a, b := Sample(es, 10, 1), Sample(es, 10, 1)
	if len(a) != 10 {
		t.Fatalf("len = %d", len(a))
	}
	for i := range a {
		if a[i].Raw != b[i].Raw {
			t.Fatal("sample not deterministic")
		}
		if i > 0 && len(a[i].Raw) <= len(a[i-1].Raw) {
			t.Fatal("sample not in corpus order")
		}
	}
}
