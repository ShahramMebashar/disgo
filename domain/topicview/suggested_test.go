package topicview_test

import (
	"slices"
	"testing"

	"app/domain/topicview"
)

func cat(id int64) *int64 { return &id }

func resultIDs(b *topicview.SuggestedBuilder) []int64 {
	var out []int64
	for _, c := range b.Results() {
		out = append(out, c.ID)
	}
	return out
}

func TestSuggestedBuilderExcludesTopicDefinitionsAndUnlisted(t *testing.T) {
	b := topicview.NewSuggestedBuilder(15, cat(4), []int64{3, 7}, 5, false)
	b.Add([]topicview.Candidate{
		{ID: 15, CategoryID: cat(4), Visible: true}, // the topic itself
		{ID: 3, CategoryID: cat(4), Visible: true},  // a category definition
		{ID: 13, CategoryID: cat(4), Visible: false},
		{ID: 11, CategoryID: cat(4), Visible: true},
		{ID: 11, CategoryID: cat(4), Visible: true}, // duplicate
		{ID: 24, CategoryID: cat(8), Visible: true},
	})
	if got := resultIDs(b); !slices.Equal(got, []int64{11, 24}) {
		t.Errorf("results = %v", got)
	}
	if b.Left() != 3 || b.Full() {
		t.Errorf("left = %d", b.Left())
	}
	if ex := b.Excluded(); !slices.Equal(ex, []int64{15, 11, 24}) {
		t.Errorf("excluded = %v", ex)
	}
}

func TestSuggestedBuilderLimitsToCategoryAndCount(t *testing.T) {
	b := topicview.NewSuggestedBuilder(1, cat(4), nil, 2, true)
	b.Add([]topicview.Candidate{{ID: 5, CategoryID: cat(5), Visible: true}, {ID: 6, CategoryID: cat(4), Visible: true},
		{ID: 7, CategoryID: cat(4), Visible: true}, {ID: 8, CategoryID: cat(4), Visible: true}})
	if got := resultIDs(b); !slices.Equal(got, []int64{6, 7}) {
		t.Errorf("results = %v", got)
	}
	if !b.Full() {
		t.Error("builder should be full")
	}
}

func TestRandomOverselect(t *testing.T) {
	if n := topicview.RandomOverselect(5); n != 6 {
		t.Errorf("(5 * 1.3).to_i = %d", n)
	}
	if n := topicview.RandomOverselect(10); n != 13 {
		t.Errorf("(10 * 1.3).to_i = %d", n)
	}
}
