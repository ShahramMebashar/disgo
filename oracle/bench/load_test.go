package bench

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

var errTest = errors.New("boom")

func TestLoadCountsRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()
	s := Load(context.Background(), srv.URL, nil, 4, 200*time.Millisecond, time.Second)
	if len(s) == 0 {
		t.Fatal("no samples")
	}
	for _, x := range s {
		if x.Err != nil || x.Status != 200 {
			t.Fatalf("bad sample %+v", x)
		}
	}
}

func TestLoadDoesNotFollowRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	s := Load(context.Background(), srv.URL, nil, 2, 100*time.Millisecond, time.Second)
	if len(s) == 0 || s[0].Status != http.StatusFound {
		t.Fatalf("want 302 samples, got %+v", s)
	}
	if _, err := P95(s); err == nil {
		t.Fatal("3xx must fail the endpoint")
	}
}

// A server that hangs on some requests must fail the endpoint: requests that
// exceed the per-request timeout well before the deadline are errors, not cut.
func TestLoadHangingRequestsAreErrors(t *testing.T) {
	var n atomic.Int64
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1)%3 == 0 {
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	defer close(release)
	s := Load(context.Background(), srv.URL, nil, 2, 600*time.Millisecond, 100*time.Millisecond)
	errs := 0
	for _, x := range s {
		if x.Err != nil {
			errs++
		}
	}
	if errs == 0 {
		t.Fatalf("want timed-out requests recorded as errors, got %d samples, none failed", len(s))
	}
	if _, err := P95(s); err == nil {
		t.Fatal("timed-out requests must fail the endpoint")
	}
}

// Only requests started inside the last request-timeout window may be cut.
func TestLoadCutsOnlyRequestsStartedNearDeadline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(30 * time.Millisecond)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	s := Load(context.Background(), srv.URL, nil, 2, 300*time.Millisecond, 100*time.Millisecond)
	if len(s) == 0 {
		t.Fatal("no samples")
	}
	for _, x := range s {
		if x.Err != nil {
			t.Fatalf("slow-but-in-time requests must not fail: %+v", x)
		}
	}
}

func TestLoadNeverOutlivesDeadlinePlusTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()
	start := time.Now()
	_ = Load(context.Background(), srv.URL, nil, 2, 200*time.Millisecond, 100*time.Millisecond)
	if el := time.Since(start); el > 2*time.Second {
		t.Fatalf("Load took %v", el)
	}
}

func TestLoadSendsHeader(t *testing.T) {
	var bad atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "Browser/1.0" {
			bad.Add(1)
		}
	}))
	defer srv.Close()
	s := Load(context.Background(), srv.URL, http.Header{"User-Agent": {"Browser/1.0"}}, 2, 100*time.Millisecond, time.Second)
	if len(s) == 0 || bad.Load() != 0 {
		t.Fatalf("%d samples, %d without the user agent", len(s), bad.Load())
	}
}

// The test build's profiling headers are averaged per run; a response
// without them (the reference, the default build) adds nothing.
func TestSummarizeAveragesProfilingHeaders(t *testing.T) {
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1)%2 == 0 {
			w.Header().Set(dbTimeHeader, "1000")
			w.Header().Set(dbQueriesHeader, "2")
			w.Header().Set(serverTimeHeader, "4000")
		}
	}))
	defer srv.Close()
	r := Summarize(Load(context.Background(), srv.URL, nil, 2, 100*time.Millisecond, time.Second))
	if r.Profile == nil || r.Profile.Samples == 0 || r.Profile.Samples >= r.Samples {
		t.Fatalf("profile %+v of %d samples: want only the half with headers", r.Profile, r.Samples)
	}
	if r.Profile.DBTime != 1000 || r.Profile.ServerTime != 4000 || r.Profile.Queries != 2 || r.Profile.DBShare() != 0.25 {
		t.Fatalf("profile %+v", r.Profile)
	}
	if MeanProfile(nil, &Profile{}) != nil {
		t.Fatal("no samples, no profile")
	}
	m := MeanProfile(&Profile{DBTime: 10, ServerTime: 20, Queries: 1, Samples: 1}, &Profile{DBTime: 40, ServerTime: 80, Queries: 4, Samples: 3})
	if m.DBTime != 32 || m.ServerTime != 65 || m.Queries != 3.25 || m.Samples != 4 {
		t.Fatalf("weighted mean %+v", m)
	}
}
