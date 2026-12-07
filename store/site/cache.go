package site

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/redis"

	"app/store/messagebus"
)

// Redis keys of Site.json_for's anonymous cache (app/models/site.rb:275-304).
// Discourse.redis namespaces keys with the site name ("default:").
const (
	jsonKey      = "default:site_json"
	seqKey       = "default:site_json_seq"
	versionKey   = "default:site_json_version"
	anonCacheTTL = 1800 * time.Second
)

// SiteJSONSeq is MessageBus.last_id("/site_json"): 0 without a backlog.
func SiteJSONSeq(ctx context.Context) (int64, error) {
	return messagebus.LastID(ctx, "/site_json")
}

// CachedSiteJSON returns the cached anonymous JSON when it was stored for
// seq and version. suffix is "_<locale>" for the localized anon cache, else "".
func CachedSiteJSON(ctx context.Context, suffix string, seq int64, version string) (string, bool, error) {
	vals, err := redis.From(ctx).MGet(ctx, jsonKey+suffix, seqKey+suffix, versionKey+suffix).Result()
	if err != nil {
		return "", false, err
	}
	js, ok := vals[0].(string)
	cachedSeq, _ := vals[1].(string)
	cachedVersion, _ := vals[2].(string)
	n, _ := strconv.ParseInt(cachedSeq, 10, 64) // String#to_i: garbage is 0
	if !ok || n != seq || cachedVersion != version {
		return "", false, nil
	}
	return js, true, nil
}

// StoreSiteJSON caches json for seq and version in one MULTI, like the reference.
func StoreSiteJSON(ctx context.Context, suffix, json string, seq int64, version string) error {
	_, err := redis.From(ctx).TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.SetEx(ctx, jsonKey+suffix, json, anonCacheTTL)
		p.Set(ctx, seqKey+suffix, seq, 0)
		p.Set(ctx, versionKey+suffix, version, 0)
		return nil
	})
	return err
}
