package settings

import (
	"context"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.laravel.com/db"

	domain "app/domain/settings"
)

// The reference keeps SiteSetting in process memory and refreshes it when
// another process publishes a change (MessageBus "/site_settings"). Disgo
// cannot see writes made outside it, so it keeps one shared snapshot and
// reloads it only when this fingerprint of its source rows changes: the
// overrides and setting groups hashed whole, and the uploads (and their
// optimized images) the snapshot resolved.
//
// The fingerprint is the settings part, then "|" and the uploads part.
const fingerprintSQL = `select md5(concat_ws('|',
	(select md5(coalesce(string_agg(s::text, ',' order by s.id), '')) from site_settings s),
	(select md5(coalesce(string_agg(g::text, ',' order by g.id), '')) from site_setting_groups g)))
	|| '|' || md5(concat_ws('|',
	(select md5(coalesce(string_agg(u.id || ':' || u.url || ':' || coalesce(u.width, 0) || 'x' || coalesce(u.height, 0), ',' order by u.id), ''))
		from uploads u where u.id in (?)),
	(select md5(coalesce(string_agg(o.id || ':' || o.upload_id || ':' || o.width || 'x' || o.height || ':' || o.url, ',' order by o.id), ''))
		from optimized_images o where o.upload_id in (?))))`

type cached struct {
	fingerprint string
	baseURL     string
	snap        *Snapshot
}

var (
	current atomic.Pointer[cached]
	reload  sync.Mutex
	loads   atomic.Int64
)

// Current is the site's settings snapshot, shared by every request: one
// fingerprint query, and a full Load only when the fingerprint changed.
// The snapshot and its Settings are immutable; callers must not modify them.
func Current(ctx context.Context, baseURL string) (*Snapshot, error) {
	baseURL = strings.TrimSuffix(baseURL, "/")
	c := current.Load()
	ids := []int64{sketchLogoID}
	if c != nil && c.baseURL == baseURL {
		ids = c.snap.uploadIDs
		fp, err := fingerprint(ctx, ids)
		if err != nil {
			return nil, err
		}
		if fp == c.fingerprint {
			return c.snap, nil
		}
	}
	return reloadSnapshot(ctx, baseURL, c, ids)
}

// reloadSnapshot loads the snapshot after a fingerprint miss; c is the
// snapshot that missed and ids the upload ids it covered.
func reloadSnapshot(ctx context.Context, baseURL string, c *cached, ids []int64) (*Snapshot, error) {
	reload.Lock()
	defer reload.Unlock()
	ctx, cancel := context.WithTimeout(ctx, reloadTimeout)
	defer cancel()
	if now := current.Load(); now != nil && now != c && now.baseURL == baseURL {
		ids = now.snap.uploadIDs // another request reloaded while this one waited
	}
	before, err := fingerprint(ctx, ids)
	if err != nil {
		return nil, err
	}
	if now := current.Load(); now != nil && now.baseURL == baseURL && now.fingerprint == before {
		return now.snap, nil
	}
	snap, err := Load(ctx, baseURL)
	if err != nil {
		return nil, err
	}
	fp := before
	if !slices.Equal(snap.uploadIDs, ids) {
		// The settings resolved other uploads: fingerprint those. The settings
		// part stays the one taken before the load, so a settings write racing
		// the load leaves a stale fingerprint that the next request notices.
		after, err := fingerprint(ctx, snap.uploadIDs)
		if err != nil {
			return nil, err
		}
		settingsPart, _, _ := strings.Cut(before, "|")
		_, uploadsPart, _ := strings.Cut(after, "|")
		fp = settingsPart + "|" + uploadsPart
	}
	current.Store(&cached{fingerprint: fp, baseURL: baseURL, snap: snap})
	return snap, nil
}

// Forget drops the shared snapshot, so the next request loads it afresh.
func Forget() { current.Store(nil) }

// reloadTimeout bounds a fingerprint and the reload behind it: every
// request waits on the reload mutex, so a slow database fails them rather
// than stalling them all.
const reloadTimeout = 10 * time.Second

func fingerprint(ctx context.Context, ids []int64) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, reloadTimeout)
	defer cancel()
	return db.SelectOne[string](ctx, fingerprintSQL, db.In(ids), db.In(ids))
}

// Settings is the snapshot resolved against the setting definitions,
// built once per snapshot.
func (s *Snapshot) Settings() *domain.Settings {
	s.once.Do(func() { s.settings = domain.New(domain.Defs, s, s) })
	return s.settings
}

// ClientJSON is SiteSetting.client_settings_json for the snapshot, encoded once.
func (s *Snapshot) ClientJSON() ([]byte, error) {
	s.clientOnce.Do(func() { s.client, s.clientErr = domain.ClientJSON(domain.Defs, s, s) })
	return s.client, s.clientErr
}
