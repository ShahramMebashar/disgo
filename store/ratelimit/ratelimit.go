// Package ratelimit ports Discourse's Redis-backed RateLimiter: a sliding
// window of the last max timestamps per key.
//
// Derived from Discourse (GPLv2): lib/rate_limiter.rb.
package ratelimit

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/redis"
)

// performLua is RateLimiter::PERFORM_LUA: record the action when the window
// has room (or its oldest entry has aged out); 1 when recorded, else 0.
var performLua = redis.NewScript(`local now = tonumber(ARGV[1])
local secs = tonumber(ARGV[2])
local max = tonumber(ARGV[3])

local key = KEYS[1]


if ((tonumber(redis.call("LLEN", key)) < max) or
    (now - tonumber(redis.call("LRANGE", key, -1, -1)[1])) >= secs) then
  redis.call("LPUSH", key, now)
  redis.call("LTRIM", key, 0, max - 1)
  redis.call("EXPIRE", key, secs * 2)

  return 1
else
  return 0
end
`)

// Limiter is RateLimiter.new(nil, type, max, secs) for an anonymous actor.
type Limiter struct {
	Type string
	Max  int
	Secs int64
}

// Exceeded is RateLimiter::LimitExceeded.
type Exceeded struct {
	// AvailableIn is seconds_to_wait.
	AvailableIn int64
	Type        string
}

// Error implements error.
func (e *Exceeded) Error() string { return "rate limit exceeded: " + e.Type }

// key is the namespaced build_key: "default:l-rate-limit3:" + ":" + user id ("") + ":" + type.
func (l Limiter) key() string { return "default:l-rate-limit3:::" + l.Type }

// Performed is RateLimiter#performed!: nil when the action is recorded,
// an *Exceeded when the window is full.
func (l Limiter) Performed(ctx context.Context, now time.Time) error {
	ts := now.Unix()
	if l.Max > 0 {
		ok, err := performLua.Run(ctx, redis.From(ctx), []string{l.key()}, ts, l.Secs, l.Max).Int64()
		if err != nil {
			return err
		}
		if ok == 1 {
			return nil
		}
	}
	oldest, err := redis.From(ctx).LRange(ctx, l.key(), -1, -1).Result()
	if err != nil {
		return err
	}
	var age int64
	if len(oldest) > 0 { // age_of_oldest: now - lrange(-1, -1).first.to_i
		n, _ := strconv.ParseInt(oldest[0], 10, 64)
		age = ts - n
	} else {
		age = ts
	}
	return &Exceeded{AvailableIn: l.Secs - age, Type: l.Type}
}
