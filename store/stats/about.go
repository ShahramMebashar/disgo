// Derived from Discourse app/models/stat.rb, lib/statistics.rb, app/models/concerns/stats_cacheable.rb, app/models/about.rb (stats_cache_key, fetch_stats) and app/jobs/scheduled/about_stats.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

// Package stats computes the site statistics the about page shows
// (Stat.api_stats) and caches them as About does.
package stats

import (
	"context"
	"log/slog"
	"math"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"

	"app/domain/rbjson"
	"app/domain/settings"
)

// CacheKey is About.stats_cache_key.
const CacheKey = "about-stats"

// cacheTTL is recalculate_stats_interval plus the five minutes of slack
// set_cache gives the scheduled job.
const cacheTTL = 35 * time.Minute

// Cached is About.fetch_cached_stats: the cached stats JSON, computed and
// cached when missing.
func Cached(ctx context.Context, s *settings.Settings) (string, error) {
	return cache.Remember(ctx, CacheKey, cacheTTL, func(ctx context.Context) (string, error) {
		return encode(ctx, s)
	})
}

// Refresh is About.refresh_stats, which the AboutStats job runs every 30
// minutes.
func Refresh(ctx context.Context, s *settings.Settings) error {
	body, err := encode(ctx, s)
	if err != nil {
		return err
	}
	return cache.Put(ctx, CacheKey, body, cacheTTL)
}

func encode(ctx context.Context, s *settings.Settings) (string, error) {
	b, err := rbjson.Encode(API(ctx, s, time.Now()), true) // stats.to_json
	return string(b), err
}

// windows are the periods every windowed stat counts, as
// "<name>_<key>" suffixes.
type windows struct{ day, week, month time.Time }

func windowsAt(now time.Time) windows {
	now = now.UTC()
	return windows{now.Add(-24 * time.Hour), now.AddDate(0, 0, -7), now.AddDate(0, 0, -30)}
}

type counts struct {
	Day   int64 `db:"day"`
	Week  int64 `db:"week"`
	Month int64 `db:"month"`
	All   int64 `db:"all_time"`
}

// stat is one Stat: its name, whether it reports an all-time count, and
// how it is computed.
type stat struct {
	name string
	all  bool
	calc func(ctx context.Context) (counts, error)
}

// API is Stat.api_stats: the core stats exposed via the API (topics,
// posts, users, active_users, likes, participating_users and, with
// display_eu_visitor_stats, the visitor estimates), in order. No ported
// plugin registers one.
func API(ctx context.Context, s *settings.Settings, now time.Time) rbjson.Object {
	w := windowsAt(now)
	valid := validUsers(s, now)
	query := func(sql string) func(ctx context.Context) (counts, error) {
		return func(ctx context.Context) (counts, error) {
			return db.SelectOne[counts](ctx, sql, w.day, w.week, w.month)
		}
	}
	list := []stat{
		{"topics", true, query(`select ` + windowed("created_at") + `, count(*) as all_time from topics
			where deleted_at is null and archetype <> 'private_message'`)},
		{"posts", true, query(`select ` + windowed("created_at") + `, count(*) as all_time from posts where deleted_at is null`)},
		{"users", true, query(`select ` + windowed("created_at") + `, count(*) as all_time from users where ` + valid)},
		{"active_users", false, query(`select ` + windowed("last_seen_at") + `, 0 as all_time from users where ` + valid)},
		{"likes", true, query(`select ` + windowed("created_at") + `, count(*) as all_time from user_actions where action_type = 1`)},
		{"participating_users", false, func(ctx context.Context) (counts, error) { return participatingUsers(ctx, valid, w) }},
	}
	if s.Bool("display_eu_visitor_stats") {
		list = append(list, stat{"visitors", false, func(ctx context.Context) (counts, error) { return visitors(ctx, w) }},
			// eu_visitors needs DiscourseIpInfo's country, and no GeoIP data is
			// vendored: no logged-in visitor is in the EU, so every period is 0.
			stat{"eu_visitors", false, func(context.Context) (counts, error) { return counts{}, nil }})
	}
	return calculate(ctx, list)
}

// calculate is Stat.calculate over the list: a stat that fails is logged
// and contributes nothing (Stat#calculate rescues to {}).
func calculate(ctx context.Context, list []stat) rbjson.Object {
	o := rbjson.Object{}
	for _, st := range list {
		c, err := st.calc(ctx)
		if err != nil {
			slog.WarnContext(ctx, "Unexpected error when collecting "+st.name+" About stats.", "error", err)
			continue
		}
		o = append(o, rbjson.Member{Key: st.name + "_last_day", Val: c.Day}, rbjson.Member{Key: st.name + "_7_days", Val: c.Week},
			rbjson.Member{Key: st.name + "_30_days", Val: c.Month})
		if st.all {
			o = append(o, rbjson.Member{Key: st.name + "_count", Val: c.All})
		}
	}
	return o
}

// windowed counts the rows whose column is after each window's start.
func windowed(col string) string {
	return `count(*) filter (where ` + col + ` > ?::timestamp) as day, count(*) filter (where ` + col + ` > ?::timestamp) as week,
		count(*) filter (where ` + col + ` > ?::timestamp) as month`
}

// validUsers is Statistics.valid_users: User.real.activated.not_suspended
// .not_silenced, approved when must_approve_users.
func validUsers(s *settings.Settings, now time.Time) string {
	at := "'" + now.UTC().Format("2006-01-02 15:04:05.999999") + "'::timestamp"
	sql := `users.id > 0 and not exists (select 1 from anonymous_users a where a.user_id = users.id) and users.active = true
		and (users.suspended_till is null or users.suspended_till <= ` + at + `)
		and (users.silenced_till is null or users.silenced_till <= ` + at + `)`
	if s.Bool("must_approve_users") {
		sql += ` and users.approved = true`
	}
	return sql
}

// userActedTypes is UserAction::USER_ACTED_TYPES: LIKE, NEW_TOPIC, REPLY,
// NEW_PRIVATE_MESSAGE.
var userActedTypes = []int{1, 4, 5, 12}

// participatingUsers is Statistics.participating_users_count for each
// window: valid users with a like, topic, reply or message, or a chat
// message or reaction where the chat tables exist.
func participatingUsers(ctx context.Context, valid string, w windows) (counts, error) {
	chat, err := db.SelectOne[struct {
		Messages  bool `db:"messages"`
		Reactions bool `db:"reactions"`
	}](ctx, `select to_regclass('chat_messages') is not null as messages, to_regclass('chat_message_reactions') is not null as reactions`)
	if err != nil {
		return counts{}, err
	}
	var c counts
	for _, p := range []struct {
		since time.Time
		dst   *int64
	}{{w.day, &c.Day}, {w.week, &c.Week}, {w.month, &c.Month}} {
		sub := `SELECT DISTINCT user_id FROM user_actions WHERE created_at > ?::timestamp AND action_type IN (?)`
		args := []any{p.since, db.In(userActedTypes)}
		if chat.Messages {
			sub += ` UNION SELECT DISTINCT user_id FROM chat_messages WHERE created_at > ?::timestamp AND deleted_at IS NULL`
			args = append(args, p.since)
		}
		if chat.Reactions {
			sub += ` UNION SELECT DISTINCT user_id FROM chat_message_reactions WHERE created_at > ?::timestamp`
			args = append(args, p.since)
		}
		n, err := db.SelectOne[int64](ctx, `WITH valid_users AS (SELECT users.id FROM users WHERE `+valid+`)
			SELECT COUNT(DISTINCT user_id) FROM (`+sub+`) participating_users
			JOIN valid_users ON valid_users.id = participating_users.user_id`, args...)
		if err != nil {
			return counts{}, err
		}
		*p.dst = n
	}
	return c, nil
}

// Page view request types (ApplicationRequest.req_types).
const (
	pageViewAnonBrowserBeacon     = 17
	pageViewLoggedInBrowserBeacon = 19
)

// visitors is Statistics.visitors: anonymous browser page views scaled by
// the logged-in visitors' page views per visitor, plus those visitors.
func visitors(ctx context.Context, w windows) (counts, error) {
	var c counts
	for _, p := range []struct {
		since time.Time
		dst   *int64
	}{{w.day, &c.Day}, {w.week, &c.Week}, {w.month, &c.Month}} {
		v, err := db.SelectOne[struct {
			Anon     int64 `db:"anon"`
			LoggedIn int64 `db:"logged_in"`
			Visitors int64 `db:"visitors"`
		}](ctx, `select
			(select coalesce(sum(count), 0) from application_requests where req_type = ? and date >= ?::timestamp) as anon,
			(select coalesce(sum(count), 0) from application_requests where req_type = ? and date >= ?::timestamp) as logged_in,
			(select count(distinct user_id) from user_visits where visited_at >= ?::timestamp) as visitors`,
			pageViewAnonBrowserBeacon, p.since, pageViewLoggedInBrowserBeacon, p.since, p.since)
		if err != nil {
			return counts{}, err
		}
		*p.dst = estimateVisitors(v.Anon, v.LoggedIn, v.Visitors)
	}
	return c, nil
}

// estimateVisitors is one period of Statistics.visitors.
func estimateVisitors(anonViews, loggedInViews, loggedInVisitors int64) int64 {
	if loggedInVisitors == 0 {
		return anonViews
	}
	if loggedInViews == 0 {
		return anonViews + loggedInVisitors
	}
	perVisitor := float64(loggedInViews) / float64(loggedInVisitors)
	return loggedInVisitors + int64(math.Round(float64(anonViews)/perVisitor)) // Float#round: half away from zero
}
