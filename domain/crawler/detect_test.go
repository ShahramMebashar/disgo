package crawler

import (
	"net/url"
	"testing"

	"app/domain/settings"
)

func TestIsCrawlerRequest(t *testing.T) {
	const chrome = "Mozilla/5.0 (Macintosh) AppleWebKit/537.36 Chrome/120 Safari/537.36"
	const googlebot = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	s := settings.New(settings.Defs, settings.MapValues{}, nil)
	noFragments := settings.New(settings.Defs, settings.MapValues{"enable_escaped_fragments": "false"}, nil)
	q := func(raw string) url.Values { v, _ := url.ParseQuery(raw); return v }
	for _, c := range []struct {
		name, ua, via, query, mediaType string
		s                               *settings.Settings
		want                            bool
	}{
		{"browser", chrome, "", "", "", s, false},
		{"googlebot", googlebot, "", "", "", s, true},
		{"curl is a crawler", "curl/8.7.1", "", "", "", s, true},
		{"no user agent is never the crawler layout", "", "", "", "", s, false},
		{"a blank user agent is none", "  ", "", "", "", s, false},
		{"wayback via", chrome, "1.1 web.archive.org", "", "", s, true},
		{"discourse hub is not a crawler layout", "Mozilla/5.0 Discourse Hub", "", "", "", s, false},
		{"old browser", "Mozilla/4.0 (compatible; MSIE 8.0)", "", "", "", s, true},
		{"print", chrome, "", "print=true", "", s, true},
		{"print without a value", chrome, "", "print", "", s, true},
		{"escaped fragment", chrome, "", "_escaped_fragment_=", "", s, true},
		{"escaped fragment disabled", chrome, "", "_escaped_fragment_=", "", noFragments, false},
		{"json format", googlebot, "", "format=json", "", s, false},
		{"rss format", googlebot, "", "format=rss", "", s, false},
		{"html media type", googlebot, "", "", "text/html", s, true},
		{"non-html media type", googlebot, "", "", "application/json", s, false},
	} {
		if got := IsCrawlerRequest(c.ua, c.via, q(c.query), c.mediaType, c.s); got != c.want {
			t.Errorf("%s: IsCrawlerRequest = %v, want %v", c.name, got, c.want)
		}
	}
}
