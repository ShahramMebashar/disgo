package topics

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
)

// ViewTopic is a topics row as TopicView reads it (Topic.with_deleted): the
// list columns and what the topic page adds.
type ViewTopic struct {
	ListTopic
	WordCount        *int    `db:"word_count"`
	SlowModeSeconds  int     `db:"slow_mode_seconds"`
	ExternalID       *string `db:"external_id"`
	DeletedByID      *int64  `db:"deleted_by_id"`
	ParticipantCount *int    `db:"participant_count"`
	ImageUploadURL   *string `db:"image_upload_url"`
	ImageWidth       *int    `db:"image_width"`
	ImageHeight      *int    `db:"image_height"`
	ImageFilesize    *int64  `db:"image_filesize"`
	ImageExtension   *string `db:"image_extension"`
	Embedded         bool    `db:"embedded"`
	EmbedTruncated   *bool   `db:"embed_truncated"`
}

const viewColumns = `, topics.word_count, topics.slow_mode_seconds, topics.external_id, topics.deleted_by_id,
	topics.participant_count, iu.url as image_upload_url, iu.width as image_width, iu.height as image_height,
	iu.filesize as image_filesize, iu.extension as image_extension, te.id is not null as embedded,
	te.content_truncated as embed_truncated`

// View loads the topic with the given id, deleted or not (TopicView's
// TOPIC_LOADER), with its list extras; nil when there is none.
func View(ctx context.Context, id int64) (*ViewTopic, error) {
	rows, err := db.Select[ViewTopic](ctx, listColumns+viewColumns+` from topics
		left join uploads iu on iu.id = topics.image_upload_id
		left join topic_embeds te on te.topic_id = topics.id and te.deleted_at is null
		where topics.id = ? limit 1`, id)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	t := &rows[0]
	list := []ListTopic{t.ListTopic}
	if err := Extras(ctx, list); err != nil {
		return nil, err
	}
	t.ListTopic = list[0]
	return t, nil
}

// IDBySlug is Topic.find_by_slug: a live topic with the slug (downcased
// unless slugs are encoded); 0 for none.
func IDBySlug(ctx context.Context, slug string, encoded bool) (int64, error) {
	if !encoded {
		slug = strings.ToLower(slug)
	}
	ids, err := db.Select[int64](ctx, `select id from topics where topics.deleted_at is null and topics.slug = ? limit 1`, slug)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return ids[0], nil
}

// FlagTypeIDs are PostActionTypeView#topic_flag_types' ids: the flags that
// apply to topics, by position.
func FlagTypeIDs(ctx context.Context) ([]int64, error) {
	return db.Select[int64](ctx, `select id from flags where 'Topic' = any(applies_to) order by position`)
}

// Timer is a topic_timers row as TopicTimerSerializer reads it.
type Timer struct {
	ID              int64
	ExecuteAt       time.Time `db:"execute_at"`
	DurationMinutes *int      `db:"duration_minutes"`
	BasedOnLastPost bool      `db:"based_on_last_post"`
	StatusType      int       `db:"status_type"`
	CategoryID      *int64    `db:"category_id"`
	PublicType      bool      `db:"public_type"`
}

// Timers are the topic's live public timer (public_topic_timer) and its
// slow mode timer (TopicTimer.types[:clear_slow_mode] = 9), nil for none.
func Timers(ctx context.Context, topicID int64) (public, slowMode *Timer, err error) {
	rows, err := db.Select[Timer](ctx, `select id, execute_at, duration_minutes, based_on_last_post, status_type, category_id,
		public_type from topic_timers where deleted_at is null and timerable_id = ? and type = 'TopicTimer'
		and (public_type or status_type = 9) order by id`, topicID)
	if err != nil {
		return nil, nil, err
	}
	for i := range rows {
		if rows[i].PublicType && public == nil {
			public = &rows[i]
		}
		if rows[i].StatusType == 9 && slowMode == nil {
			slowMode = &rows[i]
		}
	}
	return public, slowMode, nil
}

// Thumbnail is a topic_thumbnails row with its optimized image.
type Thumbnail struct {
	MaxWidth  *int    `db:"max_width"`
	MaxHeight *int    `db:"max_height"`
	Width     *int    `db:"width"`
	Height    *int    `db:"height"`
	URL       *string `db:"url"`
}

// Thumbnails are the topic image's thumbnails with an optimized image.
func Thumbnails(ctx context.Context, uploadID int64) ([]Thumbnail, error) {
	return db.Select[Thumbnail](ctx, `select tt.max_width, tt.max_height, oi.width, oi.height, oi.url from topic_thumbnails tt
		join optimized_images oi on oi.id = tt.optimized_image_id where tt.upload_id = ? order by tt.id`, uploadID)
}

// TimerTypes are TopicTimer.types' names by id.
var TimerTypes = map[int]string{1: "close", 2: "open", 3: "publish_to_category", 4: "delete", 5: "reminder", 6: "bump",
	7: "delete_replies", 8: "silent_close", 9: "clear_slow_mode"}
