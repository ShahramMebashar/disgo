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

// postJSON sends a JSON body, refuses a body it cannot encode and an
// unreachable or invalid URL, and reports a non-2xx answer.
func TestPostJSONEdges(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("short and stout"))
	}))
	defer srv.Close()
	err := postJSON(t.Context(), srv.URL, map[string]int{"a": 1})
	if err == nil || !strings.Contains(err.Error(), "status 418: short and stout") {
		t.Fatalf("err %v", err)
	}
	if err := postJSON(t.Context(), srv.URL, func() {}); err == nil {
		t.Fatal("an unencodable body must fail")
	}
	if err := postJSON(t.Context(), "://bad", nil); err == nil {
		t.Fatal("an invalid URL must fail")
	}
	if err := postJSON(t.Context(), "http://127.0.0.1:1/x", nil); err == nil {
		t.Fatal("an unreachable URL must fail")
	}
}
