package stats

import (
	"context"
	"errors"
	"testing"

	"app/domain/rbjson"
)

// Stat#calculate rescues a failing stat to {}: the others still report.
func TestCalculateSkipsAFailingStat(t *testing.T) {
	ok := func(context.Context) (counts, error) { return counts{Day: 1, Week: 2, Month: 3, All: 4}, nil }
	fail := func(context.Context) (counts, error) { return counts{}, errors.New("boom") }
	o := calculate(context.Background(), []stat{{"topics", true, ok}, {"likes", true, fail}, {"active_users", false, ok}})
	b, err := rbjson.Encode(o, true)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"topics_last_day":1,"topics_7_days":2,"topics_30_days":3,"topics_count":4,` +
		`"active_users_last_day":1,"active_users_7_days":2,"active_users_30_days":3}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
}

func TestEstimateVisitors(t *testing.T) {
	for _, c := range []struct{ anon, views, visitors, want int64 }{
		{30, 10, 2, 8}, {30, 0, 2, 32}, {30, 10, 0, 30}, {5, 4, 3, 7}, // 5 / (4/3) = 3.75 rounds to 4
	} {
		if got := estimateVisitors(c.anon, c.views, c.visitors); got != c.want {
			t.Errorf("estimateVisitors(%d, %d, %d) = %d, want %d", c.anon, c.views, c.visitors, got, c.want)
		}
	}
}
