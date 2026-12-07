package topicview

import "slices"

// Candidate is a topic offered to the suggested topics builder.
type Candidate struct {
	ID         int64
	CategoryID *int64
	Visible    bool
}

// SuggestedBuilder is SuggestedTopicsBuilder for an anonymous visitor:
// results only ever arrive at low priority, so they are appended.
type SuggestedBuilder struct {
	excluded         []int64
	categoryID       *int64
	categoryTopicIDs []int64
	max              int
	limitToCategory  bool
	results          []Candidate
}

// NewSuggestedBuilder starts a builder for the topic: categoryTopicIDs are
// Category.topic_ids (definition topics, never suggested), max is
// SiteSetting.suggested_topics, limitToCategory limit_suggested_to_category.
func NewSuggestedBuilder(topicID int64, categoryID *int64, categoryTopicIDs []int64, max int, limitToCategory bool) *SuggestedBuilder {
	return &SuggestedBuilder{excluded: []int64{topicID}, categoryID: categoryID, categoryTopicIDs: categoryTopicIDs,
		max: max, limitToCategory: limitToCategory}
}

// Add is add_results: visible topics not yet excluded (in the topic's
// category when limited), never a definition topic, each once.
func (b *SuggestedBuilder) Add(results []Candidate) {
	for _, r := range results {
		if slices.Contains(b.excluded, r.ID) || !r.Visible || slices.Contains(b.categoryTopicIDs, r.ID) {
			continue
		}
		if b.categoryID != nil && b.limitToCategory && (r.CategoryID == nil || *r.CategoryID != *b.categoryID) {
			continue
		}
		b.excluded = append(b.excluded, r.ID)
		b.results = append(b.results, r)
	}
}

// Results is results: the first max topics.
func (b *SuggestedBuilder) Results() []Candidate {
	return b.results[:min(len(b.results), max(b.max, 0))]
}

// Left is results_left.
func (b *SuggestedBuilder) Left() int { return b.max - len(b.results) }

// Full is full?.
func (b *SuggestedBuilder) Full() bool { return b.Left() <= 0 }

// Excluded is excluded_topic_ids.
func (b *SuggestedBuilder) Excluded() []int64 { return slices.Clone(b.excluded) }

// RandomOverselect is random_suggested's max: (count * 1.3).to_i.
func RandomOverselect(count int) int { return count * 13 / 10 }
