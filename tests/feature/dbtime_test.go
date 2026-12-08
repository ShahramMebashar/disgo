//go:build disgotest

package feature_test

import (
	"strconv"
	"testing"

	"app/compat/testapi"
)

// The test build reports each request's database time for the bench
// profiles: a list reads the database, the static status page does not.
func TestDBTimeHeaders(t *testing.T) {
	c := listClient(t)
	header := func(path, name string) int64 {
		t.Helper()
		v := c.Get(path).AssertOK().Header.Get(name)
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("%s %s = %q: %v", path, name, v, err)
		}
		return n
	}
	if n := header("/latest.json", testapi.DBQueriesHeader); n == 0 {
		t.Fatal("/latest.json ran no counted query")
	}
	if ns := header("/latest.json", testapi.DBTimeHeader); ns <= 0 {
		t.Fatalf("/latest.json DB time %d, want > 0", ns)
	}
	if ns := header("/latest.json", testapi.ServerTimeHeader); ns <= 0 {
		t.Fatalf("/latest.json server time %d, want > 0", ns)
	}
	if n := header("/srv/status", testapi.DBQueriesHeader); n != 0 {
		t.Fatalf("/srv/status ran %d queries, want 0", n)
	}
}
