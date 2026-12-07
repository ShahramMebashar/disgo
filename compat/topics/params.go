// Derived from Discourse app/controllers/topics_controller.rb (posts' parameters) and ActiveRecord's type casting it relies on (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package topics

import (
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
// start with a number matches nothing.
func castIDs(vals []string) []int64 {
	var out []int64
	for _, v := range vals {
		if n, ok := leadingInt(v); ok {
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

// toI is String#to_i.
func toI(s string) int64 {
	n, _ := leadingInt(s)
	return n
}
