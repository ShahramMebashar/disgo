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

func TestBlocked(t *testing.T) {
	const chrome = "Mozilla/5.0 (Macintosh) AppleWebKit/537.36 Chrome/120 Safari/537.36"
	open := settings.New(settings.Defs, settings.MapValues{"blocked_crawler_user_agents": ""}, nil)
	if Blocked(open, "Googlebot/2.1") {
		t.Fatal("no allow or block list: nothing is blocked")
	}
	blocked := settings.New(settings.Defs, settings.MapValues{"blocked_crawler_user_agents": "badbot"}, nil)
	if !Blocked(blocked, "BadBot/1.0") || Blocked(blocked, "curl/8.0") || Blocked(blocked, chrome) {
		t.Fatal("block list: only a crawler matching it is blocked")
	}
	allowed := settings.New(settings.Defs, settings.MapValues{"allowed_crawler_user_agents": "Googlebot"}, nil)
	if Blocked(allowed, "Googlebot/2.1") || !Blocked(allowed, "curl/8.0") || Blocked(allowed, chrome) {
		t.Fatal("allow list: every other crawler is blocked, browsers never")
	}
}

func TestShowBrowserUpdate(t *testing.T) {
	s := settings.New(settings.Defs, settings.MapValues{}, nil)
	if !ShowBrowserUpdate(s, "Mozilla/4.0 (compatible; MSIE 8.0)") || ShowBrowserUpdate(s, "Mozilla/5.0 Chrome/120") {
		t.Fatal("default browser_update_user_agents")
	}
	if ShowBrowserUpdate(settings.New(settings.Defs, settings.MapValues{"browser_update_user_agents": ""}, nil), "MSIE 8") {
		t.Fatal("a blank list never matches")
	}
}

func TestMobile(t *testing.T) {
	const iphone = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148"
	const ipad = "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) Mobile/15E148"
	if !MobileDevice(iphone) || MobileDevice(ipad) || MobileDevice("Mozilla/5.0 Chrome/120") {
		t.Fatal("MobileDetection.mobile_device?")
	}
	if !ModernMobileDevice(iphone) || !ModernMobileDevice(ipad) || ModernMobileDevice("Mozilla/5.0 (iPhone; CPU iPhone OS 15_0 like Mac OS X)") ||
		!ModernMobileDevice("Chrome/120") || ModernMobileDevice("Chrome/87") || !ModernMobileDevice("Firefox/85") {
		t.Fatal("MobileDetection.modern_mobile_device?")
	}
}
