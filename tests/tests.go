package tests

import (
	"testing"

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

	return laraveltest.New(t, bootstrap.Options(), with...)
}
