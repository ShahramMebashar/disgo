package harness

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const snapshotTemplate = "disgo_snapshot"

var fixtureName = regexp.MustCompile(`^[a-z0-9_]+$`)

// TemplateFor maps a fixture name to its template database name:
// "" and "snapshot" → disgo_snapshot (oracle/bin/snapshot), vol_<name> →
// disgo_vol_<name> (bulk volume data, oracle/bin/volume), anything else →
// disgo_fx_<name> (fixtures/<name>.yaml, oracle/bin/fixture).
func TemplateFor(fixture string) (string, error) {
	if fixture == "" || fixture == "snapshot" {
		return snapshotTemplate, nil
	}
	if !fixtureName.MatchString(fixture) {
		return "", fmt.Errorf("invalid fixture name %q (want ^[a-z0-9_]+$)", fixture)
	}
	if vol, ok := strings.CutPrefix(fixture, "vol_"); ok {
		if vol == "" || vol == "snapshot" {
			return "", fmt.Errorf("invalid volume name %q", fixture)
		}
		return "disgo_vol_" + vol, nil
	}
	return "disgo_fx_" + fixture, nil
}

// missingMigrations returns the names in want that are absent from have.
func missingMigrations(want, have []string) []string {
	got := make(map[string]bool, len(have))
	for _, h := range have {
		got[h] = true
	}
	var missing []string
	for _, w := range want {
		if !got[w] {
			missing = append(missing, w)
		}
	}
	return missing
}

func staleError(template string, missing []string) error {
	hint := "oracle/bin/snapshot"
	if name, ok := strings.CutPrefix(template, "disgo_fx_"); ok {
		hint = "oracle/bin/fixture " + name
	} else if name, ok := strings.CutPrefix(template, "disgo_vol_"); ok {
		hint = "oracle/bin/volume " + name + " (same --seed/size flags as before)"
	}
	return fmt.Errorf("template %s is stale: missing migrations %v; run %s", template, missing, hint)
}

// CheckTemplateCurrent errors when the template's framework migrations table
// lacks any of wantMigrations.
func CheckTemplateCurrent(ctx context.Context, adminPG, template string, wantMigrations []string) error {
	u, err := dbURL(adminPG, template)
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, u)
	if err != nil {
		return fmt.Errorf("template %s: %w", template, err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, "SELECT migration FROM migrations")
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "42P01" { // no migrations table yet
			return staleError(template, wantMigrations)
		}
		return err
	}
	have, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if missing := missingMigrations(wantMigrations, have); len(missing) > 0 {
		return staleError(template, missing)
	}
	return nil
}
