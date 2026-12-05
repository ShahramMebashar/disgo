package migrations

import (
	"context"
	"fmt"
	"strings"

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
	// Refuse a partially loaded database rather than risk dropping its data.
	quoted := make([]string, 0, 408)
	for _, name := range discourse.TableNames() {
		quoted = append(quoted, "'"+name+"'")
	}
	existing, err := db.Select[string](ctx, `select table_name::text from information_schema.tables where table_schema = 'public' and table_name in (`+strings.Join(quoted, ",")+`) order by 1 limit 5`)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return fmt.Errorf("discourse baseline: public already has Discourse tables (%s) but schema_migrations is empty; refusing to reset a partial database", strings.Join(existing, ", "))
	}
	// Pre-clean exists for laraveltest's Fresh(), which drops only tables and
	// leaves the schema and enum types behind. Safe here: no Discourse table exists.
	if _, err := db.Unprepared(ctx, resetObjects); err != nil {
		return err
	}
	if _, err := db.Unprepared(ctx, discourse.Structure); err != nil {
		return err
	}
	_, err = db.SelectOne[string](ctx, `select pg_catalog.set_config('search_path', '"$user", public', false)`)
	return err
}
