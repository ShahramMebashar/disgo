// Package pageview stores what the page-view beacon records: topic views and
// browser page-view events.
//
// Derived from Discourse (GPLv2): app/models/topic_view_item.rb,
// app/models/topic_view_stat.rb, app/models/browser_pageview_event.rb,
// app/controllers/topics_controller.rb (defer_topic_view).
package pageview

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/redis"

	"app/domain/category"
	"app/domain/guardian"
)

// Topic loads what Guardian#can_see_topic? reads for Topic.find_by(id:): ok
// is false when there is no such topic or it is trashed.
func Topic(ctx context.Context, id int64) (t guardian.TopicFacts, sharedDraft, ok bool, err error) {
	type row struct {
		ID             int64
		UserID         *int64 `db:"user_id"`
		Visible        bool
		PrivateMessage bool   `db:"private_message"`
		CategoryID     *int64 `db:"category_id"`
		ReadRestricted *bool  `db:"read_restricted"`
		SharedDraft    bool   `db:"shared_draft"`
	}
	rows, err := db.Select[row](ctx, `select t.id, t.user_id, t.visible, t.archetype = 'private_message' as private_message, t.category_id,
		c.read_restricted, exists (select 1 from shared_drafts d where d.topic_id = t.id) as shared_draft
		from topics t left join categories c on c.id = t.category_id where t.id = ? and t.deleted_at is null`, id)
	if err != nil || len(rows) == 0 {
		return t, false, false, err
	}
	r := rows[0]
	t = guardian.TopicFacts{ID: r.ID, Visible: r.Visible, PrivateMessage: r.PrivateMessage, SharedDraft: r.SharedDraft}
	if r.UserID != nil {
		t.UserID = *r.UserID
	}
	if r.CategoryID != nil && r.ReadRestricted != nil {
		t.Category = &category.Category{ID: *r.CategoryID, ReadRestricted: *r.ReadRestricted}
	}
	return t, r.SharedDraft, true, nil
}

// AddTopicView is TopicViewItem.add(topic_id, ip) for an anonymous visitor: a
// view counts once per ip and day (a Redis key kept for ttl), then the
// topic_views row (once per ip and topic), topics.views and the day's
// topic_view_stats row. at is the day, "2006-01-02".
func AddTopicView(ctx context.Context, topicID int64, ip, at string, ttl time.Duration) error {
	key := fmt.Sprintf("default:view:%d:%s:ip-%s", topicID, at, ip) // Discourse.redis is namespaced "default:"
	first, err := redis.From(ctx).SetNX(ctx, key, "1", ttl).Result()
	if err != nil || !first {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `insert into topic_views (topic_id, ip_address, viewed_at, user_id)
			select ?, ?::inet, ?::date, null
			where not exists (select 1 from topic_views where ip_address = ?::inet and topic_id = ? and user_id is null)`,
			topicID, ip, at, ip, topicID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update topics set views = views + 1 where id = ?`, topicID); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `insert into topic_view_stats (topic_id, viewed_at, anonymous_views, logged_in_views)
			values (?, ?::date, 1, 0)
			on conflict (topic_id, viewed_at) do update set anonymous_views = topic_view_stats.anonymous_views + 1`, topicID, at)
		return err
	})
}

// Event is a browser_pageview_events row (BrowserPageviewEvent.attributes_from_payload).
type Event struct {
	URL                       string
	NormalizedURL             *string
	NormalizedURLVersion      int
	IP                        string
	Referrer                  *string
	NormalizedReferrer        *string
	NormalizedReferrerVersion int
	UserAgent                 string
	Language                  *string
	NormalizedLanguage        *string
	Browser                   int
	SessionID                 string
	TopicID                   *int64
	OccurredAt                time.Time
}

// InsertEvent is BrowserPageviewEvent.create!.
func InsertEvent(ctx context.Context, e Event) error {
	_, err := db.Exec(ctx, `insert into browser_pageview_events (url, normalized_url, normalized_url_version, ip_address, referrer,
		normalized_referrer, normalized_referrer_version, user_agent, language, normalized_language, browser, session_id,
		topic_id, created_at) values (?, ?, ?, ?::inet, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.URL, e.NormalizedURL, e.NormalizedURLVersion, e.IP, e.Referrer, e.NormalizedReferrer, e.NormalizedReferrerVersion,
		e.UserAgent, e.Language, e.NormalizedLanguage, e.Browser, e.SessionID, e.TopicID, e.OccurredAt.UTC())
	return err
}
