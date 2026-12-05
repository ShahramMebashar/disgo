//go:build !disgotest

package feature_test

import (
	"testing"

	"app/tests"
)

func TestTestAPIAbsentInDefaultBuild(t *testing.T) {
	tests.New(t).Post("/__test/drain", nil).AssertNotFound()
}
