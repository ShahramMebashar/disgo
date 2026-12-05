package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeTestAPIReports404(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	err := probeTestAPI(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "-tags disgotest") {
		t.Fatalf("err = %v", err)
	}
}

func TestProbeTestAPIOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"drained":0}`))
	}))
	defer srv.Close()
	if err := probeTestAPI(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
}
