// Package uploads reads upload rows by hash.
//
// Derived from Discourse (GPLv2): app/models/upload.rb, app/models/concerns/has_url.rb.
package uploads

import (
	"context"
	"regexp"

	"go.laravel.com/db"
)

// Upload is the part of an uploads row the manifest reads.
type Upload struct {
	Width, Height int
	Extension     string
}

var urlRegex = regexp.MustCompile(`(/original/\dX[/\.\w]*/([0-9a-fA-F]+)[\.\w]*)`)

// ExtractSHA1 is Upload.extract_sha1: the hash of an upload URL, "" when the
// URL has none or the hash is not 40 characters.
func ExtractSHA1(path string) string {
	m := urlRegex.FindStringSubmatch(path)
	if m == nil || len(m[2]) != 40 {
		return ""
	}
	return m[2]
}

// BySHA1 is Upload.find_by(sha1:): nil when there is none.
func BySHA1(ctx context.Context, sha1 string) (*Upload, error) {
	rows, err := db.Select[Upload](ctx, `select coalesce(width, 0) as width, coalesce(height, 0) as height, coalesce(extension, '') as extension
		from uploads where sha1 = ? order by id limit 1`, sha1)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}
