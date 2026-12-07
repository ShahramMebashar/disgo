package site

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/redis"
)

// Banner is the banner topic's first post (Topic#banner).
type Banner struct {
	ID             int64
	Slug           string
	Cooked         string
	ReadRestricted bool
	CategoryID     *int64
	CategoryExists bool `db:"category_exists"`
}

// BannerTopic is Topic.where(archetype: "banner").first with its first post;
// nil without one.
func BannerTopic(ctx context.Context) (*Banner, error) {
	rows, err := db.Select[Banner](ctx, `select t.id, t.slug, coalesce(p.cooked, '') as cooked,
			coalesce(c.read_restricted, false) as read_restricted, t.category_id, c.id is not null as category_exists
		from topics t
		left join categories c on c.id = t.category_id
		left join lateral (select cooked from posts where topic_id = t.id and deleted_at is null
			order by sort_order, post_number limit 1) p on true
		where t.archetype = 'banner' and t.deleted_at is null
		order by t.id limit 1`)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// CustomEmoji is a custom_emojis row as EmojiSerializer reads it.
type CustomEmoji struct {
	Name      string
	URL       string
	Group     *string
	CreatedBy *string `db:"created_by"`
}

// CustomEmojis is Emoji.custom: custom emojis with an upload, by name.
func CustomEmojis(ctx context.Context) ([]CustomEmoji, error) {
	return db.Select[CustomEmoji](ctx, `select e.name, u.url, e."group", us.username as created_by
		from custom_emojis e join uploads u on u.id = e.upload_id left join users us on us.id = e.user_id
		order by e.name`)
}

// Read-only mode keys (lib/discourse.rb:801-814), in Discourse.redis's
// "default:" namespace.
var readOnlyKeys = []string{"default:readonly_mode", "default:readonly_mode:postgres",
	"default:readonly_mode:user", "default:readonly_mode:postgres_force"}

const staffWritesOnlyKey = "default:readonly_mode:staff_writes_only"

// ReadOnly is Discourse.readonly_mode? and staff_writes_only_mode?.
func ReadOnly(ctx context.Context) (readOnly, staffWritesOnly bool, err error) {
	rdb := redis.From(ctx)
	n, err := rdb.Exists(ctx, readOnlyKeys...).Result()
	if err != nil {
		return false, false, err
	}
	v, err := rdb.Get(ctx, staffWritesOnlyKey).Result()
	if errors.Is(err, redis.Nil) {
		return n > 0, false, nil
	}
	return n > 0, v != "", err
}
