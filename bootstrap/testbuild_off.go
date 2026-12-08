//go:build !disgotest

package bootstrap

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

var (
	queryListener  db.Listener
	testMiddleware []web.Middleware
)
