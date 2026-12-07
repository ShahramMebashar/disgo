package harness

import (
	"encoding/json"
	"testing"
)

func TestNormalizeJSONReplacesTimestampsAndSortsKeys(t *testing.T) {
	a, _ := NormalizeJSON([]byte(`{"b":1,"created_at":"2026-12-05T10:00:00.000Z"}`), &IDMap{}, nil)
	b, _ := NormalizeJSON([]byte(`{"created_at":"2027-01-01T00:00:00Z","b":1}`), &IDMap{}, nil)
	if d := DiffValues(a, b); len(d) != 0 {
		t.Fatalf("expected equal, got %v", d)
	}
}

func TestNormalizeJSONRewritesKnownIDKeys(t *testing.T) {
	m := &IDMap{}
	m.Learn("topics", []int64{57, 42})
	v, _ := NormalizeJSON([]byte(`{"topic_id":57,"id":57}`), m, map[string]string{"topic_id": "topics"})
	want := map[string]any{"topic_id": "topics#2", "id": float64(57)}
	if d := DiffValues(v, want); len(d) != 0 {
		t.Fatal(d)
	}
}

func TestDiffValuesReportsJSONPath(t *testing.T) {
	d := DiffValues(map[string]any{"a": []any{1.0, 2.0}}, map[string]any{"a": []any{1.0, 3.0}})
	if len(d) != 1 || d[0].Path != "$.a[1]" {
		t.Fatalf("%+v", d)
	}
}

func TestNormalizeJSONRejectsTrailingData(t *testing.T) {
	if _, err := NormalizeJSON([]byte(`{"a":1} garbage`), &IDMap{}, nil); err == nil {
		t.Fatal("expected error")
	}
	if _, err := NormalizeJSON([]byte(`{"a":1}{"b":2}`), &IDMap{}, nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestBigIntsCompareExactly(t *testing.T) {
	a, _ := NormalizeJSON([]byte(`{"n":9007199254740993}`), &IDMap{}, nil)
	b, _ := NormalizeJSON([]byte(`{"n":9007199254740992}`), &IDMap{}, nil)
	if len(DiffValues(a, b)) != 1 {
		t.Fatal("bigints must differ")
	}
	if len(DiffValues(a, a)) != 0 {
		t.Fatal("same bigint must match")
	}
}

func TestNestedIDNotRewrittenWithParentTable(t *testing.T) {
	m := &IDMap{}
	m.Learn("topics", []int64{5})
	row := map[string]any{"id": json.Number("5"), "meta": map[string]any{"id": json.Number("5")}}
	got := normalizeValue(row, m, nil, dbTsRe, "topics").(map[string]any)
	if got["id"] != "topics#1" || got["meta"].(map[string]any)["id"] != json.Number("5") {
		t.Fatalf("%v", got)
	}
}

func TestNormalizeJSONReplacesDateOnly(t *testing.T) {
	a, _ := NormalizeJSON([]byte(`{"d":"2026-12-05","x":"2026-12-05x","n":["2020-01-01"]}`), &IDMap{}, nil)
	b, _ := NormalizeJSON([]byte(`{"d":"2027-01-01","x":"2026-12-05x","n":["1999-02-03"]}`), &IDMap{}, nil)
	if d := DiffValues(a, b); len(d) != 0 {
		t.Fatalf("expected equal, got %v", d)
	}
	m := a.(map[string]any)
	if m["d"] != "<date>" || m["x"] != "2026-12-05x" {
		t.Fatalf("got %v", m)
	}
}

func TestSuggestedTopicsCompareAsSet(t *testing.T) {
	var ids IDMap
	a, err := NormalizeJSON([]byte(`{"suggested_topics":[{"id":12},{"id":5},{"id":101}],"other":[{"id":2},{"id":1}]}`), &ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NormalizeJSON([]byte(`{"suggested_topics":[{"id":101},{"id":12},{"id":5}],"other":[{"id":2},{"id":1}]}`), &ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d := DiffValues(a, b); len(d) != 0 {
		t.Fatalf("suggested_topics should compare as a set: %v", d)
	}
	c, _ := NormalizeJSON([]byte(`{"suggested_topics":[{"id":5}],"other":[{"id":1},{"id":2}]}`), &ids, nil)
	if d := DiffValues(a, c); len(d) == 0 {
		t.Fatal("a different set and other arrays' order must still differ")
	}
}
