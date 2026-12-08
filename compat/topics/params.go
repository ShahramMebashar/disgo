// Derived from Discourse app/controllers/topics_controller.rb (posts' parameters) and ActiveRecord's type casting it relies on (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package topics

import (
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// rubyBool is ActiveRecord::Type::Boolean#deserialize: "" and absent are
// nil (false here), the false values false.
func rubyBool(s string) bool {
	switch strings.ToLower(s) {
	case "", "0", "f", "false", "off":
		return false
	}
	return true
}

// castIDs casts the post ids as ActiveRecord does: a value that does not
// start with a number, or is out of the integer column's range, matches nothing.
func castIDs(vals []string) []int64 {
	var out []int64
	for _, v := range vals {
		if n, ok := leadingInt(v); ok && n >= math.MinInt32 && n <= math.MaxInt32 {
			out = append(out, n)
		}
	}
	return out
}

var leadingIntRe = regexp.MustCompile(`\A\s*[+-]?\d+`)

func leadingInt(s string) (int64, bool) {
	m := leadingIntRe.FindString(s)
	if m == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimSpace(m), 10, 64)
	return n, err == nil
}

// pageParam is show's params[:page] = params[:page].to_i, which an array
// or a hash (page[]=2, page[x]=2) fails, so it becomes 1.
func pageParam(q url.Values) int64 {
	for k := range q {
		if strings.HasPrefix(k, "page[") {
			return 1
		}
	}
	return toI(q.Get("page"))
}

// toI is String#to_i.
func toI(s string) int64 {
	n, _ := leadingInt(s)
	return n
}
