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

// tableSnap holds rows keyed by primary key (or by full row content when the
// table has no primary key).
type tableSnap struct {
	rows map[string]map[string]any
	keys []string // insertion order = ORDER BY pk / all columns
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
		ts, err := snapshotTable(ctx, conn, t, volatile)
		if err != nil {
			return nil, fmt.Errorf("snapshot %s: %w", t, err)
		}
		snap[t] = ts
	}
	return snap, nil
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
	drop := map[string]bool{}
	for _, c := range volatile["*"] {
		drop[c] = true
	}
	for _, c := range volatile[table] {
		drop[c] = true
	}
	ts := &tableSnap{rows: map[string]map[string]any{}}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			return nil, err
		}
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
		if _, dup := ts.rows[key]; !dup {
			ts.keys = append(ts.keys, key)
		}
		ts.rows[key] = row
	}
	return ts, rows.Err()
}

// changeSet returns new or changed rows per table (in snapshot order).
func changeSet(before, after dbSnap) map[string][]map[string]any {
	out := map[string][]map[string]any{}
	for t, a := range after {
		b := before[t]
		for _, k := range a.keys {
			row := a.rows[k]
			if b != nil {
				if old, ok := b.rows[k]; ok && show(old) == show(row) {
					continue
				}
			}
			out[t] = append(out[t], row)
		}
	}
	return out
}

// newIDs returns the "id" values of rows whose key was absent before.
func newIDs(before, after dbSnap) map[string][]int64 {
	out := map[string][]int64{}
	for t, a := range after {
		for _, k := range a.keys {
			if b := before[t]; b != nil {
				if _, ok := b.rows[k]; ok {
					continue
				}
			}
			if f, ok := a.rows[k]["id"].(float64); ok {
				out[t] = append(out[t], int64(f))
			}
		}
		sort.Slice(out[t], func(i, j int) bool { return out[t][i] < out[t][j] })
	}
	return out
}

// normalizeChanges rewrites ids and timestamps; result is JSON-shaped.
func normalizeChanges(cs map[string][]map[string]any, ids *IDMap, idKeys map[string]string) map[string]any {
	out := map[string]any{}
	for t, rows := range cs {
		list := make([]any, len(rows))
		for i, r := range rows {
			list[i] = normalizeValue(r, ids, idKeys, dbTsRe, t)
		}
		out[t] = list
	}
	return out
}
