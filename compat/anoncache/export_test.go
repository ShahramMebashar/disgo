package anoncache

import (
	"time"

	"go.laravel.com/web"

	"app/domain/settings"
)

// Test access to the helper.
func KeyFor(r *web.Request, s *settings.Settings) string { return (&helper{r: r}).keyFor(s) }

func IsCacheable(r *web.Request) bool { return (&helper{r: r}).cacheable() }

// keyed is a helper whose key uses s, so it needs no request settings.
func keyed(r *web.Request, s *settings.Settings) *helper {
	h := &helper{r: r}
	h.key = h.keyFor(s)
	return h
}

func Store(r *web.Request, s *settings.Settings, res *web.Response, d time.Duration) error {
	return keyed(r, s).store(res, d)
}

func Cached(r *web.Request, s *settings.Settings) (*web.Response, error) { return keyed(r, s).cached() }
