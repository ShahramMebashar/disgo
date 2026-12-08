package ported_test

import (
	"crypto/sha1" //nolint:gosec // Discourse's bundle digest (extra_locales_controller.rb:105).
	"encoding/hex"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"app/compat/locales"
	"app/resources"
)

// spec/requests/extra_locales_controller_spec.rb. Disgo vendors the
// compiled main, mf, admin and wizard bundles (ADR 0007); translation
// overrides do not exist before M7, so the overrides bundle is empty.

var fakeDigest = strings.Repeat("a", 40)

func bundleHash(t *testing.T, locale, bundle string) string {
	t.Helper()
	raw, err := fs.ReadFile(resources.Locales, locale+"/"+bundle+".js")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha1.Sum([]byte("3|" + string(raw))) //nolint:gosec // see import.
	return hex.EncodeToString(sum[:])
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_RejectsAnInvalidParameter(t *testing.T) {
	newForum(t).get("/extra-locales/" + fakeDigest + "/en/-invalid..character!!.js").AssertStatus(404)
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_NeedsAValidBundle(t *testing.T) {
	newForum(t).get("/extra-locales/" + fakeDigest + "/en/made-up-bundle.js").AssertStatus(404)
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_RequiresAValidDigest(t *testing.T) {
	newForum(t).get("/extra-locales/ZZZ/en/overrides.js").AssertStatus(400)
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_CachesForAYearWhenTheVersionMatches(t *testing.T) {
	newForum(t).get("/extra-locales/"+bundleHash(t, "en", "admin")+"/en/admin.js").AssertOK().
		AssertHeader("Cache-Control", "max-age=31556952, public, immutable")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_DoesNotCacheWhenTheVersionIsInvalid(t *testing.T) {
	r := newForum(t).get("/extra-locales/" + fakeDigest + "/en/admin.js").AssertOK()
	cc := r.Header.Get("Cache-Control")
	for _, s := range []string{"max-age", "public", "immutable"} {
		if strings.Contains(cc, s) {
			t.Fatalf("Cache-Control %q includes %s", cc, s)
		}
	}
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_DoesNotGenerateTheBundleTwice(t *testing.T) {
	t.Skip("stubs bundle_js: the vendored bundles are read once per process by construction (compat/locales bundle.load)")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_IncludesPluginTranslations(t *testing.T) {
	t.Skip("stubs plugin translations: plugin bundles arrive with each plugin's milestone (M9+)")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_OverridesWorkForAnonymousUsers(t *testing.T) {
	t.Skip("translation overrides: M7 (admin)")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_ReturnsNothingWithoutOverriddenTranslations(t *testing.T) {
	r := newForum(t).get("/extra-locales/" + fakeDigest + "/en/overrides.js").AssertOK()
	if r.Body != "" {
		t.Fatalf("body %q, want empty", truncate(r.Body))
	}
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_ReturnsTheCorrectOverrideTranslations(t *testing.T) {
	t.Skip("translation overrides: M7 (admin)")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_ReturnsOverridesFromTheFallbackLocale(t *testing.T) {
	t.Skip("translation overrides: M7 (admin)")
}

// "returns the translations properly": the MessageFormat bundle is the
// vendored output_MF.
//
// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_ReturnsMessageFormatTranslations(t *testing.T) {
	u, err := locales.URL("mf", "en", "localhost")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := fs.ReadFile(resources.Locales, "en/mf.js")
	if err != nil {
		t.Fatal(err)
	}
	if got := newForum(t).get(u).AssertOK().Body; got != string(raw) {
		t.Fatalf("mf bundle differs from the vendored output (%d vs %d bytes)", len(got), len(raw))
	}
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_BundleJSHashIsComputedOncePerLocaleAndBundle(t *testing.T) {
	t.Skip("stubs bundle_js: digests of vendored bundles are computed once per process (compat/locales bundle.load)")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_ClientOverridesExist(t *testing.T) {
	t.Skip("translation overrides: M7 (admin)")
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_BundleJSWithHash(t *testing.T) {
	t.Skip("stubs bundle_js: covered by TestExtraLocalesController_CachesForAYearWhenTheVersionMatches")
}

// "builds the locale bundle URL with a version digest"
//
// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_URLHasAVersionDigest(t *testing.T) {
	u, err := locales.URL("admin", "en", "localhost")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\A/extra-locales/[0-9a-f]{40}/en/admin\.js\z`).MatchString(u) {
		t.Fatalf("url %q", u)
	}
}

// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_URLIncludesSubfolderAndCDN(t *testing.T) {
	t.Skip("subfolder and CDN installs are not supported before M11 (deployment)")
}

// "includes locale correctly"
//
// parity:spec:spec/requests/extra_locales_controller_spec.rb
func TestExtraLocalesController_URLIncludesTheLocale(t *testing.T) {
	for locale, want := range map[string]string{"en": "/en/admin.js", "fr": "/fr/admin.js"} {
		u, err := locales.URL("admin", locale, "localhost")
		if err != nil || !strings.Contains(u, want) {
			t.Fatalf("URL(admin, %s) = %q, %v; want it to include %s", locale, u, err, want)
		}
	}
}
