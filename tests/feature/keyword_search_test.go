package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"

	"app/store/topics"
	"app/tests"
)

// A keyword search Postgres cancels at the statement timeout is
// ErrKeywordSearchTimeout; the timeout is the lower of the session's and 10s.
func TestKeywordSearchTimeout(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `set local statement_timeout = 50`); err != nil {
		t.Fatal(err)
	}
	_, err := topics.WithKeywordSearchTimeout(ctx, func(ctx context.Context) ([]topics.ListTopic, error) {
		_, err := db.Exec(ctx, `select pg_sleep(1)`)
		return nil, err
	})
	if !errors.Is(err, topics.ErrKeywordSearchTimeout) {
		t.Fatalf("err = %v, want ErrKeywordSearchTimeout", err)
	}
	if _, err := db.Exec(ctx, `select 1`); err != nil {
		t.Fatalf("the transaction is unusable after the timeout: %v", err)
	}
}
