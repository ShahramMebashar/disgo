package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRecordStoresReferenceErrorAsExpectedOutcome(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cooked":null,"error":"invalid byte sequence","helper_calls":[]}`))
	}))
	defer srv.Close()
	e, err := recordOne(context.Background(), srv.URL, Input{Raw: "\xff"})
	if err != nil || e.Error == "" || e.Cooked != nil {
		t.Fatalf("%+v %v", e, err)
	}
}

func TestRecordIDIsStableHashOfRaw(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"cooked":"<p>x</p>","error":null,"helper_calls":[]}`))
	}))
	defer srv.Close()
	ctx := context.Background()
	a, _ := recordOne(ctx, srv.URL, Input{Raw: "a"})
	b, _ := recordOne(ctx, srv.URL, Input{Raw: "a"})
	c, _ := recordOne(ctx, srv.URL, Input{Raw: "b"})
	if a.ID != b.ID || a.ID == c.ID || len(a.ID) != 16 {
		t.Fatalf("ids %q %q %q", a.ID, b.ID, c.ID)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	a, b, c := generate(50, 1), generate(50, 1), generate(50, 2)
	if len(a) != 50 || !reflect.DeepEqual(a, b) || reflect.DeepEqual(a, c) {
		t.Fatal("generate not deterministic or seed-insensitive")
	}
}

func TestRecordNon2xxIsHardError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"raw must be a string"}`))
	}))
	defer srv.Close()
	if _, err := recordOne(context.Background(), srv.URL, Input{Raw: "a"}); err == nil {
		t.Fatal("422 must abort")
	}
}

func TestIDCoversOptsAndGenerateIsUnique(t *testing.T) {
	a := entryID("x", nil)
	b := entryID("x", map[string]any{"sanitize": false})
	c := entryID("x", map[string]any{})
	if a == b || a != c {
		t.Fatalf("%s %s %s", a, b, c)
	}
	seen := map[string]bool{}
	for _, in := range generate(2000, 1) {
		if seen[in.Raw] {
			t.Fatal("duplicate raw")
		}
		seen[in.Raw] = true
	}
}

func TestRecordSendsOpts(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		_, _ = w.Write([]byte(`{"cooked":"x","error":null,"helper_calls":[]}`))
	}))
	defer srv.Close()
	_, err := recordOne(context.Background(), srv.URL, Input{Raw: "a", Opts: map[string]any{"sanitize": false}})
	if err != nil || got != `{"opts":{"sanitize":false},"raw":"a"}` {
		t.Fatalf("%v %s", err, got)
	}
}

func TestSampleInputsDeterministicSubset(t *testing.T) {
	ins := generate(100, 1)
	a, b, c := sampleInputs(ins, 10, 1), sampleInputs(ins, 10, 1), sampleInputs(ins, 10, 2)
	if len(a) != 10 || !reflect.DeepEqual(a, b) || reflect.DeepEqual(a, c) {
		t.Fatal("sample not deterministic or seed-insensitive")
	}
	if got := sampleInputs(ins, 500, 1); len(got) != 100 {
		t.Fatalf("oversize sample len %d", len(got))
	}
}

func TestLoadEntriesAndSameEntryDetectDifference(t *testing.T) {
	cooked := "<p>x</p>"
	e := Entry{ID: "abc", Source: "s", Raw: "a", Opts: map[string]any{}, Cooked: &cooked, HelperCalls: json.RawMessage("[]")}
	line, _ := json.Marshal(e)
	path := filepath.Join(t.TempDir(), "c.jsonl")
	if err := os.WriteFile(path, append(line, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	want, err := loadEntries(path)
	if err != nil || !sameEntry(want["abc"], e) {
		t.Fatalf("roundtrip %v", err)
	}
	other := "<p>y</p>"
	e.Cooked = &other
	if sameEntry(want["abc"], e) {
		t.Fatal("difference not detected")
	}
}

func TestGenerateCoversNonASCII(t *testing.T) {
	var zwj, cjk, rtl bool
	for _, in := range generate(500, 1) {
		zwj = zwj || strings.Contains(in.Raw, "\u200d")
		cjk = cjk || strings.ContainsAny(in.Raw, "論日한")
		rtl = rtl || strings.ContainsAny(in.Raw, "مש")
	}
	if !zwj || !cjk || !rtl {
		t.Fatalf("zwj=%v cjk=%v rtl=%v", zwj, cjk, rtl)
	}
}
