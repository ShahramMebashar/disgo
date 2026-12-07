package request

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"

	"app/domain/settings"
)

func TestCrawler(t *testing.T) {
	s := settings.New(settings.Defs, settings.MapValues{}, nil)
	const chrome = "Mozilla/5.0 (Macintosh) AppleWebKit/537.36 Chrome/120 Safari/537.36"
	const googlebot = "Mozilla/5.0 (compatible; Googlebot/2.1)"
	for _, c := range []struct {
		target, ua string
		want       bool
	}{
		{"/latest", googlebot, true},
		{"/latest.json", googlebot, false},
		{"/latest?format=json", googlebot, false},
		{"/latest.html?format=json", googlebot, true}, // the extension beats ?format=
		{"/latest.json?format=html", googlebot, false},
		{"/t/a-topic/8/print", chrome, true}, // the print route's defaults
		{"/t/a-topic/8", chrome, false},
		{"/t/8/print", chrome, false},
	} {
		r := httptest.NewRequest(http.MethodGet, "http://localhost"+c.target, nil)
		r.Header.Set("User-Agent", c.ua)
		if got := Crawler(web.NewRequest(r), s); got != c.want {
			t.Errorf("%s as %q: Crawler = %v, want %v", c.target, c.ua, got, c.want)
		}
	}
}
