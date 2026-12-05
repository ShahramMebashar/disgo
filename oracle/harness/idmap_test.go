package harness

import "testing"

func TestIDMapSymbols(t *testing.T) {
	m := &IDMap{}
	m.Learn("posts", []int64{9, 3})
	if s, ok := m.Symbol("posts", 3); !ok || s != "posts#1" {
		t.Fatal(s, ok)
	}
	if s, ok := m.Symbol("posts", 9); !ok || s != "posts#2" {
		t.Fatal(s, ok)
	}
	if _, ok := m.Symbol("posts", 1); ok {
		t.Fatal("unknown id mapped")
	}
	if _, ok := m.Symbol("users", 3); ok {
		t.Fatal("unknown table mapped")
	}
}
