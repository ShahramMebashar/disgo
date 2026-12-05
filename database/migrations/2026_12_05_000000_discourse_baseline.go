package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/database/discourse"
)

// DiscourseBaselineForTest exposes the baseline migration to tests.
var DiscourseBaselineForTest = discourseBaseline

const resetObjects = `
DROP SCHEMA IF EXISTS discourse_functions CASCADE;
DROP TYPE IF EXISTS public.ai_moderation_setting_type CASCADE;
DROP TYPE IF EXISTS public.hotlinked_media_status CASCADE;
`

func discourseBaseline(ctx context.Context) error {
	populated, err := db.SelectOne[bool](ctx, `select to_regclass('public.schema_migrations') is not null`)
	if err != nil {
		return err
	}
	if populated {
		n, err := db.SelectOne[int64](ctx, `select count(*) from public.schema_migrations`)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
	}
	// Rebuilds drop tables only; clear the non-table objects a prior load left.
	if _, err := db.Unprepared(ctx, resetObjects); err != nil {
		return err
	}
	if _, err := db.Unprepared(ctx, discourse.Structure); err != nil {
		return err
	}
	_, err = db.SelectOne[string](ctx, `select pg_catalog.set_config('search_path', '"$user", public', false)`)
	return err
}
