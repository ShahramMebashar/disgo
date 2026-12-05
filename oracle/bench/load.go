package bench

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

// Sample is one request outcome.
type Sample struct {
	Latency time.Duration
	Status  int
	Err     error
}

// Load issues GETs to url from concurrency workers for d and returns every sample.
func Load(ctx context.Context, url string, concurrency int, d time.Duration) []Sample {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()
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
			for ctx.Err() == nil {
				s, cut := one(ctx, client, url)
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

// one reports cut=true when the deadline interrupted the request (not a real failure).
func one(ctx context.Context, c *http.Client, url string) (Sample, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Sample{Err: err}, false
	}
	start := time.Now()
	resp, err := c.Do(req)
	if err == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
	if err != nil {
		return Sample{Err: err}, ctx.Err() != nil
	}
	return Sample{Latency: time.Since(start), Status: resp.StatusCode}, false
}
