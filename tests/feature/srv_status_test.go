package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// parity:route:GET /srv/status
// parity:action:forums#status
func TestSrvStatusReturnsOK(t *testing.T) {
	tests.New(t).Get("/srv/status").AssertOK().AssertSee("ok").
		AssertHeader("Content-Type", "text/plain; charset=utf-8")
}

// parity:action:forums#status
func TestSrvStatusClusterNotConfigured(t *testing.T) {
	tests.New(t, laraveltest.Env(map[string]string{"DISGO_CLUSTER_NAME": ""})).
		Get("/srv/status?cluster=a").AssertStatus(500).AssertSee("cluster name not configured")
}

// parity:action:forums#status
func TestSrvStatusClusterMismatch(t *testing.T) {
	tests.New(t, laraveltest.Env(map[string]string{"DISGO_CLUSTER_NAME": "b"})).
		Get("/srv/status?cluster=a").AssertStatus(500).AssertSee("cluster name does not match")
}
