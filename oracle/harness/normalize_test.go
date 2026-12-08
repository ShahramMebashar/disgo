package harness

import (
	"encoding/json"
	"testing"
)

// Timestamps and dates compare exactly: both sides start from the same
// template, so only a value the request makes may differ.
func TestNormalizeJSONComparesTimesExactly(t *testing.T) {
	a, _ := NormalizeJSON([]byte(`{"b":1,"created_at":"2026-12-05T10:00:00.000Z","d":"2026-12-05"}`), &IDMap{}, nil, nil)
	b, _ := NormalizeJSON([]byte(`{"d":"2026-12-05","created_at":"2026-12-05T10:00:00.000Z","b":1}`), &IDMap{}, nil, nil)
	if d := DiffValues(a, b); len(d) != 0 {
		t.Fatalf("expected equal, got %v", d)
	}
	c, _ := NormalizeJSON([]byte(`{"b":1,"created_at":"2026-12-05T10:00:01.000Z","d":"2026-12-06"}`), &IDMap{}, nil, nil)
	if d := DiffValues(a, c); len(d) != 2 {
		t.Fatalf("want the time and the date to differ, got %v", d)
	}
}

// A volatile key keeps the timestamp's format: precision and zone form.
func TestVolatileKeyMasksTimeButKeepsItsFormat(t *testing.T) {
	vol := []string{"serverTime"}
	a, _ := NormalizeJSON([]byte(`{"serverTime":"2026-12-05T10:00:00.123Z","x":1}`), &IDMap{}, nil, vol)
	b, _ := NormalizeJSON([]byte(`{"serverTime":"2027-01-01T00:00:00.999Z","x":1}`), &IDMap{}, nil, vol)
	if d := DiffValues(a, b); len(d) != 0 {
		t.Fatalf("expected equal, got %v", d)
	}
	for _, other := range []string{`"2027-01-01T00:00:00Z"`, `"2027-01-01T00:00:00.999+00:00"`, `null`, `1`} {
		c, _ := NormalizeJSON([]byte(`{"serverTime":`+other+`,"x":1}`), &IDMap{}, nil, vol)
		if d := DiffValues(a, c); len(d) != 1 {
			t.Errorf("%s: want one difference, got %v", other, d)
		}
	}
}

func TestNormalizeJSONRewritesKnownIDKeys(t *testing.T) {
	m := &IDMap{}
	m.Learn("topics", []int64{57, 42})
	v, _ := NormalizeJSON([]byte(`{"topic_id":57,"id":57}`), m, map[string]string{"topic_id": "topics"}, nil)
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
	if _, err := NormalizeJSON([]byte(`{"a":1} garbage`), &IDMap{}, nil, nil); err == nil {
		t.Fatal("expected error")
	}
	if _, err := NormalizeJSON([]byte(`{"a":1}{"b":2}`), &IDMap{}, nil, nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestBigIntsCompareExactly(t *testing.T) {
	a, _ := NormalizeJSON([]byte(`{"n":9007199254740993}`), &IDMap{}, nil, nil)
	b, _ := NormalizeJSON([]byte(`{"n":9007199254740992}`), &IDMap{}, nil, nil)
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
	got := normalizer{ids: m, rowTimes: true}.value(row, "topics").(map[string]any)
	if got["id"] != "topics#1" || got["meta"].(map[string]any)["id"] != json.Number("5") {
		t.Fatalf("%v", got)
	}
}

// DB rows reach the diff only when the case wrote them: their times and
// dates are the request's and are masked.
func TestRowTimesMaskTimesAndDates(t *testing.T) {
	n := normalizer{ids: &IDMap{}, rowTimes: true}
	got := n.value(map[string]any{"t": "2026-12-05 10:00:00.123", "d": "2026-12-05", "x": "2026-12-05x"}, "").(map[string]any)
	if got["t"] != "<time>" || got["d"] != "<date>" || got["x"] != "2026-12-05x" {
		t.Fatalf("got %v", got)
	}
}

func TestSuggestedTopicsCompareAsSet(t *testing.T) {
	var ids IDMap
	a, err := NormalizeJSON([]byte(`{"suggested_topics":[{"id":12},{"id":5},{"id":101}],"other":[{"id":2},{"id":1}]}`), &ids, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NormalizeJSON([]byte(`{"suggested_topics":[{"id":101},{"id":12},{"id":5}],"other":[{"id":2},{"id":1}]}`), &ids, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d := DiffValues(a, b); len(d) != 0 {
		t.Fatalf("suggested_topics should compare as a set: %v", d)
	}
	c, _ := NormalizeJSON([]byte(`{"suggested_topics":[{"id":5}],"other":[{"id":1},{"id":2}]}`), &ids, nil, nil)
	if d := DiffValues(a, c); len(d) == 0 {
		t.Fatal("a different set and other arrays' order must still differ")
	}
}
