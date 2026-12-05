package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestRecordStoresReferenceErrorAsExpectedOutcome(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"cooked":null,"error":"invalid byte sequence","helper_calls":[]}`))
	}))
	defer srv.Close()
	e, err := recordOne(context.Background(), srv.URL, Input{Raw: "\xff"})
	if err != nil || e.Error == "" || e.Cooked != nil {
		t.Fatalf("%+v %v", e, err)
	}
}

func TestRecordIDIsStableHashOfRaw(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"cooked":"<p>x</p>","error":null,"helper_calls":[]}`))
	}))
	defer srv.Close()
	ctx := context.Background()
	a, _ := recordOne(ctx, srv.URL, Input{Raw: "a"})
	b, _ := recordOne(ctx, srv.URL, Input{Raw: "a"})
	c, _ := recordOne(ctx, srv.URL, Input{Raw: "b"})
	if a.ID != b.ID || a.ID == c.ID || len(a.ID) != 16 {
		t.Fatalf("ids %q %q %q", a.ID, b.ID, c.ID)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	a, b, c := generate(50, 1), generate(50, 1), generate(50, 2)
	if len(a) != 50 || !reflect.DeepEqual(a, b) || reflect.DeepEqual(a, c) {
		t.Fatal("generate not deterministic or seed-insensitive")
	}
}
