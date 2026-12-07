package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	tsRe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$`)
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	dbTsRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}(:\d{2})?)?$`)
)

// NormalizeJSON parses raw and replaces timestamps with "<time>" and values of
// idKeys (key -> table) with learned id symbols.
func NormalizeJSON(raw []byte, ids *IDMap, idKeys map[string]string) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	var v any
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("trailing data after JSON value")
	}
	return normalizeValue(v, ids, idKeys, tsRe, ""), nil
}

func normalizeValue(v any, ids *IDMap, idKeys map[string]string, ts *regexp.Regexp, selfTable string) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			if tbl := idKeys[k]; tbl != "" {
				if s, ok := symbolFor(ids, tbl, e); ok {
					out[k] = s
					continue
				}
			}
			if k == "id" && selfTable != "" {
				if s, ok := symbolFor(ids, selfTable, e); ok {
					out[k] = s
					continue
				}
			}
			out[k] = normalizeValue(e, ids, idKeys, ts, "")
			if setKeys[k] {
				sortByID(out[k])
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normalizeValue(e, ids, idKeys, ts, "")
		}
		return out
	case string:
		if ts.MatchString(x) {
			return "<time>"
		}
		if dateRe.MatchString(x) {
			return "<date>"
		}
	}
	return v
}

func symbolFor(ids *IDMap, table string, v any) (string, bool) {
	switch x := v.(type) {
	case json.Number:
		id, err := x.Int64()
		if err != nil {
			return "", false
		}
		return ids.Symbol(table, id)
	case float64:
		if x != float64(int64(x)) {
			return "", false
		}
		return ids.Symbol(table, int64(x))
	}
	return "", false
}

// Difference is one mismatch between reference and Disgo at a path.
type Difference struct {
	Path  string `json:"path"`
	Ref   string `json:"ref"`
	Disgo string `json:"disgo"`
}

// DiffValues deeply compares two decoded JSON values.
func DiffValues(ref, disgo any) []Difference {
	var out []Difference
	diffAt("$", ref, disgo, &out)
	return out
}

const absent = "<absent>"

func show(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func diffAt(path string, a, b any, out *[]Difference) {
	switch x := a.(type) {
	case map[string]any:
		if y, ok := b.(map[string]any); ok {
			diffMaps(path, x, y, out)
			return
		}
	case []any:
		if y, ok := b.([]any); ok {
			diffSlices(path, x, y, out)
			return
		}
	}
	if as, ok := numStr(a); ok {
		if bs, ok := numStr(b); ok && as == bs {
			return
		}
	} else if reflect.DeepEqual(a, b) {
		return
	}
	*out = append(*out, Difference{path, show(a), show(b)})
}

func diffMaps(path string, x, y map[string]any, out *[]Difference) {
	keys := map[string]bool{}
	for k := range x {
		keys[k] = true
	}
	for k := range y {
		keys[k] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		xv, xo := x[k]
		yv, yo := y[k]
		p := path + "." + k
		switch {
		case !xo:
			*out = append(*out, Difference{p, absent, show(yv)})
		case !yo:
			*out = append(*out, Difference{p, show(xv), absent})
		default:
			diffAt(p, xv, yv, out)
		}
	}
}

func diffSlices(path string, x, y []any, out *[]Difference) {
	n := max(len(x), len(y))
	for i := 0; i < n; i++ {
		p := fmt.Sprintf("%s[%d]", path, i)
		switch {
		case i >= len(x):
			*out = append(*out, Difference{p, absent, show(y[i])})
		case i >= len(y):
			*out = append(*out, Difference{p, show(x[i]), absent})
		default:
			diffAt(p, x[i], y[i], out)
		}
	}
}

func prefixDiffs(prefix string, ds []Difference) []Difference {
	for i := range ds {
		ds[i].Path = prefix + strings.TrimPrefix(ds[i].Path, "$")
	}
	return ds
}

// numStr renders json.Number/float64 canonically so numbers compare exactly.
func numStr(v any) (string, bool) {
	switch x := v.(type) {
	case json.Number:
		return x.String(), true
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), true
	}
	return "", false
}

// setKeys are arrays compared as sets of objects (ordered by "id"): the
// reference draws suggested topics at random (RandomTopicSelector) and
// orders them by category only, so the order of topics tied on category
// is not reproducible from the database state (M1 Task 11 ruling; corpus
// cases keep the random pool within the over-selection so the set is).
var setKeys = map[string]bool{"suggested_topics": true}

func sortByID(v any) {
	items, ok := v.([]any)
	if !ok {
		return
	}
	key := func(e any) string {
		m, _ := e.(map[string]any)
		s, _ := numStr(m["id"])
		return fmt.Sprintf("%020s", s)
	}
	sort.SliceStable(items, func(i, j int) bool { return key(items[i]) < key(items[j]) })
}
