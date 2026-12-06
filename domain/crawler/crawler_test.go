package crawler

import (
	"testing"

	"app/domain/settings"
)

func TestIs(t *testing.T) {
	s := settings.New(settings.Defs, settings.MapValues{}, nil)
	const chrome = "Mozilla/5.0 (Macintosh) AppleWebKit/537.36 Chrome/120 Safari/537.36"
	for _, c := range []struct {
		ua, via string
		want    bool
	}{
		{chrome, "", false},
		{"", "", true},
		{"curl/8.0", "", true},
		{"Mozilla/5.0 (compatible; Googlebot/2.1)", "", true},
		{"Mozilla/5.0 (Linux; Android) Chrome/120 Mobile Safari/537.36 cubot", "", false},
		{"Mozilla/5.0 Discourse Hub", "", true},
		{"Mozilla/5.0 Discourse Hub Mobile", "", false},
		{chrome, "1.1 web.archive.org", true},
	} {
		if got := Is(s, c.ua, c.via); got != c.want {
			t.Errorf("Is(%q, %q) = %v, want %v", c.ua, c.via, got, c.want)
		}
	}
}
