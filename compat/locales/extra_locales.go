// Derived from Discourse app/controllers/extra_locales_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package locales ports Discourse's ExtraLocalesController: the client locale
// bundles at /extra-locales/<digest>/<locale>/<bundle>.js. Disgo serves the
// reference's compiled, rebranded main, mf, admin and wizard bundles vendored
// by cmd/vendorlocales (ADR 0007). The overrides bundle holds translation
// overrides, which do not exist before M7: it is the empty string, as in the
// reference (output_client_overrides returns "" without overrides).
package locales

import (
	"crypto/sha1" //nolint:gosec // Discourse's bundle digest is SHA-1 (extra_locales_controller.rb:105).
	"encoding/hex"
	"io/fs"
	"strings"
	"sync"

	"go.laravel.com/web"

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
var vendoredBundles = map[string]bool{"main": true, "mf": true, "admin": true, "wizard": true}

// overridesBundle is the site-specific bundle of translation overrides.
const overridesBundle = "overrides"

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
		m := map[string]*bundle{overridesBundle: {digest: Digest("")}}
		for name := range vendoredBundles {
			m[name] = &bundle{}
		}
		s.locales[e.Name()] = m
	}
	return s, nil
}

var (
	defaultServer     *Server
	defaultServerErr  error
	defaultServerOnce sync.Once
)

func defaultLocales() (*Server, error) {
	defaultServerOnce.Do(func() { defaultServer, defaultServerErr = NewServer(resources.Locales) })
	return defaultServer, defaultServerErr
}

// URL is ExtraLocalesController.url(bundle, locale:) without a CDN or base
// path: the bundle's digest path, with ?__ws=<hostname> for the
// site-specific bundles (mf, overrides).
func URL(bundle, locale, hostname string) (string, error) {
	s, err := defaultLocales()
	if err != nil {
		return "", err
	}
	b := s.locales[locale][bundle]
	if b == nil {
		return "", fs.ErrNotExist
	}
	if bundle != overridesBundle {
		if err := b.load(s.fsys, locale+"/"+bundle+".js"); err != nil {
			return "", err
		}
	}
	u := "/extra-locales/" + b.digest + "/" + locale + "/" + bundle + ".js"
	if bundle == overridesBundle || bundle == "mf" {
		u += "?__ws=" + hostname
	}
	return u, nil
}

// Show ports ExtraLocalesController#show (extra_locales_controller.rb:98-114).
func Show(r *web.Request) *web.Response {
	s, err := defaultLocales()
	if err != nil {
		return web.Text("locale bundles unavailable").WithStatus(500)
	}
	return s.Show(r.PathValue("digest"), r.PathValue("locale"), r.PathValue("bundle"))
}

// Show answers a bundle request. The bundle name may carry the .js format
// suffix (the route's format: :js constraint).
func (s *Server) Show(digest, locale, name string) *web.Response {
	name = strings.TrimSuffix(name, ".js")
	b := s.locales[locale][name]
	if b == nil {
		return plain("Not found").WithStatus(404)
	}
	if digest != "" && len(digest) != sha1HexLen {
		return plain("Invalid parameter: digest").WithStatus(400)
	}
	if name == overridesBundle {
		return bundleResponse(nil, b.digest, digest)
	}
	if err := b.load(s.fsys, locale+"/"+name+".js"); err != nil {
		return plain("locale bundle unreadable").WithStatus(500)
	}
	return bundleResponse(b.body, b.digest, digest)
}

func bundleResponse(body []byte, actual, requested string) *web.Response {
	cache := noCache
	if actual == requested {
		cache = immutableForAYear
	}
	return web.Text(string(body)).
		WithHeader("Content-Type", javascript).
		WithHeader("Cache-Control", cache).
		WithHeader("Access-Control-Allow-Origin", "*")
}

func plain(s string) *web.Response {
	return web.Text(s).WithHeader("Content-Type", "text/plain; charset=utf-8").WithHeader("Cache-Control", noCache)
}
