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

func clusterEnv(name string) laraveltest.Option {
	return laraveltest.Env(map[string]string{"DISGO_CLUSTER_NAME": name})
}

// Reference (no cluster name), curl http://127.0.0.1:9292/srv/status?cluster
// -> 200 text/plain "ok" (Rack parses a bare key as nil).
//
// parity:action:forums#status
func TestSrvStatusBareClusterIsOK(t *testing.T) {
	tests.New(t, clusterEnv("")).Get("/srv/status?cluster").AssertOK().AssertSee("ok")
	tests.New(t, clusterEnv("b")).Get("/srv/status?cluster").AssertOK().AssertSee("ok")
}

// Reference, curl /srv/status.txt -> 404 text/html (Discourse "Page Not Found");
// the route has no format segment, so Disgo must not serve it either.
//
// parity:action:forums#status
func TestSrvStatusTxtIsNotFound(t *testing.T) {
	tests.New(t).Get("/srv/status.txt").AssertStatus(404)
}

// Reference, curl '/srv/status?cluster=a&cluster=b' -> 500 "cluster name not
// configured" (param present). Rack keeps the last value, so with name "b" it
// matches and with name "a" it does not.
//
// parity:action:forums#status
func TestSrvStatusRepeatedClusterUsesLast(t *testing.T) {
	tests.New(t, clusterEnv("")).Get("/srv/status?cluster=a&cluster=b").
		AssertStatus(500).AssertSee("cluster name not configured")
	tests.New(t, clusterEnv("b")).Get("/srv/status?cluster=a&cluster=b").AssertOK().AssertSee("ok")
	tests.New(t, clusterEnv("a")).Get("/srv/status?cluster=a&cluster=b").
		AssertStatus(500).AssertSee("cluster name does not match")
}

// Reference, curl '/srv/status?cluster[]=a' -> 500 "cluster name not
// configured". With a name set, an array never equals it: "does not match".
//
// parity:action:forums#status
func TestSrvStatusClusterArrayIsPresent(t *testing.T) {
	tests.New(t, clusterEnv("")).Get("/srv/status?cluster[]=a").
		AssertStatus(500).AssertSee("cluster name not configured")
	tests.New(t, clusterEnv("a")).Get("/srv/status?cluster[]=a").
		AssertStatus(500).AssertSee("cluster name does not match")
}

// Reference, curl '/srv/status?cluster=' -> 500 "cluster name not configured"
// (empty string is truthy in Ruby).
//
// parity:action:forums#status
func TestSrvStatusEmptyClusterIsPresent(t *testing.T) {
	tests.New(t, clusterEnv("")).Get("/srv/status?cluster=").
		AssertStatus(500).AssertSee("cluster name not configured")
}
