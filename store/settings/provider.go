// Package settings loads site settings state from the Discourse schema:
// site_settings overrides (SiteSettings::DbProvider), site_setting_groups,
// theme_site_settings, and the uploads and optimized images upload settings
// point at.
//
// Derived from Discourse (GPLv2): lib/site_settings/db_provider.rb,
// app/models/site_setting_group.rb, app/models/theme_site_setting.rb,
// lib/global_path.rb.
package settings

import (
	"context"
	"strings"
	"sync"

	"go.laravel.com/db"

	domain "app/domain/settings"
)

// Snapshot is a site's stored settings plus the uploads they reference. It
// implements domain.Values and domain.UploadURLs.
type Snapshot struct {
	Values    domain.MapValues
	Groups    map[string][]int // site_setting_groups: setting name -> group ids
	uploads   map[int64]domain.Upload
	optimized map[[3]int64]string
	baseURL   string
	https     bool
	// uploadIDs are the upload ids the settings resolved, for the fingerprint.
	uploadIDs []int64

	once       sync.Once
	settings   *domain.Settings
	clientOnce sync.Once
	client     []byte
	clientErr  error
}

// sketchLogoID is SiteIconManager::SKETCH_LOGO_ID, the icon fallback upload.
const sketchLogoID = -6

// Load reads the current site's settings. baseURL is Discourse.base_url_no_prefix
// (scheme and host), used for absolute upload URLs.
func Load(ctx context.Context, baseURL string) (*Snapshot, error) {
	loads.Add(1)
	s := &Snapshot{Values: domain.MapValues{}, Groups: map[string][]int{}, uploads: map[int64]domain.Upload{},
		optimized: map[[3]int64]string{}, baseURL: strings.TrimSuffix(baseURL, "/")}
	type row struct{ Name, Value string }
	rows, err := db.Select[row](ctx, `select name, coalesce(value, '') as value from site_settings`)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		s.Values[r.Name] = r.Value
	}
	groups, err := db.Select[struct {
		Name     string
		GroupIDs string `db:"group_ids"`
	}](ctx, `select name, group_ids from site_setting_groups`)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		for _, id := range rubySplit(g.GroupIDs) {
			s.Groups[g.Name] = append(s.Groups[g.Name], int(atoi(id)))
		}
	}
	s.https = domain.New(domain.Defs, s.Values, nil).Bool("force_https")
	return s, s.loadUploads(ctx)
}

// loadUploads fetches the uploads every upload setting resolves to, and their optimized images.
func (s *Snapshot) loadUploads(ctx context.Context) error {
	ids := []int64{sketchLogoID}
	resolved := domain.New(domain.Defs, s.Values, nil)
	for _, d := range domain.Defs {
		if d.Type != domain.TypeUpload && d.Type != domain.TypeUploadedImageList {
			continue
		}
		for _, id := range strings.Split(resolved.String(d.Name), "|") {
			if n := atoi(id); n != 0 {
				ids = append(ids, n)
			}
		}
	}
	s.uploadIDs = ids
	type upload struct {
		ID            int64
		URL           string
		Width, Height int
	}
	ups, err := db.Select[upload](ctx, `select id, url, coalesce(width, 0) as width, coalesce(height, 0) as height from uploads where id in (?)`, db.In(ids))
	if err != nil {
		return err
	}
	for _, u := range ups {
		s.uploads[u.ID] = domain.Upload{URL: u.URL, Width: u.Width, Height: u.Height}
	}
	type optimized struct {
		UploadID      int64 `db:"upload_id"`
		Width, Height int64
		URL           string
	}
	opts, err := db.Select[optimized](ctx, `select upload_id, width, height, url from optimized_images where upload_id in (?) order by id`, db.In(ids))
	if err != nil {
		return err
	}
	for _, o := range opts {
		k := [3]int64{o.UploadID, o.Width, o.Height}
		if _, seen := s.optimized[k]; !seen { // OptimizedImage.find_by: the first row
			s.optimized[k] = o.URL
		}
	}
	return nil
}

// Get implements domain.Values.
func (s *Snapshot) Get(name string) (string, bool) { return s.Values.Get(name) }

// Upload implements domain.UploadURLs.
func (s *Snapshot) Upload(id int64) (domain.Upload, bool) {
	u, ok := s.uploads[id]
	return u, ok
}

// Optimized implements domain.UploadURLs.
func (s *Snapshot) Optimized(id int64, width, height int) (string, bool) {
	u, ok := s.optimized[[3]int64{id, int64(width), int64(height)}]
	return u, ok
}

// FullURL is GlobalPath#full_cdn_url without a CDN or S3 (neither is
// configured in M1): site-relative URLs get the base URL, protocol-relative
// ones the site scheme.
func (s *Snapshot) FullURL(url string) string {
	switch {
	case strings.HasPrefix(url, "//"):
		if s.https {
			return "https:" + url
		}
		return "http:" + url
	case strings.HasPrefix(url, "/"):
		return s.baseURL + url
	}
	return url
}

// ThemeValues is a theme's theme_site_settings rows, for domain.ThemeOverridesJSON.
func ThemeValues(ctx context.Context, themeID int) (domain.MapValues, error) {
	type row struct{ Name, Value string }
	rows, err := db.Select[row](ctx, `select name, coalesce(value, '') as value from theme_site_settings where theme_id = ?`, themeID)
	if err != nil {
		return nil, err
	}
	v := domain.MapValues{}
	for _, r := range rows {
		v[r.Name] = r.Value
	}
	return v, nil
}

// rubySplit is String#split("|"): trailing empty fields are dropped, so "" is [].
func rubySplit(s string) []string {
	parts := strings.Split(s, "|")
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

func atoi(s string) int64 {
	var n int64
	neg := strings.HasPrefix(s, "-")
	for _, c := range strings.TrimPrefix(s, "-") {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int64(c-'0')
	}
	if neg {
		return -n
	}
	return n
}
