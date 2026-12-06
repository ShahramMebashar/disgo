// Derived from Discourse app/controllers/extra_locales_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package locales ports Discourse's ExtraLocalesController: the client locale
// bundles at /extra-locales/<digest>/<locale>/<bundle>.js. Disgo serves the
// reference's compiled, rebranded main and mf bundles vendored by
// cmd/vendorlocales (ADR 0007); admin and wizard bundles are not vendored and
// overrides do not exist before M7, so they answer 404.
package locales

import (
	"crypto/sha1" //nolint:gosec // Discourse's bundle digest is SHA-1 (extra_locales_controller.rb:105).
	"encoding/hex"
	"io/fs"
	"strings"
	"sync"

	"go.laravel.com/web"

	"app/domain/i18n"
	"app/resources"
)

const (
	// digestPrefix is "CACHE_VERSION|" (ExtraLocalesController::CACHE_VERSION = 3).
	digestPrefix = "3|"
	sha1HexLen   = 40 // ExtraLocalesController::SHA1_HASH_LENGTH

	immutableForAYear = "max-age=31556952, public, immutable" // immutable_for(1.year)
	noCache           = "no-cache, no-store"
	javascript        = "application/javascript; charset=utf-8"
)

// vendoredBundles are the bundles served from resources.Locales.
var vendoredBundles = map[string]bool{"main": true, "mf": true}

type bundle struct {
	once   sync.Once
	body   []byte
	digest string
}

func (b *bundle) load(fsys fs.FS, path string) error {
	var err error
	b.once.Do(func() {
		var body []byte
		if body, err = fs.ReadFile(fsys, path); err != nil {
			return
		}
		b.body, b.digest = body, Digest(string(body))
	})
	return err
}

// Digest is ExtraLocalesController.digest_for_content: sha1("3|" + js).
func Digest(js string) string {
	sum := sha1.Sum([]byte(digestPrefix + js)) //nolint:gosec // see import.
	return hex.EncodeToString(sum[:])
}

// Server serves the bundles of one locale tree.
type Server struct {
	fsys    fs.FS
	locales map[string]map[string]*bundle
}

// NewServer indexes the <locale>/{main,mf}.js bundles in fsys.
func NewServer(fsys fs.FS) (*Server, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	s := &Server{fsys: fsys, locales: map[string]map[string]*bundle{}}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		s.locales[e.Name()] = map[string]*bundle{"main": {}, "mf": {}}
	}
	return s, nil
}

var (
	defaultServer     *Server
	defaultServerErr  error
	defaultServerOnce sync.Once
	defaultI18nOnce   sync.Once
)

// Show ports ExtraLocalesController#show (extra_locales_controller.rb:98-114).
func Show(r *web.Request) *web.Response {
	defaultServerOnce.Do(func() { defaultServer, defaultServerErr = NewServer(resources.Locales) })
	if defaultServerErr != nil {
		return web.Text("locale bundles unavailable").WithStatus(500)
	}
	defaultI18nOnce.Do(loadServerStrings)
	return defaultServer.Show(r.PathValue("digest"), r.PathValue("locale"), r.PathValue("bundle"))
}

// loadServerStrings makes the vendored server strings the default i18n bundle.
func loadServerStrings() {
	rebrand, err := i18n.LoadRebrand(resources.Locales, "rebrand.yaml")
	if err != nil {
		return
	}
	if b, err := i18n.Load(resources.Locales, rebrand); err == nil {
		i18n.SetDefault(b)
	}
}

// Show answers a bundle request. The bundle name may carry the .js format
// suffix (the route's format: :js constraint).
func (s *Server) Show(digest, locale, name string) *web.Response {
	name = strings.TrimSuffix(name, ".js")
	b := s.locales[locale][name]
	if !vendoredBundles[name] || b == nil {
		return plain("Not found").WithStatus(404)
	}
	if digest != "" && len(digest) != sha1HexLen {
		return plain("Invalid parameter: digest").WithStatus(400)
	}
	if err := b.load(s.fsys, locale+"/"+name+".js"); err != nil {
		return plain("locale bundle unreadable").WithStatus(500)
	}
	cache := noCache
	if b.digest == digest {
		cache = immutableForAYear
	}
	return web.Text(string(b.body)).
		WithHeader("Content-Type", javascript).
		WithHeader("Cache-Control", cache).
		WithHeader("Access-Control-Allow-Origin", "*")
}

func plain(s string) *web.Response {
	return web.Text(s).WithHeader("Content-Type", "text/plain; charset=utf-8").WithHeader("Cache-Control", noCache)
}
