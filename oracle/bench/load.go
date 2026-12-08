package bench

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Sample is one request outcome.
type Sample struct {
	Latency time.Duration
	Status  int
	Bytes   int64 // response body size
	Err     error
	// Server is the test build's own account of the request (the
	// X-Disgo-* profiling headers); nil when the response carries none.
	Server *ServerTiming
}

// The profiling headers of Disgo's test build (compat/testapi.DBTime).
const (
	dbTimeHeader     = "X-Disgo-DB-Time"
	dbQueriesHeader  = "X-Disgo-DB-Queries"
	serverTimeHeader = "X-Disgo-Server-Time"
)

// ServerTiming is one response's profiling headers.
type ServerTiming struct {
	DBTime, ServerTime time.Duration
	Queries            int64
}

// serverTiming reads the profiling headers; nil unless all three parse.
func serverTiming(h http.Header) *ServerTiming {
	db, err1 := strconv.ParseInt(h.Get(dbTimeHeader), 10, 64)
	q, err2 := strconv.ParseInt(h.Get(dbQueriesHeader), 10, 64)
	srv, err3 := strconv.ParseInt(h.Get(serverTimeHeader), 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return nil
	}
	return &ServerTiming{DBTime: time.Duration(db), ServerTime: time.Duration(srv), Queries: q}
}

// Load issues GETs to url, each carrying header, from concurrency workers
// for d and returns every sample.
// Each request gets reqTimeout; one that times out is an error sample (it fails
// the endpoint), so a hanging server cannot pass. Only a request started within
// the last reqTimeout before the deadline may be cut by the deadline and dropped.
func Load(ctx context.Context, url string, header http.Header, concurrency int, d, reqTimeout time.Duration) []Sample {
	deadline := time.Now().Add(d)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{MaxIdleConnsPerHost: concurrency}}
	defer client.CloseIdleConnections()
	var (
		mu  sync.Mutex
		all []Sample
		wg  sync.WaitGroup
	)
	for range concurrency {
		wg.Go(func() {
			var local []Sample
			for ctx.Err() == nil && time.Now().Before(deadline) {
				s, cut := one(ctx, client, url, header, deadline, reqTimeout)
				if cut {
					break
				}
				local = append(local, s)
			}
			mu.Lock()
			all = append(all, local...)
			mu.Unlock()
		})
	}
	wg.Wait()
	return all
}

// one reports cut=true only when the run deadline (not the request timeout)
// interrupted a request started within the last reqTimeout before it.
func one(ctx context.Context, c *http.Client, url string, header http.Header, deadline time.Time, reqTimeout time.Duration) (Sample, bool) {
	start := time.Now()
	own := start.Add(reqTimeout)
	nearEnd := own.After(deadline)
	end := own
	if nearEnd {
		end = deadline
	}
	rctx, cancel := context.WithDeadline(ctx, end)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, http.MethodGet, url, nil)
	if err != nil {
		return Sample{Err: err}, false
	}
	for k, vs := range header {
		if k == "Host" { // net/http sends req.Host, never a Host header
			req.Host = vs[0]
			continue
		}
		req.Header[k] = vs
	}
	resp, err := c.Do(req)
	var n int64
	if err == nil {
		n, err = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
	if err != nil {
		if ctx.Err() != nil || (nearEnd && rctx.Err() != nil) {
			return Sample{}, true
		}
		return Sample{Err: err}, false
	}
	return Sample{Latency: time.Since(start), Status: resp.StatusCode, Bytes: n, Server: serverTiming(resp.Header)}, false
}
