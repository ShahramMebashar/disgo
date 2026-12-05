package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
)

// sampleInputs returns n inputs chosen by a seeded shuffle, in a stable order.
// n >= len(ins) returns ins unchanged.
func sampleInputs(ins []Input, n int, seed uint64) []Input {
	if n >= len(ins) {
		return ins
	}
	idx := rand.New(rand.NewPCG(seed, seed)).Perm(len(ins))[:n]
	sort.Ints(idx)
	out := make([]Input, n)
	for i, j := range idx {
		out[i] = ins[j]
	}
	return out
}

// loadEntries reads a corpus jsonl file keyed by entry ID.
func loadEntries(path string) (map[string]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	m := map[string]Entry{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		m[e.ID] = e
	}
	return m, sc.Err()
}

// verifyCorpus re-records ins from the reference and fails on any difference
// from the committed corpus at path. It never writes the corpus.
func verifyCorpus(ctx context.Context, ref, pg, path string, ins []Input) error {
	want, err := loadEntries(path)
	if err != nil {
		return err
	}
	if err := resetReference(ctx, ref, pg); err != nil {
		return err
	}
	diffs := 0
	for i, in := range ins {
		got, err := recordOne(ctx, ref, in)
		if err != nil {
			return fmt.Errorf("input %d (%s): %w", i, in.Source, err)
		}
		w, ok := want[got.ID]
		if !ok {
			fmt.Fprintf(os.Stderr, "cookcorpus: %s (%s): missing from %s\n", got.ID, in.Source, path)
			diffs++
			continue
		}
		if !sameEntry(w, got) {
			fmt.Fprintf(os.Stderr, "cookcorpus: %s (%s): recorded output differs from %s\n", got.ID, in.Source, path)
			diffs++
		}
	}
	if diffs > 0 {
		return fmt.Errorf("%d of %d sampled entries differ", diffs, len(ins))
	}
	fmt.Fprintf(os.Stderr, "cookcorpus: verified %d entries against %s\n", len(ins), path)
	return nil
}

func sameEntry(a, b Entry) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}
