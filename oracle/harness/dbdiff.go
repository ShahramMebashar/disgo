package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

type snapEntry struct {
	row   map[string]any
	count int
}

// tableSnap holds rows keyed by primary key; tables without a primary key
// are keyed by full row content with a multiplicity count.
type tableSnap struct {
	hasPK bool
	rows  map[string]*snapEntry
	keys  []string // snapshot order = ORDER BY pk / all columns
}

type dbSnap map[string]*tableSnap

func dbURL(admin, db string) (string, error) {
	u, err := url.Parse(admin)
	if err != nil {
		return "", err
	}
	u.Path = "/" + db
	return u.String(), nil
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

func snapshot(ctx context.Context, conn *pgx.Conn, volatile map[string][]string) (dbSnap, error) {
	trows, err := conn.Query(ctx, `SELECT table_name FROM information_schema.tables
		WHERE table_schema='public' AND table_type='BASE TABLE' ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	var tables []string
	for trows.Next() {
		var n string
		if err := trows.Scan(&n); err != nil {
			return nil, err
		}
		tables = append(tables, n)
	}
	trows.Close()
	if err := trows.Err(); err != nil {
		return nil, err
	}
	snap := dbSnap{}
	for _, t := range tables {
		if ignoredTable(volatile, t) {
			continue
		}
		ts, err := snapshotTable(ctx, conn, t, volatile)
		if err != nil {
			return nil, fmt.Errorf("snapshot %s: %w", t, err)
		}
		snap[t] = ts
	}
	return snap, nil
}

// ignoreTablesKey lists, in volatile.yaml, tables whose writes are not
// compared at all (e.g. Redis-buffered counters).
const ignoreTablesKey = "ignore_tables"

func ignoredTable(volatile map[string][]string, table string) bool {
	for _, t := range volatile[ignoreTablesKey] {
		if t == table {
			return true
		}
	}
	return false
}

func snapshotTable(ctx context.Context, conn *pgx.Conn, table string, volatile map[string][]string) (*tableSnap, error) {
	// Primary key columns; tables without one are ordered by all columns.
	pkRows, err := conn.Query(ctx, `SELECT a.attname FROM pg_index i
		JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attnum = ANY(i.indkey)
		WHERE i.indrelid=$1::regclass AND i.indisprimary
		ORDER BY array_position(i.indkey::int2[], a.attnum)`, quoteIdent(table))
	if err != nil {
		return nil, err
	}
	var pk []string
	for pkRows.Next() {
		var c string
		if err := pkRows.Scan(&c); err != nil {
			return nil, err
		}
		pk = append(pk, c)
	}
	pkRows.Close()
	if err := pkRows.Err(); err != nil {
		return nil, err
	}
	order := "t::text"
	if len(pk) > 0 {
		q := make([]string, len(pk))
		for i, c := range pk {
			q[i] = "t." + quoteIdent(c)
		}
		order = strings.Join(q, ", ")
	}
	rows, err := conn.Query(ctx, fmt.Sprintf(`SELECT row_to_json(t)::text FROM %s t ORDER BY %s`, quoteIdent(table), order))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var raws []map[string]any
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		row, err := decodeRow(raw)
		if err != nil {
			return nil, err
		}
		raws = append(raws, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buildSnap(table, pk, raws, volatile), nil
}

func decodeRow(raw string) (map[string]any, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var row map[string]any
	if err := dec.Decode(&row); err != nil {
		return nil, err
	}
	return row, nil
}

// buildSnap keys rows (by pk, else by content after dropping volatile columns).
func buildSnap(table string, pk []string, raws []map[string]any, volatile map[string][]string) *tableSnap {
	drop := map[string]bool{}
	for _, c := range volatile["*"] {
		drop[c] = true
	}
	for _, c := range volatile[table] {
		drop[c] = true
	}
	ts := &tableSnap{hasPK: len(pk) > 0, rows: map[string]*snapEntry{}}
	for _, row := range raws {
		var key string
		if len(pk) > 0 {
			parts := make([]string, len(pk))
			for i, c := range pk {
				parts[i] = show(row[c])
			}
			key = strings.Join(parts, "|")
		}
		for c := range drop {
			delete(row, c)
		}
		if len(pk) == 0 {
			key = show(row) // json.Marshal sorts map keys
		}
		if e, ok := ts.rows[key]; ok {
			e.count++
			e.row = row
			continue
		}
		ts.keys = append(ts.keys, key)
		ts.rows[key] = &snapEntry{row: row, count: 1}
	}
	return ts
}

// tableChange holds rows inserted/updated and rows deleted in one table.
type tableChange struct {
	Upserts, Deletes []map[string]any
}

func repeat(row map[string]any, n int, dst *[]map[string]any) {
	for i := 0; i < n; i++ {
		*dst = append(*dst, row)
	}
}

// changeSet returns inserted/updated and deleted rows per table. For tables
// without a primary key, differences in row multiplicity are reported.
func changeSet(before, after dbSnap) map[string]*tableChange {
	out := map[string]*tableChange{}
	for t, a := range after {
		addedRows(a, before[t], func() *tableChange { return changeFor(out, t) })
	}
	for t, b := range before {
		removedRows(b, after[t], func() *tableChange { return changeFor(out, t) })
	}
	return out
}

func changeFor(out map[string]*tableChange, t string) *tableChange {
	if out[t] == nil {
		out[t] = &tableChange{}
	}
	return out[t]
}

// addedRows records rows of a that are new or changed relative to b (b may be nil).
func addedRows(a, b *tableSnap, get func() *tableChange) {
	for _, k := range a.keys {
		e := a.rows[k]
		var old *snapEntry
		if b != nil {
			old = b.rows[k]
		}
		if a.hasPK {
			if old == nil || show(old.row) != show(e.row) {
				c := get()
				c.Upserts = append(c.Upserts, e.row)
			}
			continue
		}
		oc := 0
		if old != nil {
			oc = old.count
		}
		switch {
		case e.count > oc:
			repeat(e.row, e.count-oc, &get().Upserts)
		case e.count < oc:
			repeat(e.row, oc-e.count, &get().Deletes)
		}
	}
}

// removedRows records rows of b that no longer exist in a (a may be nil).
func removedRows(b, a *tableSnap, get func() *tableChange) {
	for _, k := range b.keys {
		if a != nil {
			if _, ok := a.rows[k]; ok {
				continue
			}
		}
		e := b.rows[k]
		n := 1
		if !b.hasPK {
			n = e.count
		}
		repeat(e.row, n, &get().Deletes)
	}
}

// newIDs returns the numeric "id" values of rows of PK tables that did not exist before.
func newIDs(before, after dbSnap) map[string][]int64 {
	out := map[string][]int64{}
	for t, a := range after {
		if !a.hasPK {
			continue
		}
		for _, k := range a.keys {
			if b := before[t]; b != nil {
				if _, ok := b.rows[k]; ok {
					continue
				}
			}
			if n, ok := a.rows[k].row["id"].(json.Number); ok {
				if id, err := n.Int64(); err == nil {
					out[t] = append(out[t], id)
				}
			}
		}
		sort.Slice(out[t], func(i, j int) bool { return out[t][i] < out[t][j] })
	}
	return out
}

// normalizeChanges rewrites ids and timestamps; result is JSON-shaped:
// table -> {"upserts": [...], "deletes": [...]} (empty lists omitted).
func normalizeChanges(cs map[string]*tableChange, ids *IDMap, idKeys map[string]string) map[string]any {
	out := map[string]any{}
	conv := func(t string, rows []map[string]any) []any {
		list := make([]any, len(rows))
		for i, r := range rows {
			list[i] = normalizer{ids: ids, idKeys: idKeys, rowTimes: true}.value(r, t)
		}
		return list
	}
	for t, c := range cs {
		m := map[string]any{}
		if len(c.Upserts) > 0 {
			m["upserts"] = conv(t, c.Upserts)
		}
		if len(c.Deletes) > 0 {
			m["deletes"] = conv(t, c.Deletes)
		}
		if len(m) > 0 {
			out[t] = m
		}
	}
	return out
}
