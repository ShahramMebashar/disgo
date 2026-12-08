package ported_test

import (
	"testing"
)

// spec/requests/site_controller_spec.rb, the anonymous examples of #site
// and #basic_info (the M1 actions). #banner, #emoji and #statistics are not
// M1 actions.

// parity:spec:spec/requests/site_controller_spec.rb
func TestSiteController_SiteSerializesOnlyTheTagsAnonymousUsersMaySee(t *testing.T) {
	t.Skip("tags: M6 (anonymous_default_navigation_menu_tags; M1-followups Tags)")
}

// parity:spec:spec/requests/site_controller_spec.rb
func TestSiteController_SiteLocalizesExtensionlessCrawlerRequests(t *testing.T) {
	t.Skip("content localization and the request locale: M1-followups (Locale from Accept-Language)")
}

// "is visible always even for sites requiring login"
//
// parity:spec:spec/requests/site_controller_spec.rb
func TestSiteController_BasicInfoIsVisibleEvenForSitesRequiringLogin(t *testing.T) {
	f := newForum(t)
	f.exec(`insert into uploads (id, user_id, original_filename, filesize, width, height, url, sha1, extension, created_at, updated_at)
		values (101, -1, 'logo.png', 100, 10, 10, '/uploads/default/original/1X/logo.png', 'abc', 'png', now(), now())`)
	f.setting("login_required", "true")
	f.setting("title", "Hammer Time")
	f.setting("site_description", "A time for Hammer")
	for _, s := range []string{"logo", "logo_small", "apple_touch_icon", "mobile_logo"} {
		f.setting(s, "101")
	}
	f.setting("include_in_discourse_discover", "true")
	r := f.get("/site/basic-info.json").AssertOK()
	j := decode(t, r)
	want := "http://localhost/uploads/default/original/1X/logo.png"
	for k, v := range map[string]any{
		"title": "Hammer Time", "description": "A time for Hammer",
		"logo_url": want, "apple_touch_icon_url": want, "logo_small_url": want, "mobile_logo_url": want,
		"login_required": true, "locale": "en", "include_in_discourse_discover": true,
	} {
		if j[k] != v {
			t.Errorf("%s = %v, want %v", k, j[k], v)
		}
	}
	// The reference's spec runs with no color scheme (Theme.clear_default!)
	// and reads the 3-digit test palette; Disgo serves the shipped default
	// palette, whose header colors the oracle case site-basic-info compares.
	for _, k := range []string{"header_primary_color", "header_background_color"} {
		if s, _ := j[k].(string); s == "" {
			t.Errorf("%s missing", k)
		}
	}
}

// parity:spec:spec/requests/site_controller_spec.rb
func TestSiteController_BasicInfoIncludesFalseValues(t *testing.T) {
	f := newForum(t)
	f.setting("include_in_discourse_discover", "false")
	f.setting("login_required", "false")
	j := decode(t, f.get("/site/basic-info.json").AssertOK())
	if j["include_in_discourse_discover"] != false || j["login_required"] != false {
		t.Fatalf("include_in_discourse_discover %v, login_required %v", j["include_in_discourse_discover"], j["login_required"])
	}
}
