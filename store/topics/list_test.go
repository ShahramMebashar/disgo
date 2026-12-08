package topics

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TopPeriod becomes part of a column name, so anything but a period is
// refused before a query is built.
func TestListRefusesUnknownTopPeriod(t *testing.T) {
	ctx := context.Background()
	if _, err := List(ctx, ListQuery{TopPeriod: "yearly_score > 0) or (true", PerPage: 30}); !errors.Is(err, ErrInvalidTopPeriod) {
		t.Errorf("List err = %v, want ErrInvalidTopPeriod", err)
	}
	if _, err := TopPeriodFull(ctx, "all_score; --", 0, 30); !errors.Is(err, ErrInvalidTopPeriod) {
		t.Errorf("TopPeriodFull err = %v, want ErrInvalidTopPeriod", err)
	}
}

// where and orderBy build every query of a ListQuery (RandomSuggested and
// RandomBackfill included), so they never interpolate an unknown period:
// it lists nothing instead.
func TestListClausesIgnoreUnknownTopPeriod(t *testing.T) {
	bad := "yearly_score > 0) or (true"
	q := ListQuery{TopPeriod: bad}
	where := strings.Join(q.where(), " and ")
	if strings.Contains(where, bad) || !strings.Contains(where, "(1=0)") {
		t.Errorf("where = %q, want no period and (1=0)", where)
	}
	if order := q.orderBy(); order != "" {
		t.Errorf("orderBy = %q, want none", order)
	}
	q.TopPeriod = "weekly"
	if where := strings.Join(q.where(), " and "); !strings.Contains(where, "(top_topics.weekly_score > 0)") {
		t.Errorf("where = %q, want the weekly score filter", where)
	}
	if order := q.orderBy(); order != " order by coalesce(top_topics.weekly_score, 0) desc, topics.bumped_at desc" {
		t.Errorf("orderBy = %q", order)
	}
}
