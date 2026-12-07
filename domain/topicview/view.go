// Package topicview is Discourse's TopicView paging: which posts of a
// topic's post stream a request loads, the page and post number it is on,
// the timeline lookup and the suggested topics builder. The stream itself
// (the visible posts in sort order) is read by store/posts.
//
// Derived from Discourse (GPLv2): lib/topic_view.rb, lib/timeline_lookup.rb,
// lib/suggested_topics_builder.rb and lib/topic_query.rb (random_suggested).
package topicview

// TopicView's sizes (topic_view.rb:4-5, 79-87, 563, 590).
const (
	ChunkSize                 = 20
	PrintChunkSize            = 1000
	MegaTopicPostsCount       = 10_000
	MaxParticipants           = 24
	MaxPostsCountParticipants = 500
	timelineMaxValues         = 300
)

// StreamPost is one post of the filtered stream: its id, post number,
// sort order and age in days (filtered_post_stream's days_ago).
type StreamPost struct {
	ID         int64
	PostNumber int   `db:"post_number"`
	SortOrder  int   `db:"sort_order"`
	DaysAgo    int   `db:"days_ago"`
	PostType   int   `db:"post_type"`
	Deleted    bool  `db:"deleted"`
	Hidden     bool  `db:"hidden"`
	UserID     int64 `db:"user_id"`
}

// MegaTopic is is_mega_topic?.
func MegaTopic(postsCount int) bool { return postsCount >= MegaTopicPostsCount }

// floorDiv is Ruby's Integer#/ (rounds toward negative infinity).
func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// CalculatePage is calculate_page: the page holding the post number, given
// how many unfiltered posts have a post number up to it.
func CalculatePage(countUpTo, limit int) int { return floorDiv(countUpTo-1, limit) + 1 }

// Paged is filter_posts_paged: the page's posts (page 0 is page 1).
func Paged(stream []StreamPost, page, limit int) []int64 {
	page = max(page, 1)
	from := limit * (page - 1)
	if from >= len(stream) {
		return nil
	}
	return idsOf(stream[from:min(from+limit, len(stream))])
}

// Near is filter_posts_near: a quarter of the limit before the post's sort
// order, the rest from it on, and earlier posts again when the end of the
// stream leaves room. A nil sort order (a topic without posts) selects
// nothing, as SQL's comparison with NULL does.
func Near(stream []StreamPost, sortOrder *int, limit int) []int64 {
	if sortOrder == nil {
		return nil
	}
	before := max(limit/4, 1)
	var earlier, later []StreamPost
	for _, p := range stream {
		if p.SortOrder < *sortOrder {
			earlier = append(earlier, p)
		} else {
			later = append(later, p)
		}
	}
	reversed := reverse(earlier)
	beforeIDs := idsOf(reversed[:min(before, len(reversed))])
	out := append(beforeIDs, idsOf(later[:min(limit-len(beforeIDs), len(later))])...)
	if len(out) < limit && len(beforeIDs) < len(reversed) {
		more := reversed[len(beforeIDs):]
		out = append(out, idsOf(more[:min(limit-len(out), len(more))])...)
	}
	return out
}

// AfterSortOrder is filter_posts_by_post_number: the posts after the sort
// order (ascending) or before it (descending, latest first). limit 0 is
// skip_limit.
func AfterSortOrder(stream []StreamPost, sortOrder *int, asc bool, limit int) []int64 {
	if sortOrder == nil {
		return nil
	}
	var sel []StreamPost
	if asc {
		for _, p := range stream {
			if p.SortOrder > *sortOrder {
				sel = append(sel, p)
			}
		}
	} else {
		for _, p := range reverse(stream) {
			if p.SortOrder < *sortOrder {
				sel = append(sel, p)
			}
		}
	}
	if limit > 0 && len(sel) > limit {
		sel = sel[:limit]
	}
	return idsOf(sel)
}

// NextPage is next_page: the page after when posts remain past the last
// loaded post; 0 for none.
func NextPage(page, lastPostNumber, highestPostNumber int) int {
	if lastPostNumber > 0 && highestPostNumber > lastPostNumber {
		return page + 1
	}
	return 0
}

// PrevPage is prev_page; 0 for none.
func PrevPage(page, loaded int) int {
	if page > 1 && loaded > 0 {
		return page - 1
	}
	return 0
}

// CurrentPostNumber is current_post_number given a highest post number.
func CurrentPostNumber(postNumber, highestPostNumber int) int {
	return min(postNumber, highestPostNumber)
}

// LastPage is the last page topics#show redirects a page past the end to.
func LastPage(visible, chunkSize int) int {
	if visible <= 0 {
		return 1
	}
	return (visible-1)/chunkSize + 1
}

// HighestPostNumber is highest_post_number: the stream's largest post
// number; 0 for an empty stream.
func HighestPostNumber(stream []StreamPost) int {
	h := 0
	for _, p := range stream {
		h = max(h, p.PostNumber)
	}
	return h
}

// TimelineLookup is TimelineLookup.build: at most 300 [index, days_ago]
// pairs, sampled evenly, the last post always included, repeated days
// collapsed.
func TimelineLookup(stream []StreamPost) [][2]int {
	out := [][2]int{}
	every := (len(stream) + timelineMaxValues - 1) / timelineMaxValues
	last := -1
	for i, p := range stream {
		if i != len(stream)-1 && i%every != 0 {
			continue
		}
		if p.DaysAgo != last {
			out = append(out, [2]int{i + 1, p.DaysAgo})
			last = p.DaysAgo
		}
	}
	return out
}

// IDs are the stream's post ids in order.
func IDs(stream []StreamPost) []int64 { return idsOf(stream) }

func idsOf(s []StreamPost) []int64 {
	out := make([]int64, len(s))
	for i, p := range s {
		out[i] = p.ID
	}
	return out
}

func reverse(s []StreamPost) []StreamPost {
	out := make([]StreamPost, len(s))
	for i, p := range s {
		out[len(s)-1-i] = p
	}
	return out
}

// Gap is the posts of the original stream hidden next to a shown post.
type Gap struct {
	ID  int64
	IDs []int64
}

// Gaps is Gaps.new(subset, original): before each shown post the hidden
// posts just before it, and after the last shown post the rest.
func Gaps(subset, original []int64) (before, after []Gap) {
	if len(subset) == 0 {
		return nil, nil
	}
	i, j := 0, 0
	var current []int64
	for i < len(subset) && j < len(original) {
		if subset[i] == original[j] {
			if len(current) > 0 {
				before = append(before, Gap{ID: subset[i], IDs: current})
				current = nil
			}
			i++
		} else {
			current = append(current, original[j])
		}
		j++
	}
	if j < len(original) {
		after = append(after, Gap{ID: subset[i-1], IDs: original[j:]})
	}
	return before, after
}
