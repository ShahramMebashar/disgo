package feature_test

import (
	"crypto/md5"
	"encoding/hex"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

const avatarMD5 = "9ca83e13225743de823f877e6c3c1cec" // the reference's public/images/avatar.png

// Reference curl /letter_avatar_proxy/v4/letter/a/ff0000/45.png (oracle): the
// upstream image under immutable caching and a 1990 Last-Modified.
//
// parity:route:GET /letter_avatar_proxy/:version/letter/:letter/:color/:size.png
// parity:action:user_avatars#show_proxy_letter
func TestLetterAvatarProxiesUpstream(t *testing.T) {
	c := tests.New(t)
	fake := httpclienttest.New(c).Respond("avatars.discourse-cdn.com/v4/letter/a/ff0000/45.png", httpclienttest.Text("PNGDATA")).PreventStrayRequests()
	r := c.Get("/letter_avatar_proxy/v4/letter/a/ff0000/45.png").AssertOK().
		AssertHeader("Content-Type", "image/png").
		AssertHeader("Cache-Control", "max-age=31556952, public, immutable").
		AssertHeader("Last-Modified", "Mon, 01 Jan 1990 00:00:00 GMT").
		AssertHeader("Access-Control-Allow-Origin", "*").
		AssertHeader("Content-Transfer-Encoding", "binary")
	if r.Body != "PNGDATA" {
		t.Errorf("body = %q", r.Body)
	}
	fake.AssertSentCount(1)
}

// An upstream failure renders the blank avatar (render_blank): 10 minutes,
// public, Last-Modified 1990. A setting that no longer points at the proxy
// is a 404.
//
// parity:action:user_avatars#show_proxy_letter
func TestLetterAvatarProxyFailureAndDisabled(t *testing.T) {
	c := tests.New(t)
	httpclienttest.New(c).Respond("avatars.discourse-cdn.com/*", httpclienttest.Status(404)).PreventStrayRequests()
	r := c.Get("/letter_avatar_proxy/v4/letter/a/ff0000/45.png").AssertOK().
		AssertHeader("Cache-Control", "max-age=600, public").
		AssertHeader("Last-Modified", "Mon, 01 Jan 1990 00:00:00 GMT")
	if sum := md5.Sum([]byte(r.Body)); hex.EncodeToString(sum[:]) != avatarMD5 {
		t.Errorf("blank avatar md5 = %x", sum)
	}
	setSetting(t, c, "external_system_avatars_url", "https://example.com/{first_letter}.png")
	c.Get("/letter_avatar_proxy/v4/letter/a/ff0000/45.png").AssertStatus(404)
}

// Reference curl /user_avatar/localhost/nouser/45/1.png: a user without an
// uploaded avatar gets render_blank.
//
// parity:route:GET /user_avatar/:hostname/:username/:size/:version.png
// parity:action:user_avatars#show
func TestUserAvatarWithoutUploadIsBlank(t *testing.T) {
	r := tests.New(t).Get("/user_avatar/localhost/nouser/45/1.png").AssertOK().
		AssertHeader("Content-Type", "image/png").
		AssertHeader("Cache-Control", "max-age=600, public").
		AssertHeader("Last-Modified", "Mon, 01 Jan 1990 00:00:00 GMT").
		AssertHeader("Access-Control-Allow-Origin", "*")
	if sum := md5.Sum([]byte(r.Body)); hex.EncodeToString(sum[:]) != avatarMD5 || len(r.Body) != 2608 {
		t.Errorf("blank avatar md5 = %x, %d bytes", sum, len(r.Body))
	}
}
