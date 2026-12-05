package harness

import (
	"fmt"
	"sort"
)

// IDMap maps real row ids to stable per-table symbols ("table#n").
type IDMap struct {
	m map[string]map[int64]string
}

// Learn assigns symbols to newIDs (ascending), continuing any prior numbering.
func (m *IDMap) Learn(table string, newIDs []int64) {
	if m.m == nil {
		m.m = map[string]map[int64]string{}
	}
	t := m.m[table]
	if t == nil {
		t = map[int64]string{}
		m.m[table] = t
	}
	ids := append([]int64(nil), newIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if _, ok := t[id]; ok {
			continue
		}
		t[id] = fmt.Sprintf("%s#%d", table, len(t)+1)
	}
}

// Symbol returns the stable symbol learned for a table row id.
func (m *IDMap) Symbol(table string, id int64) (string, bool) {
	s, ok := m.m[table][id]
	return s, ok
}
