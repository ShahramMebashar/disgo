// Derived from Discourse app/controllers/user_avatars_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package avatars ports Discourse's UserAvatarsController actions an
// anonymous visitor reaches: the letter avatar proxy and user avatars.
package avatars

import (
	"context"
	_ "embed"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"app/compat/request"
)

//go:embed avatar.png
var blank string

// Upstream is the avatar CDN the letter avatar proxy fetches from
// (user_avatars_controller.rb:30-53). The privacy and rebrand concern of
// proxying a third party is tracked for M7; the behaviour matches the
// reference until then.
var Upstream = "https://avatars.discourse-cdn.com"

const (
	// maxFileSize is #max_file_size: 1 megabyte.
	maxFileSize = 1 << 20
	// downloadTimeout is the reference's read_timeout.
	downloadTimeout = 10 * time.Second
)

// epoch is Time.new(1990, 01, 01), the Last-Modified of proxied and blank avatars.
var epoch = time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)

// ProxyLetter ports UserAvatarsController#show_proxy_letter. The reference
// caches the download on disk; Disgo relies on the immutable response.
func ProxyLetter(r *web.Request) *web.Response {
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasPrefix(s.String("external_system_avatars_url"), "/letter_avatar_proxy") {
		return request.Finish(notFound(), s)
	}
	size, ok := strings.CutSuffix(r.PathValue("size"), ".png")
	if !ok {
		return request.Finish(notFound(), s)
	}
	url := Upstream + "/" + r.PathValue("version") + "/letter/" + r.PathValue("letter") + "/" +
		r.PathValue("color") + "/" + size + ".png"
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	res, err := httpclient.Get(ctx, url)
	if err != nil || !res.Successful() || len(res.Body) > maxFileSize {
		return request.Finish(renderBlank(), s)
	}
	out := web.Text(string(res.Body)).
		WithHeader("Content-Type", "image/png").
		WithHeader("Cache-Control", "max-age=31556952, public, immutable")
	return request.Finish(image(out, epoch), s)
}

// User ports UserAvatarsController#show for a user whose avatar is not an
// upload Disgo holds: M1 has no upload store, so every request gets the
// blank avatar (render_blank), as a user without an uploaded avatar does.
func User(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasSuffix(r.PathValue("version"), ".png") {
		return request.Finish(notFound(), s)
	}
	return request.Finish(renderBlank(), s)
}

// renderBlank is #render_blank: public/images/avatar.png for ten minutes.
func renderBlank() *web.Response {
	res := web.Text(blank).
		WithHeader("Content-Type", "image/png").
		WithHeader("Cache-Control", "max-age=600, public")
	return image(res, epoch)
}

// image adds what apply_cdn_headers and send_file add to an avatar.
func image(res *web.Response, modified time.Time) *web.Response {
	return res.
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Content-Transfer-Encoding", "binary").
		WithHeader("Last-Modified", modified.UTC().Format(http.TimeFormat))
}

func notFound() *web.Response {
	return web.Text("").WithStatus(http.StatusNotFound).WithHeader("Content-Type", "text/html; charset=utf-8")
}
