package user

import (
	"testing"

	"app/domain/settings"
)

type uploads map[int64]settings.Upload

func (u uploads) Upload(id int64) (settings.Upload, bool) { v, ok := u[id]; return v, ok }
func (uploads) Optimized(int64, int, int) (string, bool)  { return "", false }
func (uploads) FullURL(url string) string                 { return "http://localhost" + url }

func ctx(v settings.MapValues, up uploads) Context {
	return Context{Settings: settings.New(settings.Defs, v, up), Hostname: "localhost"}
}

// Reference /u/alice.json and /u/admin1.json avatar_template on the basic fixture.
func TestLetterAvatarTemplateMatchesReference(t *testing.T) {
	x := ctx(nil, nil)
	for name, want := range map[string]string{
		"alice":  "/letter_avatar_proxy/v4/letter/a/779978/{size}.png",
		"admin1": "/letter_avatar_proxy/v4/letter/a/bbce88/{size}.png",
	} {
		if got := AvatarTemplate(x, Avatar{ID: 2, Username: name}); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

func TestSystemAvatarUsesSmallLogoElseUploadedAvatar(t *testing.T) {
	id := int64(1)
	system := Avatar{ID: SystemUserID, Username: "system", UploadedAvatarID: &id}
	logo := uploads{-6: {URL: "/images/discourse-logo-sketch-small.png"}}
	if got := AvatarTemplate(ctx(nil, logo), system); got != "/images/discourse-logo-sketch-small.png" {
		t.Errorf("small logo: %s", got)
	}
	off := ctx(settings.MapValues{"use_site_small_logo_as_system_avatar": "f"}, logo)
	if got := AvatarTemplate(off, system); got != "/user_avatar/localhost/system/{size}/1_2.png" {
		t.Errorf("uploaded avatar: %s", got)
	}
}
