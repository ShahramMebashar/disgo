package site

import (
	"context"

	"go.laravel.com/db"

	"app/store/categories"
)

// dataVersionSQL fingerprints every table the site JSON reads. The reference
// invalidates its caches from model callbacks (Site.clear_cache,
// Site.clear_anon_cache!); Disgo cannot see writes made outside it, so it keys
// the caches by this fingerprint instead, checked once per request. Category
// (everything categories.Load reads), group and setting rows are hashed
// whole (a raw UPDATE need not touch updated_at);
// small tables contribute their row count and latest updated_at, and the flag
// usage tables (large) their latest id.
const dataVersionSQL = `select md5(concat_ws('|',
	(` + categories.VersionSQL + `),
	(select md5(coalesce(string_agg(g::text, ',' order by g.id), '')) from category_groups g),
	(select md5(coalesce(string_agg(s::text, ',' order by s.id), '')) from site_settings s),
	(select md5(coalesce(string_agg(g::text, ',' order by g.id), '')) from groups g),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from flags),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from themes),
	(select md5(coalesce(string_agg(m::text, ',' order by m.id), '')) from theme_modifier_sets m),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from color_schemes),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from color_scheme_colors),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from sidebar_sections),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from sidebar_urls),
	(select count(*) || '@' || coalesce(max(updated_at)::text, '') from user_fields),
	(select coalesce(max(id), 0) from post_actions), (select coalesce(max(id), 0) from reviewable_scores)))`

// DataVersion is the current fingerprint of the site JSON's source tables.
func DataVersion(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, categories.FingerprintTimeout)
	defer cancel()
	return db.SelectOne[string](ctx, dataVersionSQL)
}
