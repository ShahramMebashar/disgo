package topicquery

// Prioritize is prioritize_pinned_topics for page 0: the pinned topics,
// then the unpinned ones, cut to perPage.
func Prioritize[T any](pinned, unpinned []T, page, perPage int) []T {
	if page != 0 {
		return unpinned
	}
	out := append(append(make([]T, 0, len(pinned)+len(unpinned)), pinned...), unpinned...)
	if len(out) > perPage {
		out = out[:perPage]
	}
	return out
}

// UnpinnedOffset is prioritize_pinned_topics' offset for page n > 0: the
// unpinned topics start at page*perPage less the pinned topics shown on
// page 0, never below 0.
func UnpinnedOffset(page, perPage, pinned int) int {
	if page == 0 {
		return 0
	}
	return max(page*perPage-pinned, 0)
}
