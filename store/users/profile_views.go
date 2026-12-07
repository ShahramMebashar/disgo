package users

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/redis"
)

// AddProfileView is UserProfileView.add(user_profile_id, ip) for an
// anonymous visitor: a view counts once per ip and day (a Redis key kept
// for ttl), then the user_profile_views row and user_profiles.views.
func AddProfileView(ctx context.Context, profileID int64, ip string, at time.Time, ttl time.Duration) error {
	at = at.UTC()
	key := fmt.Sprintf("default:user-profile-view:%d:%s:ip-%s", profileID, at.Format(time.DateOnly), ip) // Discourse.redis is namespaced "default:"
	first, err := redis.From(ctx).SetNX(ctx, key, "1", ttl).Result()
	if err != nil || !first {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		res, err := db.Exec(ctx, `INSERT INTO user_profile_views (user_profile_id, ip_address, viewed_at, user_id)
			SELECT ?, ?::inet, ?, NULL
			WHERE NOT EXISTS (
				SELECT 1 FROM user_profile_views
				WHERE (viewed_at = ? AND ip_address = ?::inet AND user_profile_id = ? AND user_id IS NULL)
			)`, profileID, ip, at, at, ip, profileID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		_, err = db.Exec(ctx, `update user_profiles set views = coalesce(views, 0) + 1 where user_id = ?`, profileID)
		return err
	})
}
