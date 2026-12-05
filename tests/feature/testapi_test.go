//go:build disgotest

package feature_test

import (
	"testing"

	"app/tests"
)

func TestDrainReturnsZeroOnSyncQueue(t *testing.T) {
	tests.New(t).Post("/__test/drain", nil).AssertOK().AssertSee(`"drained":0`)
}

func TestResetReturnsOK(t *testing.T) {
	tests.New(t).Post("/__test/reset", nil).AssertOK().AssertSee(`"reset":true`)
}

func TestResetKeepsDatabaseUsable(t *testing.T) {
	app := tests.New(t)
	app.Get("/srv/status").AssertOK()
	app.Post("/__test/reset", nil).AssertOK()
	app.Get("/srv/status").AssertOK().AssertSee("ok")
}
