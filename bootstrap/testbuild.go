//go:build disgotest

package bootstrap

import (
	"go.laravel.com/web"

	"app/compat/testapi"
)

// The test build reports each request's database time (testapi.DBTime).
var (
	queryListener  = testapi.RecordQuery
	testMiddleware = []web.Middleware{testapi.DBTime}
)
