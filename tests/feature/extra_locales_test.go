package feature_test

import (
	"crypto/sha1" //nolint:gosec // Discourse's digest algorithm (extra_locales_controller.rb:105).
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"app/domain/i18n"
	"app/resources"
	"app/tests"
)

func vendoredBundle(t *testing.T, locale, bundle string) (js, digest string) {
	t.Helper()
	raw, err := fs.ReadFile(resources.Locales, locale+"/"+bundle+".js")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha1.Sum([]byte("3|" + string(raw))) //nolint:gosec // see import.
	return string(raw), hex.EncodeToString(sum[:])
}

// parity:route:GET /extra-locales/:digest/:locale/:bundle
// parity:action:extra_locales#show
func TestExtraLocalesServesVendoredMainWithDigest(t *testing.T) {
	js, digest := vendoredBundle(t, "en", "main")
	if strings.Contains(js, "Welcome to Discourse") {
		t.Fatal("vendored bundle is not rebranded")
	}
	c := tests.New(t)
	for _, path := range []string{"/extra-locales/" + digest + "/en/main.js", "/extra-locales/" + digest + "/en/main"} {
		r := c.Get(path).AssertOK().
			AssertHeader("Cache-Control", "max-age=31556952, public, immutable").
			AssertHeader("Access-Control-Allow-Origin", "*")
		r.AssertHeader("Content-Type", "application/javascript; charset=utf-8")
		if got := r.Body; got != js {
			t.Fatalf("%s: body differs from vendored main.js (%d vs %d bytes)", path, len(got), len(js))
		}
	}
	_, mfDigest := vendoredBundle(t, "en", "mf")
	c.Get("/extra-locales/"+mfDigest+"/en/mf.js").AssertOK().
		AssertHeader("Cache-Control", "max-age=31556952, public, immutable")
}

// parity:action:extra_locales#show
func TestExtraLocalesNonMatchingDigestIsNotImmutable(t *testing.T) {
	js, _ := vendoredBundle(t, "de", "main")
	r := tests.New(t).Get("/extra-locales/" + strings.Repeat("0", 40) + "/de/main.js").AssertOK()
	if cc := r.Header.Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Fatalf("Cache-Control %q", cc)
	}
	r.AssertHeader("Access-Control-Allow-Origin", "*")
	if r.Body != js {
		t.Fatal("body differs from vendored de main.js")
	}
}

// parity:action:extra_locales#show
func TestExtraLocalesBadDigestLength400(t *testing.T) {
	tests.New(t).Get("/extra-locales/short/en/main.js").AssertStatus(400)
}

// parity:action:extra_locales#show
func TestExtraLocalesUnknownBundle404(t *testing.T) {
	z := strings.Repeat("0", 40)
	c := tests.New(t)
	c.Get("/extra-locales/" + z + "/en/bogus.js").AssertStatus(404)
	c.Get("/extra-locales/" + z + "/xx/main.js").AssertStatus(404)
}

func TestVendoredServerStringsAreRebrandedAndFallBack(t *testing.T) {
	rebrand, err := i18n.LoadRebrand(resources.Locales, "rebrand.yaml")
	if err != nil {
		t.Fatal(err)
	}
	b, err := i18n.Load(resources.Locales, rebrand)
	if err != nil {
		t.Fatal(err)
	}
	if got := b.T("en", "powered_by_html", nil); strings.Contains(got, "Discourse") || !strings.Contains(got, "Disgo") {
		t.Fatalf("powered_by_html: %q", got)
	}
	if got := b.T("en", "js.filters.top.title", nil); got != "Top" {
		t.Fatalf("js.filters.top.title: %q", got)
	}
	if got := b.T("de", "original_poster", nil); got == "" || strings.HasPrefix(got, "Translation missing") {
		t.Fatalf("de original_poster: %q", got)
	}
	if len(b.Locales()) != 49 {
		t.Fatalf("locales: %d", len(b.Locales()))
	}
}

// The corpus cases carry Disgo's digests in their request paths; revendoring
// changes them, so keep them in step with the vendored bundles.
func TestExtraLocalesCorpusDigestsMatchVendoredBundles(t *testing.T) {
	re := regexp.MustCompile(`/extra-locales/([0-9a-f]{40})/([\w]+)/(main|mf|admin|wizard)\.js`)
	files, err := filepath.Glob("../../oracle/corpus/locales/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("corpus cases: %v %v", files, err)
	}
	seen := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
			if m[2] == "xx" || m[1] == strings.Repeat("0", 40) {
				continue // error cases use a placeholder digest
			}
			seen++
			if _, want := vendoredBundle(t, m[2], m[3]); m[1] != want {
				t.Errorf("%s: digest %s, vendored %s/%s is %s", f, m[1], m[2], m[3], want)
			}
		}
	}
	if seen != 5 {
		t.Errorf("checked %d digests, want 5", seen)
	}
}

// parity:action:extra_locales#show
func TestExtraLocalesServesAdminAndWizardBundles(t *testing.T) {
	c := tests.New(t)
	for _, b := range []string{"admin", "wizard"} {
		js, digest := vendoredBundle(t, "en", b)
		if strings.Contains(js, "Welcome to Discourse") {
			t.Fatalf("%s is not rebranded", b)
		}
		r := c.Get("/extra-locales/"+digest+"/en/"+b+".js").AssertOK().
			AssertHeader("Cache-Control", "max-age=31556952, public, immutable").
			AssertHeader("Access-Control-Allow-Origin", "*")
		if r.Body != js {
			t.Fatalf("%s: body differs from vendored bundle", b)
		}
	}
}

// Without translation overrides (none exist before M7) the reference answers
// 200 with an empty body; the digest of "" is sha1("3|").
//
// parity:action:extra_locales#show
func TestExtraLocalesOverridesIsEmpty200(t *testing.T) {
	c := tests.New(t)
	empty := sha1.Sum([]byte("3|")) //nolint:gosec // see import.
	d := hex.EncodeToString(empty[:])
	r := c.Get("/extra-locales/"+d+"/en/overrides.js?__ws=localhost").AssertOK().
		AssertHeader("Cache-Control", "max-age=31556952, public, immutable").
		AssertHeader("Access-Control-Allow-Origin", "*").
		AssertHeader("Content-Type", "application/javascript; charset=utf-8")
	if r.Body != "" {
		t.Fatalf("body %q", r.Body)
	}
	r = c.Get("/extra-locales/"+strings.Repeat("0", 40)+"/de/overrides.js").AssertOK().
		AssertHeader("Cache-Control", "no-cache, no-store")
	if r.Body != "" {
		t.Fatalf("body %q", r.Body)
	}
	c.Get("/extra-locales/" + d + "/xx/overrides.js").AssertStatus(404)
}

func TestServerStringsAvailableAtBootWithoutAnyRequest(t *testing.T) {
	tests.New(t)
	if got := i18n.T("en", "not_logged_in", nil); got != "You need to be logged in to do that." {
		t.Fatalf("got %q", got)
	}
	if got := i18n.T("en", "powered_by_html", nil); strings.Contains(got, "Discourse") {
		t.Fatalf("got %q", got)
	}
}
