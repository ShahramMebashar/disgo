package bench

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var errTest = errors.New("boom")

func TestLoadCountsRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer srv.Close()
	s := Load(context.Background(), srv.URL, 4, 200*time.Millisecond)
	if len(s) == 0 {
		t.Fatal("no samples")
	}
	for _, x := range s {
		if x.Err != nil || x.Status != 200 {
			t.Fatalf("bad sample %+v", x)
		}
	}
}
