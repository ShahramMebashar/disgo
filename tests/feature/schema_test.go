package feature_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/discourse"
	"app/database/migrations"
	"app/tests"
)

// frameworkTables are tables owned by the framework, not Discourse.
var frameworkTables = []string{
	"migrations", "sessions", "cache", "cache_locks", "jobs", "failed_jobs",
	"job_batches", "job_batch_jobs", "laraveltest_build",
}

func publicTables(t *testing.T, ctx context.Context) []string {
	t.Helper()
	got, err := db.Select[string](ctx, "select table_name::text from information_schema.tables where table_schema = 'public' and table_type = 'BASE TABLE'")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func assertSubset(t *testing.T, sub, super []string) {
	t.Helper()
	for _, s := range sub {
		if !slices.Contains(super, s) {
			t.Errorf("missing %q", s)
		}
	}
}

func without(all, remove []string) []string {
	var out []string
	for _, s := range all {
		if !slices.Contains(remove, s) {
			out = append(out, s)
		}
	}
	return out
}

func TestBaselineCreatesEveryDiscourseTable(t *testing.T) {
	client := tests.New(t)
	got := publicTables(t, client.Context())
	want := discourse.TableNames()
	if len(want) != 408 {
		t.Fatalf("reference has %d tables, spec says 408", len(want))
	}
	assertSubset(t, want, got)
	assertSubset(t, without(got, want), frameworkTables)
}

func TestBaselineRecordsDiscourseMigrationVersions(t *testing.T) {
	client := tests.New(t)
	n, err := db.SelectOne[int64](client.Context(), "select count(*) from public.schema_migrations")
	if err != nil {
		t.Fatal(err)
	}
	if int(n) != len(discourse.MigrationVersions()) {
		t.Fatalf("got %d versions", n)
	}
}

func TestBaselineIsNoOpOnExistingDiscourseDatabase(t *testing.T) {
	client := tests.New(t)
	before := publicTables(t, client.Context())
	if err := migrations.DiscourseBaselineForTest(client.Context()); err != nil {
		t.Fatal(err)
	}
	if after := publicTables(t, client.Context()); len(after) != len(before) {
		t.Fatalf("public tables %d -> %d", len(before), len(after))
	}
}

func TestBaselineRefusesPartialDatabase(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "delete from public.schema_migrations"); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DiscourseBaselineForTest(ctx); err == nil {
		t.Fatal("expected error on partial database")
	}
	n, err := db.SelectOne[int64](ctx, `select count(*) from pg_attribute a join pg_type ty on ty.oid = a.atttypid where ty.typname in ('ai_moderation_setting_type','hotlinked_media_status') and a.attnum > 0 and not a.attisdropped`)
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("enum-typed columns were dropped")
	}
	if got := publicTables(t, ctx); len(got) < 408 {
		t.Fatalf("tables dropped: %d left", len(got))
	}
}

func TestSearchPathRestoredAfterBaseline(t *testing.T) {
	client := tests.New(t)
	p, err := db.SelectOne[string](client.Context(), "show search_path")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p, "public") {
		t.Fatalf("search_path = %q", p)
	}
}
