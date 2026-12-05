// Package discourse embeds Discourse's baseline schema.
package discourse

import (
	_ "embed"
	"regexp"
	"slices"
	"strings"
)

//go:embed structure.sql
var Structure string

var (
	tableRe   = regexp.MustCompile(`(?m)^CREATE TABLE public\.(\w+) \(`)
	versionRe = regexp.MustCompile(`\('(\d+)'\)`)
)

const versionsMarker = `INSERT INTO "schema_migrations"`

// TableNames returns every table created in Structure, sorted.
func TableNames() []string {
	var names []string
	for _, m := range tableRe.FindAllStringSubmatch(Structure, -1) {
		names = append(names, m[1])
	}
	slices.Sort(names)
	return names
}

// MigrationVersions returns the schema_migrations versions inserted by Structure.
func MigrationVersions() []string {
	i := strings.Index(Structure, versionsMarker)
	if i < 0 {
		return nil
	}
	var versions []string
	for _, m := range versionRe.FindAllStringSubmatch(Structure[i:], -1) {
		versions = append(versions, m[1])
	}
	return versions
}
