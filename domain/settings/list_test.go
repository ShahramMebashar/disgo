package settings

import (
	"slices"
	"testing"
)

func TestListSplitsLikeRubyStringSplit(t *testing.T) {
	s := New(Defs, MapValues{"allowed_crawler_user_agents": "a||b||", "blocked_crawler_user_agents": ""}, nil)
	if got := s.List("allowed_crawler_user_agents"); !slices.Equal(got, []string{"a", "", "b"}) {
		t.Errorf("List = %q, want [a  b]", got)
	}
	if got := s.List("blocked_crawler_user_agents"); len(got) != 0 {
		t.Errorf("empty list = %q", got)
	}
}
