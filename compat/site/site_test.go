package site

import (
	"testing"

	"app/domain/rbjson"
	"app/domain/settings"
)

// Site.json_for's login_required hash (app/models/site.rb:246-270).
func TestLoginRequiredHash(t *testing.T) {
	s := settings.New(settings.Defs, settings.MapValues{"login_required": "t", "tos_url": "https://example.com/tos",
		"full_name_requirement": "required_at_signup"}, nil)
	h, err := loginRequiredHash(t.Context(), s)
	if err != nil {
		t.Fatal(err)
	}
	b, err := rbjson.Encode(h, true)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"periods":["all","yearly","quarterly","monthly","weekly","daily"],` +
		`"filters":["latest","unread","new","unseen","top","read","posted","bookmarks","hot","votes"],` +
		`"anonymous_list_filters":["latest","top","hot","votes"],"user_fields":[],"auth_providers":[],` +
		`"full_name_required_for_signup":true,"full_name_visible_in_signup":true,` +
		`"tos_url":"https://example.com/tos","privacy_policy_url":null,` +
		`"upcoming_changes_with_css":["enable_composer_redesign","enable_main_outlet_grid_layout_change",` +
		`"enable_new_checkbox_style","floating_dismiss_topics_on_mobile","modernize_foundation_theme"]}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}
