// Package rbconv converts strings the way the Ruby core methods Discourse
// relies on do: String#to_i, String#to_f, String#split("|"), and the range
// of a PostgreSQL integer column ActiveRecord casts ids into.
package rbconv

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	intPrefix   = regexp.MustCompile(`^[ \t\n\v\f\r]*[+-]?\d+(?:_\d+)*`)
	floatPrefix = regexp.MustCompile(`^[ \t\n\v\f\r]*[+-]?\d+(?:_\d+)*(?:\.\d+(?:_\d+)*)?(?:[eE][+-]?\d+)?`)
)

// LeadingInt is the leading integer of s (String#to_i), and whether s
// starts with one. A value past int64 saturates where Ruby makes a Bignum.
func LeadingInt(s string) (int64, bool) {
	m := intPrefix.FindString(s)
	if m == "" {
		return 0, false
	}
	n, _ := strconv.ParseInt(strings.ReplaceAll(strings.TrimLeft(m, " \t\n\v\f\r"), "_", ""), 10, 64)
	return n, true
}

// ToI is String#to_i: the leading integer, else 0.
func ToI(s string) int64 {
	n, _ := LeadingInt(s)
	return n
}

// ToF is String#to_f: the leading float, else 0.
func ToF(s string) float64 {
	m := strings.ReplaceAll(strings.TrimLeft(floatPrefix.FindString(s), " \t\n\v\f\r"), "_", "")
	f, _ := strconv.ParseFloat(m, 64)
	return f
}

// Int4 is whether n fits a PostgreSQL integer column: ActiveRecord finds no
// row for an id outside it rather than querying.
func Int4(n int64) bool { return n >= math.MinInt32 && n <= math.MaxInt32 }

// Split is String#split("|"): trailing empty fields are dropped, so "" is [].
func Split(s string) []string {
	parts := strings.Split(s, "|")
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// JoinInts is ids joined by ", " for an SQL IN list.
func JoinInts[T ~int | ~int64](ids []T) string {
	parts := make([]string, len(ids))
	for i, n := range ids {
		parts[i] = strconv.FormatInt(int64(n), 10)
	}
	return strings.Join(parts, ", ")
}
