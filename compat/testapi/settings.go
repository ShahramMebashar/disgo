//go:build disgotest

// Derived from Discourse lib/site_settings/type_supervisor.rb and lib/site_settings/db_provider.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package testapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/domain/settings"
)

// Settings upserts site_settings overrides ({name: value}) the way
// SiteSetting.<name>= stores them (TypeSupervisor#to_db_value), then flushes
// caches as Reset does. It is the Disgo half of a corpus case's `settings:`.
func Settings(r *web.Request) *web.Response {
	var values map[string]any
	if err := json.NewDecoder(r.Body).Decode(&values); err != nil {
		return failure(http.StatusUnprocessableEntity, err)
	}
	s := settings.New(settings.Defs, nil, nil)
	for name, v := range values {
		d, ok := s.Def(name)
		if !ok {
			return failure(http.StatusUnprocessableEntity, fmt.Errorf("unknown setting %q", name))
		}
		_, err := db.Exec(r.Context(), `insert into site_settings (name, data_type, value, created_at, updated_at)
			values (?, ?, ?, now(), now())
			on conflict (name) do update set data_type = excluded.data_type, value = excluded.value, updated_at = now()`,
			name, settings.DataTypes[d.Type], dbValue(d.Type, v))
		if err != nil {
			return failure(http.StatusInternalServerError, err)
		}
	}
	if err := flush(r); err != nil {
		return failure(http.StatusInternalServerError, err)
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	return web.JSON(map[string][]string{"settings": keys})
}

// dbValue is the stored text of a setting value: booleans as t/f, the rest as Ruby's to_s.
func dbValue(t settings.Type, v any) string {
	switch v := v.(type) {
	case bool:
		if v {
			return "t"
		}
		return "f"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		if t == settings.TypeBool {
			return map[bool]string{true: "t", false: "f"}[v == "t" || v == "true"]
		}
		return v
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func failure(status int, err error) *web.Response {
	return web.JSON(map[string]string{"error": err.Error()}).WithStatus(status)
}
