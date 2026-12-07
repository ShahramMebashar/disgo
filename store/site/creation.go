// Derived from Discourse lib/discourse.rb (site_creation_date) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package site

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// CreationDate is Discourse.site_creation_date: when the first migration
// ran, nil on a database without migration details.
func CreationDate(ctx context.Context) (*time.Time, error) {
	rows, err := db.Select[time.Time](ctx, `SELECT created_at FROM schema_migration_details ORDER BY created_at LIMIT 1`)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}
