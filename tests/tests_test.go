package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.laravel.com/config"
)

// The prepare lock is a no-op without a database, and otherwise held by
// one session until released.
func TestPrepareLock(t *testing.T) {
	lockAt("")()
	lockAt("postgres://nobody@127.0.0.1:1/none?connect_timeout=1")()
	url, _ := config.ReadEnv(moduleRoot()).Lookup("DATABASE_URL")
	ctx := context.Background()
	probe, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Skipf("no database: %v", err)
	}
	defer func() { _ = probe.Close(ctx) }()
	try := func() bool {
		var ok bool
		if err := probe.QueryRow(ctx, "select pg_try_advisory_lock($1)", prepareLock).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		if ok {
			_, _ = probe.Exec(ctx, "select pg_advisory_unlock($1)", prepareLock)
		}
		return ok
	}
	release := lockPrepare()
	if try() {
		t.Fatal("the lock is free while held")
	}
	release()
	if !try() {
		t.Fatal("the lock is still held after release")
	}
}

func TestModuleRoot(t *testing.T) {
	if _, err := os.Stat(filepath.Join(moduleRoot(), "go.mod")); err != nil {
		t.Fatalf("moduleRoot() = %q has no go.mod", moduleRoot())
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if got := moduleRoot(); got != dir {
		if _, err := os.Stat(filepath.Join(got, "go.mod")); err != nil {
			t.Fatalf("moduleRoot() = %q, want %q", got, dir)
		}
	}
}
