//go:build disgotest

package testapi

import (
	"context"
	"strconv"
	"sync/atomic"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Profiling headers of the test build (spec §9 profile rule): the summed
// duration (ns) and number of the request's database queries, and the time
// (ns) the application took to build the response. cmd/bench -db-time
// averages them.
const (
	DBTimeHeader     = "X-Disgo-DB-Time"
	DBQueriesHeader  = "X-Disgo-DB-Queries"
	ServerTimeHeader = "X-Disgo-Server-Time"
)

type dbTimeKey struct{}

type dbTime struct{ ns, queries atomic.Int64 }

// RecordQuery is the application's QueryListener in the test build: it adds
// each query to the request's totals (queries run outside a request count nowhere).
func RecordQuery(ctx context.Context, q db.ExecutedQuery) {
	if t, ok := ctx.Value(dbTimeKey{}).(*dbTime); ok {
		t.ns.Add(int64(q.Duration))
		t.queries.Add(1)
	}
}

// DBTime adds the profiling headers to every response. It runs first, so
// the time covers the other middleware, the anonymous cache included.
var DBTime = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	start := time.Now()
	t := &dbTime{}
	*r.Request = *r.Request.WithContext(context.WithValue(r.Context(), dbTimeKey{}, t))
	res := next(r)
	res.Header.Set(DBTimeHeader, strconv.FormatInt(t.ns.Load(), 10))
	res.Header.Set(DBQueriesHeader, strconv.FormatInt(t.queries.Load(), 10))
	res.Header.Set(ServerTimeHeader, strconv.FormatInt(int64(time.Since(start)), 10))
	return res
})
