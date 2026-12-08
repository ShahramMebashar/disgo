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
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	dbTsRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}(:\d{2})?)?$`)
)

// normalizer rewrites learned ids to symbols and masks volatile values.
type normalizer struct {
	ids    *IDMap
	idKeys map[string]string
	// rowTimes masks every timestamp (dbTsRe) and date: DB rows reach the
	// diff only when the case inserted or updated them, so their times are
	// the request's.
	rowTimes bool
	// volatile are JSON keys whose values differ per run (oracle/volatile.yaml
	// json_keys); a timestamp there keeps its format signature.
	volatile map[string]bool
}

// NormalizeJSON parses raw and replaces values of idKeys (key -> table)
// with learned id symbols. Every other value, timestamps included, is
// compared exactly, except under a volatile key, where a timestamp keeps
// only its format (VolatileValue).
func NormalizeJSON(raw []byte, ids *IDMap, idKeys map[string]string, volatile []string) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	var v any
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("trailing data after JSON value")
	}
	n := normalizer{ids: ids, idKeys: idKeys, volatile: map[string]bool{}}
	for _, k := range volatile {
		n.volatile[k] = true
	}
	return n.value(v, ""), nil
}

func (n normalizer) value(v any, selfTable string) any {
	switch x := v.(type) {
	case map[string]any:
		return n.object(x, selfTable)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = n.value(e, "")
		}
		return out
	case string:
		if n.rowTimes && dbTsRe.MatchString(x) {
			return "<time>"
		}
		if n.rowTimes && dateRe.MatchString(x) {
			return "<date>"
		}
	}
	return v
}

// object normalizes each member; selfTable names the table whose ids the
// object's own "id" is (a DB row), "" for none.
func (n normalizer) object(x map[string]any, selfTable string) map[string]any {
	out := make(map[string]any, len(x))
	for k, e := range x {
		tbl := n.idKeys[k]
		if k == "id" && selfTable != "" {
			tbl = selfTable
		}
		if tbl != "" {
			if s, ok := symbolFor(n.ids, tbl, e); ok {
				out[k] = s
				continue
			}
		}
		if n.volatile[k] {
			out[k] = VolatileValue(e)
			continue
		}
		out[k] = n.value(e, "")
		if setKeys[k] {
			sortByID(out[k])
		}
	}
	return out
}

// tsRe is an ISO-8601 timestamp, its fraction and zone captured.
var tsRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$`)

// VolatileValue masks a volatile value: a timestamp becomes
// "<time:<fraction digits>:<zone form>>" (its format is still compared),
// a date "<date>", null stays null, anything else "<volatile:<JSON type>>".
func VolatileValue(v any) any {
	switch x := v.(type) {
	case nil:
		return nil
	case string:
		if m := tsRe.FindStringSubmatch(x); m != nil {
			zone := "Z"
			if m[2] != "Z" {
				zone = "offset"
			}
			return fmt.Sprintf("<time:%d:%s>", max(len(m[1])-1, 0), zone)
		}
		if dateRe.MatchString(x) {
			return "<date>"
		}
		return "<volatile:string>"
	case json.Number, float64:
		return "<volatile:number>"
	case bool:
		return "<volatile:bool>"
	}
	return fmt.Sprintf("<volatile:%T>", v)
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
