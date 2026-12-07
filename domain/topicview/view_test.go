package topicview_test

import (
	"slices"
	"testing"

	"app/domain/topicview"
)

// stream78 is a 78-post topic: post numbers 1..78, sort order = post number.
func stream78() []topicview.StreamPost {
	s := make([]topicview.StreamPost, 78)
	for i := range s {
		s[i] = topicview.StreamPost{ID: int64(100 + i), PostNumber: i + 1, SortOrder: i + 1, DaysAgo: 78 - i}
	}
	return s
}

func ids(from, to int) []int64 {
	var out []int64
	for i := from; i <= to; i++ {
		out = append(out, int64(100+i-1))
	}
	return out
}

func TestCalculatePageFloorsLikeRuby(t *testing.T) {
	for _, c := range []struct{ count, want int }{{0, 0}, {1, 1}, {20, 1}, {21, 2}, {40, 2}, {78, 4}} {
		if got := topicview.CalculatePage(c.count, topicview.ChunkSize); got != c.want {
			t.Errorf("CalculatePage(%d) = %d, want %d", c.count, got, c.want)
		}
	}
}

func TestPagedChunks(t *testing.T) {
	s := stream78()
	if got := topicview.Paged(s, 1, 20); !slices.Equal(got, ids(1, 20)) {
		t.Errorf("page 1 = %v", got)
	}
	if got := topicview.Paged(s, 4, 20); !slices.Equal(got, ids(61, 78)) {
		t.Errorf("page 4 = %v", got)
	}
	if got := topicview.Paged(s, 0, 20); !slices.Equal(got, ids(1, 20)) {
		t.Errorf("page 0 is page 1, got %v", got)
	}
	if got := topicview.Paged(s, 5, 20); len(got) != 0 {
		t.Errorf("page 5 = %v, want none", got)
	}
}

func TestNearTakesAQuarterBefore(t *testing.T) {
	s := stream78()
	so := 40
	got := topicview.Near(s, &so, 20)
	slices.Sort(got)
	if !slices.Equal(got, ids(35, 54)) {
		t.Errorf("near 40 = %v, want posts 35..54", got)
	}
	so = 78
	got = topicview.Near(s, &so, 20)
	slices.Sort(got)
	if !slices.Equal(got, ids(59, 78)) {
		t.Errorf("near 78 backfills before: %v", got)
	}
	if got := topicview.Near(s, nil, 20); len(got) != 0 {
		t.Errorf("no sort order selects nothing, got %v", got)
	}
}

func TestAfterSortOrder(t *testing.T) {
	s := stream78()
	so := 70
	if got := topicview.AfterSortOrder(s, &so, true, 0); !slices.Equal(got, ids(71, 78)) {
		t.Errorf("asc without limit = %v", got)
	}
	if got := topicview.AfterSortOrder(s, &so, false, 3); !slices.Equal(got, []int64{168, 167, 166}) {
		t.Errorf("desc limited = %v", got)
	}
}

func TestStreamPageNavigation(t *testing.T) {
	if p := topicview.NextPage(1, 20, 78); p != 2 {
		t.Errorf("next page = %d", p)
	}
	if p := topicview.NextPage(4, 78, 78); p != 0 {
		t.Errorf("last page has no next, got %d", p)
	}
	if p := topicview.PrevPage(2, 20); p != 1 {
		t.Errorf("prev page = %d", p)
	}
	if p := topicview.PrevPage(2, 0); p != 0 {
		t.Errorf("no posts, no prev page, got %d", p)
	}
	if n := topicview.CurrentPostNumber(99, 78); n != 78 {
		t.Errorf("current post number clamps to the highest, got %d", n)
	}
	if lp := topicview.LastPage(78, 20); lp != 4 {
		t.Errorf("last page = %d", lp)
	}
	if lp := topicview.LastPage(0, 20); lp != 1 {
		t.Errorf("last page of nothing = %d", lp)
	}
}

func TestTimelineLookup(t *testing.T) {
	s := stream78()
	got := topicview.TimelineLookup(s)
	if len(got) != 78 || got[0] != [2]int{1, 78} || got[77] != [2]int{78, 1} {
		t.Errorf("lookup = %v", got)
	}
	same := []topicview.StreamPost{{ID: 1, DaysAgo: 3}, {ID: 2, DaysAgo: 3}, {ID: 3, DaysAgo: 1}}
	if got := topicview.TimelineLookup(same); !slices.Equal(got, [][2]int{{1, 3}, {3, 1}}) {
		t.Errorf("repeated days collapse: %v", got)
	}
	big := make([]topicview.StreamPost, 601)
	for i := range big {
		big[i] = topicview.StreamPost{ID: int64(i), DaysAgo: 1000 - i}
	}
	got = topicview.TimelineLookup(big)
	// every = ceil(601/300) = 3: indexes 0,3,...,600 and the last.
	if len(got) != 201 || got[1][0] != 4 || got[200][0] != 601 {
		t.Errorf("sampled lookup: len %d, %v .. %v", len(got), got[1], got[len(got)-1])
	}
}

func TestGaps(t *testing.T) {
	before, after := topicview.Gaps([]int64{1, 4, 5}, []int64{1, 2, 3, 4, 5, 6, 7})
	if len(before) != 1 || before[0].ID != 4 || !slices.Equal(before[0].IDs, []int64{2, 3}) {
		t.Errorf("before = %v", before)
	}
	if len(after) != 1 || after[0].ID != 5 || !slices.Equal(after[0].IDs, []int64{6, 7}) {
		t.Errorf("after = %v", after)
	}
	if b, a := topicview.Gaps([]int64{1, 2}, []int64{1, 2}); b != nil || a != nil {
		t.Errorf("no gaps: %v %v", b, a)
	}
}
