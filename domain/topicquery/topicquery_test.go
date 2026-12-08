package topicquery_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"app/domain/topicquery"
)

// parity:serializer:topic_list_serializer
func TestPinnedPageZeroPutsPinnedFirstAndCutsToPerPage(t *testing.T) {
	got := topicquery.Prioritize([]int{1, 2}, []int{10, 11, 12}, 0, 4)
	if !reflect.DeepEqual(got, []int{1, 2, 10, 11}) {
		t.Fatalf("page 0 = %v", got)
	}
}

func TestPinnedLaterPagesOffsetByPinnedCount(t *testing.T) {
	cases := []struct{ page, perPage, pinned, want int }{
		{1, 30, 2, 28}, // page*per_page - pinned
		{2, 30, 2, 58},
		{1, 30, 0, 30},
		{1, 30, 45, 0}, // never negative
		{0, 30, 2, 0},
	}
	for _, c := range cases {
		if got := topicquery.UnpinnedOffset(c.page, c.perPage, c.pinned); got != c.want {
			t.Errorf("UnpinnedOffset(%d, %d, %d) = %d, want %d", c.page, c.perPage, c.pinned, got, c.want)
		}
	}
}

func TestPinningOnlyForDefaultAndActivityOrders(t *testing.T) {
	for order, want := range map[string]bool{"": true, "default": true, "activity": true, "views": false, "created": false, "bogus": false} {
		if got := topicquery.AppliesPinning(order); got != want {
			t.Errorf("AppliesPinning(%q) = %v, want %v", order, got, want)
		}
	}
}

func TestOrderingFollowsSortableMapping(t *testing.T) {
	cases := []struct {
		order, ascending string
		unordered        bool
		want             topicquery.Ordering
	}{
		{"", "", false, topicquery.Ordering{Column: "bumped_at", Desc: true}},
		{"default", "", false, topicquery.Ordering{Column: "bumped_at", Desc: true}},
		{"bogus", "", false, topicquery.Ordering{Column: "bumped_at", Desc: true}},
		{"", "true", false, topicquery.Ordering{Column: "bumped_at"}},
		{"", "", true, topicquery.Ordering{None: true}},
		{"", "true", true, topicquery.Ordering{Column: "bumped_at"}},
		{"likes", "", false, topicquery.Ordering{Column: "like_count", Desc: true}},
		{"op_likes", "true", false, topicquery.Ordering{Column: "op_likes"}},
		{"views", "false", false, topicquery.Ordering{Column: "views", Desc: true}},
		{"posts", "", false, topicquery.Ordering{Column: "posts_count", Desc: true}},
		{"activity", "", false, topicquery.Ordering{Column: "bumped_at", Desc: true}},
		{"posters", "", false, topicquery.Ordering{Column: "participant_count", Desc: true}},
		{"category", "", false, topicquery.Ordering{Column: "category_id", Desc: true}},
		{"created", "TRUE", false, topicquery.Ordering{Column: "created_at", Desc: true}},
	}
	for _, c := range cases {
		if got := topicquery.Order(c.order, c.ascending, c.unordered); got != c.want {
			t.Errorf("Order(%q, %q, %v) = %+v, want %+v", c.order, c.ascending, c.unordered, got, c.want)
		}
	}
}

func TestPeriodValidation(t *testing.T) {
	for _, p := range topicquery.Periods {
		if err := topicquery.ValidatePeriod(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	for _, p := range []string{"", "bogus", "Yearly"} {
		err := topicquery.ValidatePeriod(p)
		var invalid *topicquery.InvalidParameters
		if !errors.As(err, &invalid) || invalid.Message != "Invalid period. Valid periods are all, yearly, quarterly, monthly, weekly, daily" {
			t.Errorf("ValidatePeriod(%q) = %v", p, err)
		}
	}
}

func TestBestPeriodFallsBackForAnonymous(t *testing.T) {
	week := "weekly"
	bogus := "bogus"
	if got := topicquery.DefaultPeriod(nil, "yearly"); got != "yearly" {
		t.Errorf("site default = %s", got)
	}
	if got := topicquery.DefaultPeriod(&week, "yearly"); got != "weekly" {
		t.Errorf("category default = %s", got)
	}
	if got := topicquery.DefaultPeriod(&bogus, "yearly"); got != "yearly" {
		t.Errorf("invalid category default = %s", got)
	}
	if got := topicquery.BestPeriodsFor(nil, "yearly", time.Now()); !reflect.DeepEqual(got, []string{"yearly", "all"}) {
		t.Errorf("anonymous periods = %v", got)
	}
	if got := topicquery.BestPeriodsFor(nil, "all", time.Now()); !reflect.DeepEqual(got, []string{"all"}) {
		t.Errorf("anonymous periods with all = %v", got)
	}
	now := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	visit := now.Add(-3 * 24 * time.Hour)
	if got := topicquery.BestPeriodsFor(&visit, "yearly", now); !reflect.DeepEqual(got, []string{"daily", "weekly", "monthly", "quarterly", "yearly", "all"}) {
		t.Errorf("recent visit periods = %v", got)
	}
	full := map[string]bool{"all": true}
	got, err := topicquery.BestPeriod([]string{"yearly", "all"}, "yearly", func(p string) (bool, error) { return full[p], nil })
	if err != nil || got != "all" {
		t.Errorf("BestPeriod = %s, %v; want all", got, err)
	}
	got, _ = topicquery.BestPeriod([]string{"yearly", "all"}, "yearly", func(string) (bool, error) { return false, nil })
	if got != "yearly" {
		t.Errorf("BestPeriod without a full period = %s, want the default", got)
	}
}

func TestParseOptionsValidatesLikeTopicQueryValidators(t *testing.T) {
	invalid := map[string]string{
		"page=abc": "page", "page=-1": "page", "page=1.5": "page", "page=2001": "page",
		"per_page=0": "per_page", "per_page=101": "per_page", "per_page=x": "per_page",
		"before=-1": "before", "bumped_before=2147483648": "bumped_before",
		"ascending=yes": "ascending", "min_posts=a": "min_posts", "max_posts=-2": "max_posts",
		"no_subcategories=1": "no_subcategories", "match_all_tags=maybe": "match_all_tags",
		"no_tags=x": "no_tags", "page[]=1": "page", "order[]=views": "order",
		// Rack parses key[sub]=v as a Hash, which no validator accepts.
		"before[1]=haxx": "before", "status[somehash]=x": "status", "tags[1]=hello": "tags",
		"topic_ids[1]=haxx": "topic_ids", "filter[a][b]=x": "filter",
	}
	for q, key := range invalid {
		v, _ := url.ParseQuery(q)
		_, err := topicquery.ParseOptions(v, 2000)
		var e *topicquery.InvalidParameters
		if !errors.As(err, &e) || e.Message != key {
			t.Errorf("%s: err %v, want invalid %s", q, err, key)
		}
	}
}

func TestParseOptionsKeepsValidOptions(t *testing.T) {
	v, _ := url.ParseQuery("page=2&per_page=10&order=views&ascending=true&min_posts=1&max_posts=9&status=open&before=3&bumped_before=4&no_subcategories=true&page_x=1&period=weekly&topic_ids=1,x,3")
	o, err := topicquery.ParseOptions(v, 2000)
	if err != nil {
		t.Fatal(err)
	}
	got := []any{o.Page, o.PerPage, o.Order, o.Ascending, *o.MinPosts, *o.MaxPosts, o.Status, o.Before, o.BumpedBefore,
		o.NoSubcategories, o.TopicIDs}
	want := []any{2, 10, "views", "true", 1, 9, "open", 3, 4, true, []int64{1, 0, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options = %v, want %v", got, want)
	}
	// Blank values are ignored (params[key].present?).
	v, _ = url.ParseQuery("page=&per_page=&order=")
	if o, err = topicquery.ParseOptions(v, 2000); err != nil || o.Page != 0 || o.PerPage != 0 || o.Order != "" {
		t.Fatalf("blank options = %+v, %v", o, err)
	}
	// The options a list URL carries, in public_valid_options order.
	v, _ = url.ParseQuery("order=views&page=3&ascending=false")
	o, _ = topicquery.ParseOptions(v, 2000)
	if got := o.Params(); !reflect.DeepEqual(got, []topicquery.Param{{Key: "page", Value: "3"}, {Key: "order", Value: "views"}, {Key: "ascending", Value: "false"}}) {
		t.Fatalf("params = %v", got)
	}
}

func TestQueryStringSortsKeysLikeToQuery(t *testing.T) {
	got := topicquery.QueryString([]topicquery.Param{{Key: "page", Value: "1"}, {Key: "no_definitions", Value: "true"}, {Key: "q", Value: "a b&c"}})
	if got != "no_definitions=true&page=1&q=a+b%26c" {
		t.Fatalf("query = %s", got)
	}
}

// Topic::KeywordSearch.valid_term?: present and at least
// min_search_term_length characters.
func TestValidSearchTerm(t *testing.T) {
	for term, want := range map[string]bool{"": false, "   ": false, "pi": false, "pin": true, "日本語": true, "日本": false} {
		if got := topicquery.ValidSearchTerm(term, 3); got != want {
			t.Errorf("ValidSearchTerm(%q) = %v, want %v", term, got, want)
		}
	}
}

// Search.ts_query's term: quoted for TO_TSQUERY with a prefix match, quotes
// doubled and backslashes doubled.
func TestTSQueryTerm(t *testing.T) {
	if got := topicquery.TSQueryTerm(`it's a\b`); got != `'it''s a\\b':*` {
		t.Fatalf("TSQueryTerm = %s", got)
	}
}

func TestParseOptionsKeepsSearchAndState(t *testing.T) {
	v, _ := url.ParseQuery("search=pinned&state=watching_first_post")
	o, err := topicquery.ParseOptions(v, 2000)
	if err != nil || o.Search != "pinned" || o.State != "watching_first_post" {
		t.Fatalf("options = %+v, %v", o, err)
	}
}

func TestTSConfigFollowsSearchTSConfig(t *testing.T) {
	for locale, want := range map[string]string{"en": "english", "en_GB": "english", "pt_BR": "portuguese", "ja": "simple", "nb_NO": "norwegian"} {
		if got := topicquery.TSConfig(locale); got != want {
			t.Errorf("TSConfig(%s) = %s, want %s", locale, got, want)
		}
	}
}
