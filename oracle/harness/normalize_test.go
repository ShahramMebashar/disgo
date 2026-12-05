package harness

import "testing"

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
