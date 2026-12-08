//go:build disgotest

// Package testapi holds the test-build-only control endpoints used by the oracle
// harness. It is not derived from Discourse, so it carries no GPLv2 derived-file
// notice and is exempt from the compat notice check.
package testapi

import (
	"cmp"
	"net/http"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/redis"
	"go.laravel.com/web"

	"app/compat/exceptions"
	"app/services"
	"app/store/categories"
	storesettings "app/store/settings"
)

// Drain works the Disgo queue until empty and reports the number of jobs processed.
func Drain(r *web.Request) *web.Response {
	ctx := r.Context()
	name := config.From(ctx).Queue.Default
	if name == "" || name == "sync" {
		return web.JSON(map[string]int{"drained": 0})
	}
	conn := config.From(ctx).Queue.Connections[name]
	qname := conn.Queue
	if qname == "" {
		qname = "default"
	}
	worker, err := queue.From(ctx).Worker(name)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
	}
	n := 0
	for {
		job, err := worker.Reserve(ctx, []string{qname})
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
		}
		if job == nil {
			return web.JSON(map[string]int{"drained": n})
		}
		if _, err := worker.Process(ctx, job); err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
		}
		n++
	}
}

// Reset flushes the application cache store and Redis database and discards
// idle pooled database connections, so a test that recreated the database
// never reuses a dead one.
func Reset(r *web.Request) *web.Response {
	ctx := r.Context()
	if pool := db.From(ctx).Pool(); pool != nil {
		pool.SetMaxIdleConns(0)
		pool.SetMaxIdleConns(cmp.Or(config.From(ctx).Database.MaxConnections, 10))
	}
	if err := flush(r); err != nil {
		return failure(http.StatusInternalServerError, err)
	}
	return web.JSON(map[string]bool{"reset": true})
}

// flush empties the cache store and Disgo's Redis database, as the
// reference's reset flushes its Redis (Discourse.redis.flushdb).
func flush(r *web.Request) error {
	storesettings.Forget()
	categories.ForgetLists()
	if err := cache.Flush(r.Context()); err != nil {
		return err
	}
	return redis.From(r.Context()).FlushDB(r.Context()).Err()
}

// Build reports the build revision (buildinfo.Revision), so the oracle
// harness can check the binary it diffs is the commit it stamps.
func Build(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"revision": services.From(r.Context()).Revision})
}

// NotFoundExtras answers the not-found JSON with the page as extras.html,
// as topics#show will (M1 Task 11), so tests can reach that path now.
func NotFoundExtras(r *web.Request) *web.Response {
	return exceptions.JSON(r, exceptions.Options{Route: "topics/show"}, true)
}
