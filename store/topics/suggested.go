package topics

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/redis"

	"app/domain/rbconv"
)

// Random topic cache sizes (RandomTopicSelector::BACKFILL_SIZE).
const (
	randomBackfillSize = 3000
	randomCacheTTL     = 48 * time.Hour
)

// RandomSuggested is TopicQuery#random_suggested's query: the open topics
// among ids an anonymous visitor may list (q holds default_results and
// remove_muted's conditions), none of except, the topic's category first,
// at most q.PerPage.
func RandomSuggested(ctx context.Context, q ListQuery, except []int64, categoryID *int64) ([]ListTopic, error) {
	where := append(q.where(), `"topics"."closed" = false`, `"topics"."archived" = false`)
	if len(except) > 0 {
		where = append(where, `"topics"."id" NOT IN (`+rbconv.JoinInts(except)+`)`)
	}
	order := ""
	if categoryID != nil {
		order = " order by CASE WHEN topics.category_id = " + itoa(*categoryID) + " THEN 0 ELSE 1 END"
	}
	rows, err := selectList(ctx, q.from(), where, q.args(), order, " limit "+strconv.Itoa(q.PerPage))
	if err != nil {
		return nil, err
	}
	return rows, Extras(ctx, rows)
}

// RandomBackfill is the pool RandomTopicSelector.backfill draws from: q's
// latest results (with no_definitions), open and created within maxDays,
// in random order. AnyCategory in q lifts the category security, as the
// system guardian of a category's pool does.
func RandomBackfill(ctx context.Context, q ListQuery, maxDays int, except []int64) ([]int64, error) {
	where := append(q.where(), `"topics"."closed" = false`, `"topics"."archived" = false`,
		"(topics.created_at > '"+time.Now().Add(-time.Duration(maxDays)*24*time.Hour).UTC().Format("2006-01-02 15:04:05.999999")+"')")
	if len(except) > 0 {
		where = append(where, `"topics"."id" NOT IN (`+rbconv.JoinInts(except)+`)`)
	}
	sql := `select topics.id` + q.from() + ` where `
	for i, w := range where {
		if i > 0 {
			sql += " and "
		}
		sql += w
	}
	return db.Select[int64](ctx, sql+` order by RANDOM() limit `+strconv.Itoa(randomBackfillSize), q.args()...)
}

// RandomTopicIDs is RandomTopicSelector.next(count, category): count ids
// taken from the head of the Redis list cached per category (key suffix
// "" for none), backfilled from the pool when it runs short.
func RandomTopicIDs(ctx context.Context, count int, key string, backfill func() ([]int64, error)) ([]int64, error) {
	if count < 1 {
		return nil, nil
	}
	rk := "default:random_topic_cache_" + key
	r := redis.From(ctx)
	var lrange *redis.StringSliceCmd
	if _, err := r.TxPipelined(ctx, func(p redis.Pipeliner) error {
		lrange = p.LRange(ctx, rk, 0, int64(count-1))
		p.LTrim(ctx, rk, int64(count), -1)
		return nil
	}); err != nil {
		return nil, err
	}
	var out []int64
	for _, s := range lrange.Val() {
		id, _ := strconv.ParseInt(s, 10, 64)
		out = append(out, id)
	}
	if len(out) >= count {
		return out, nil
	}
	ids, err := backfill()
	if err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		vals := make([]any, len(ids))
		for i, id := range ids {
			vals[i] = id
		}
		if _, err := r.TxPipelined(ctx, func(p redis.Pipeliner) error {
			p.RPush(ctx, rk, vals...)
			p.Expire(ctx, rk, randomCacheTTL)
			return nil
		}); err != nil {
			return nil, err
		}
	}
	out = append(out, ids[:min(count, len(ids))]...)
	seen := map[int64]bool{}
	uniq := out[:0]
	for _, id := range out {
		if !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	return uniq[:min(count, len(uniq))], nil
}
