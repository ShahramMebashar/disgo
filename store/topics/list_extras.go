package topics

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

// shareThumbnailSize is Topic.share_thumbnail_size.
const shareThumbnailSize = 1024

// extrasSQL reads, per listed topic, what TopicList#load_topics preloads:
// the first post (Post's default scope hides a deleted one), whether a
// shared draft points at the topic (topic_id is unique there), and the
// share thumbnail or image upload URL (Topic#image_url), joined rather than
// correlated per row.
const extrasSQL = `select t.id, p.like_count as op_like_count, coalesce(p.hidden, false) as first_post_hidden,
	sd.id is not null as shared_draft, coalesce(thumb.url, u.url) as image_url
	from topics t
	left join posts p on p.topic_id = t.id and p.post_number = 1 and p.deleted_at is null
	left join shared_drafts sd on sd.topic_id = t.id
	left join uploads u on u.id = t.image_upload_id
	left join lateral (select oi.url from topic_thumbnails tt join optimized_images oi on oi.id = tt.optimized_image_id
		where t.image_upload_id is not null and tt.upload_id = t.image_upload_id and tt.max_width = ? and tt.max_height = ?
		limit 1) thumb on true
	where t.id in (?)`

// Extras loads each topic's first post, shared draft and image facts in
// one query.
func Extras(ctx context.Context, list []ListTopic) error {
	if len(list) == 0 {
		return nil
	}
	ids := make([]int64, len(list))
	for i := range list {
		ids[i] = list[i].ID
	}
	type extra struct {
		ID              int64
		OpLikeCount     *int    `db:"op_like_count"`
		FirstPostHidden bool    `db:"first_post_hidden"`
		SharedDraft     bool    `db:"shared_draft"`
		ImageURL        *string `db:"image_url"`
	}
	rows, err := db.Select[extra](ctx, extrasSQL, shareThumbnailSize, shareThumbnailSize, db.In(ids))
	if err != nil {
		return err
	}
	byID := make(map[int64]extra, len(rows))
	for _, r := range rows {
		byID[r.ID] = r
	}
	for i := range list {
		e := byID[list[i].ID]
		list[i].OpLikeCount, list[i].FirstPostHidden, list[i].SharedDraft, list[i].ImageURL =
			e.OpLikeCount, e.FirstPostHidden, e.SharedDraft, e.ImageURL
	}
	return nil
}

// Poster is a users row as UserLookup reads it.
type Poster struct {
	ID               int64
	Username         string
	Name             *string
	UploadedAvatarID *int64 `db:"uploaded_avatar_id"`
	PrimaryGroupID   *int64 `db:"primary_group_id"`
	FlairGroupID     *int64 `db:"flair_group_id"`
	Admin            bool
	Moderator        bool
	TrustLevel       int `db:"trust_level"`
}

// Posters is UserLookup: the users with the given ids, by id.
func Posters(ctx context.Context, ids []int64) (map[int64]Poster, error) {
	out := map[int64]Poster{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := db.Select[Poster](ctx, `select id, username, name, uploaded_avatar_id, primary_group_id, flair_group_id,
		admin, moderator, trust_level from users where id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, nil
}

// Group is a groups row as UserLookup#groups reads it, with the flair
// upload's URL.
type Group struct {
	ID             int64
	Name           string
	FlairIcon      *string `db:"flair_icon"`
	FlairUploadURL *string `db:"flair_upload_url"`
	FlairBgColor   *string `db:"flair_bg_color"`
	FlairColor     *string `db:"flair_color"`
}

// Groups reads the primary and flair groups of the posters, by id.
func Groups(ctx context.Context, ids []int64) (map[int64]Group, error) {
	out := map[int64]Group{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := db.Select[Group](ctx, `select g.id, g.name, g.flair_icon, u.url as flair_upload_url, g.flair_bg_color,
		g.flair_color from groups g left join uploads u on u.id = g.flair_upload_id where g.id in (?)`, db.In(ids))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, nil
}

// topPeriodTTL is how long a period's check is reused. The reference counts
// on every request, but serves its anonymous lists from a cache that lives
// as long (discourse_expires_in 1.minute), and top_topics only changes when
// TopTopic.refresh! runs.
const topPeriodTTL = time.Minute

// TopPeriodFull is best_period_with_topics_for's test: the period has a
// page of topics with a positive score (in the category when given).
func TopPeriodFull(ctx context.Context, period string, categoryID int64, perPage int) (bool, error) {
	key := "top_period_full_" + period + "_" + itoa(categoryID) + "_" + itoa(int64(perPage))
	return cache.Remember(ctx, key, topPeriodTTL, func(ctx context.Context) (bool, error) {
		return topPeriodFull(ctx, period, categoryID, perPage)
	})
}

func topPeriodFull(ctx context.Context, period string, categoryID int64, perPage int) (bool, error) {
	join, where := "", ""
	if categoryID != 0 {
		join = ` inner join "topics" on "topics"."id" = "top_topics"."topic_id" and "topics"."deleted_at" is null`
		where = ` and (topics.category_id = ` + itoa(categoryID) + `)`
	}
	n, err := db.SelectOne[int](ctx, `select count(*) from (select 1 as one from "top_topics"`+join+
		` where (`+period+`_score > 0)`+where+` limit `+itoa(int64(perPage))+`) subquery_for_count`)
	return n == perPage, err
}
