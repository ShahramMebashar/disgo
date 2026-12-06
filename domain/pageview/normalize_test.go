package pageview

import "testing"

func TestNormalizeReferrer(t *testing.T) {
	for raw, want := range map[string]string{
		"https://www.Example.com/a/b/?utm_source=x&q=1&fbclid=2#frag": "example.com/a/b?q=1",
		"http://localhost/":       "localhost",
		"https://bücher.example/": "xn--bcher-kva.example",
	} {
		if got, ok := NormalizeReferrer(raw); !ok || got != want {
			t.Errorf("NormalizeReferrer(%q) = %q, %v; want %q", raw, got, ok, want)
		}
	}
	for _, raw := range []string{"", "  ", "/just/a/path", "::bad"} {
		if got, ok := NormalizeReferrer(raw); ok {
			t.Errorf("NormalizeReferrer(%q) = %q, want nil", raw, got)
		}
	}
}

func TestNormalizeSitePath(t *testing.T) {
	for raw, want := range map[string]string{
		"http://localhost/t/slug/1/": "/t/slug/1",
		"http://localhost":           "/",
		"/latest?x=1":                "/latest",
		"latest":                     "/latest",
	} {
		if got, ok := NormalizeSitePath(raw); !ok || got != want {
			t.Errorf("NormalizeSitePath(%q) = %q, %v; want %q", raw, got, ok, want)
		}
	}
	if got, ok := NormalizeSitePath("ftp://localhost/x"); ok {
		t.Errorf("ftp URL = %q, want nil", got)
	}
}

func TestNormalizeLanguage(t *testing.T) {
	for raw, want := range map[string]string{
		"en-US": "en", "en_GB": "en", "zh-hant-TW": "zh-Hant", "PT": "pt", "": "", "!!": "",
	} {
		if got := NormalizeLanguage(raw); got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestBrowser(t *testing.T) {
	for ua, want := range map[string]int{
		"Mozilla/5.0 (Macintosh) AppleWebKit/537.36 Chrome/120 Safari/537.36":    BrowserChrome,
		"Mozilla/5.0 Chrome/120 Safari/537.36 Edg/120":                           BrowserEdge,
		"Mozilla/5.0 (Macintosh) AppleWebKit/605 Version/17 Safari/605.1.15":     BrowserSafari,
		"Mozilla/5.0 (X11; Linux x86_64; rv:120.0) Gecko/20100101 Firefox/120.0": BrowserFirefox,
		"curl/8.0": BrowserUnknown,
	} {
		if got := Browser(ua); got != want {
			t.Errorf("Browser(%q) = %d, want %d", ua, got, want)
		}
	}
}

func TestSlice(t *testing.T) {
	if got := Slice("héllo", 2); got != "hé" {
		t.Errorf("Slice = %q", got)
	}
	if got := Slice("ab", 5); got != "ab" {
		t.Errorf("Slice = %q", got)
	}
}
