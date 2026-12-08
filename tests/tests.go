// Package tests builds the application's test clients.
package tests

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New returns a test client configured for the testing environment.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                     "testing",
			"APP_DEBUG":                   "true",
			"BCRYPT_ROUNDS":               "4",
			"BROADCAST_CONNECTION":        "discard",
			"CACHE_STORE":                 "memory",
			"DISGO_LONG_POLLING_INTERVAL": "0",
			"FEATURE_STORE":               "memory",
			"INERTIA_SSR":                 "false",
			"MAIL_MAILER":                 "log",
			"OTEL_SDK_DISABLED":           "true",
			"QUEUE_CONNECTION":            "sync",
			"REDIS_CACHE_DB":              "14",
			"REDIS_DB":                    "15",
			"SEARCH_ENGINE":               "database",
			"SESSION_DRIVER":              "memory",
			"SMS_SENDER":                  "log",
			"WORKFLOW_STORE":              "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	first.Lock()
	defer first.Unlock()
	if prepared {
		return laraveltest.New(t, bootstrap.Options(), with...)
	}
	release := lockPrepare()
	defer release()
	c := laraveltest.New(t, bootstrap.Options(), with...)
	prepared = true
	return c
}

var (
	first    sync.Mutex
	prepared bool
)

// prepareLock is a server-wide advisory lock ("disgo" in ASCII) taken in
// the base database while a test binary prepares its database copy. The
// first client of each package drops and recreates every table in one
// transaction; two packages doing so at once exhaust PostgreSQL's default
// lock table (max_locks_per_transaction 64), so they take turns.
const prepareLock = 0x646973676f

// lockPrepare takes prepareLock in the DATABASE_URL database and returns
// its release.
func lockPrepare() func() {
	url, _ := config.ReadEnv(moduleRoot()).Lookup("DATABASE_URL")
	return lockAt(url)
}

// lockAt takes prepareLock on a session of url. Without a reachable
// database it does nothing: laraveltest reports the error. A failed lock
// only loses the ordering.
func lockAt(url string) func() {
	ctx := context.Background()
	if url == "" {
		return func() {}
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return func() {}
	}
	_, _ = conn.Exec(ctx, "select pg_advisory_lock($1)", prepareLock)
	return func() { _ = conn.Close(ctx) } // closing the session releases the lock
}

// moduleRoot is the nearest directory above the working directory with a
// go.mod: the .env file lives there.
func moduleRoot() string {
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return dir
		}
	}
}
