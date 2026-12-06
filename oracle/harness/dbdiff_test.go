package harness

import (
	"encoding/json"
	"testing"
)

func row(kv ...any) map[string]any {
	m := map[string]any{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return m
}

func snapOf(table string, pk []string, vol map[string][]string, rows ...map[string]any) dbSnap {
	return dbSnap{table: buildSnap(table, pk, rows, vol)}
}

func TestChangeSetInsertUpdateDelete(t *testing.T) {
	pk := []string{"id"}
	before := snapOf("t", pk, nil, row("id", 1, "v", "a"), row("id", 2, "v", "b"), row("id", 3, "v", "c"))
	after := snapOf("t", pk, nil, row("id", 1, "v", "a"), row("id", 2, "v", "B"), row("id", 4, "v", "d"))
	cs := changeSet(before, after)["t"]
	if cs == nil || len(cs.Upserts) != 2 || len(cs.Deletes) != 1 || cs.Deletes[0]["id"] != 3 {
		t.Fatalf("%+v", cs)
	}
}

func TestChangeSetVanishedTable(t *testing.T) {
	before := snapOf("t", []string{"id"}, nil, row("id", 1))
	cs := changeSet(before, dbSnap{})["t"]
	if cs == nil || len(cs.Deletes) != 1 {
		t.Fatalf("%+v", cs)
	}
}

func TestChangeSetVolatileOnlyIsNoChange(t *testing.T) {
	vol := map[string][]string{"*": {"updated_at"}}
	before := snapOf("t", []string{"id"}, vol, row("id", 1, "updated_at", "x"))
	after := snapOf("t", []string{"id"}, vol, row("id", 1, "updated_at", "y"))
	if cs := changeSet(before, after); len(cs) != 0 {
		t.Fatalf("%+v", cs)
	}
}

func TestChangeSetNoPKMultiplicity(t *testing.T) {
	r := row("a", 1)
	before := snapOf("n", nil, nil, row("a", 1))
	after := snapOf("n", nil, nil, row("a", 1), row("a", 1), row("a", 1))
	cs := changeSet(before, after)["n"]
	if cs == nil || len(cs.Upserts) != 2 || len(cs.Deletes) != 0 {
		t.Fatalf("dup insert: %+v", cs)
	}
	cs = changeSet(after, before)["n"]
	if cs == nil || len(cs.Deletes) != 2 {
		t.Fatalf("dup delete: %+v", cs)
	}
	// update of a no-PK row = one delete + one insert, and learns no ids
	upd := snapOf("n", nil, nil, row("a", 2, "id", 9))
	old := snapOf("n", nil, nil, row("a", 1, "id", 9))
	cs = changeSet(old, upd)["n"]
	if len(cs.Upserts) != 1 || len(cs.Deletes) != 1 {
		t.Fatalf("%+v", cs)
	}
	if len(newIDs(old, upd)) != 0 {
		t.Fatal("no-PK tables must not learn ids")
	}
	_ = r
}

func TestNewIDsOnlyForInsertedPKRows(t *testing.T) {
	pk := []string{"id"}
	before := snapOf("t", pk, nil, row("id", jn("1"), "v", "a"))
	after := snapOf("t", pk, nil, row("id", jn("1"), "v", "z"), row("id", jn("7"), "v", "n"), row("id", jn("6"), "v", "n"))
	ids := newIDs(before, after)["t"]
	if len(ids) != 2 || ids[0] != 6 || ids[1] != 7 {
		t.Fatalf("%v", ids)
	}
}

func jn(s string) json.Number { return json.Number(s) }

func TestIgnoredTablesComeFromVolatile(t *testing.T) {
	v := map[string][]string{"ignore_tables": {"application_requests"}, "users": {"updated_at"}}
	if !ignoredTable(v, "application_requests") || ignoredTable(v, "users") {
		t.Fatal("ignore_tables lookup wrong")
	}
}
