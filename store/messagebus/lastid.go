// Package messagebus reads MessageBus state from Redis in the reference's
// key format, so Disgo and the reference agree on channel positions.
//
// Derived from Discourse (GPLv2): the message_bus gem's redis backend
// (lib/message_bus/backends/redis.rb) as configured by
// config/initializers/004-message_bus.rb (site id "default").
package messagebus

import (
	"context"
	"errors"
	"strconv"

	"go.laravel.com/redis"
)

// siteID is RailsMultisite::ConnectionManagement.current_db.
const siteID = "default"

// backlogIDKey is the redis backend's backlog id key of an encoded channel
// ("<channel>$|$<site id>").
func backlogIDKey(channel string) string {
	return "__mb_backlog_id_n_" + channel + "$|$" + siteID
}

// LastID is MessageBus.last_id(channel): the channel's backlog id, 0 when
// nothing was ever published on it.
func LastID(ctx context.Context, channel string) (int64, error) {
	ids, err := LastIDs(ctx, channel)
	if err != nil {
		return 0, err
	}
	return ids[0], nil
}

// LastIDs is MessageBus.last_ids(*channels), in the order given.
func LastIDs(ctx context.Context, channels ...string) ([]int64, error) {
	ids := make([]int64, len(channels))
	if len(channels) == 0 {
		return ids, nil
	}
	keys := make([]string, len(channels))
	for i, c := range channels {
		keys[i] = backlogIDKey(c)
	}
	vals, err := redis.From(ctx).MGet(ctx, keys...).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}
	for i, v := range vals {
		s, _ := v.(string)
		ids[i], _ = strconv.ParseInt(s, 10, 64) // String#to_i: absent is 0
	}
	return ids, nil
}
