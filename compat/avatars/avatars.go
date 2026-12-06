// Derived from Discourse app/controllers/user_avatars_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package avatars ports Discourse's UserAvatarsController actions an
// anonymous visitor reaches: the letter avatar proxy and user avatars.
package avatars

import (
	"context"
	_ "embed"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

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

var (
	versionRe = regexp.MustCompile(`^[\w.-]+$`)
	letterRe  = regexp.MustCompile(`^[A-Za-z0-9_%-]{1,16}$`)
	colorRe   = regexp.MustCompile(`^[0-9A-Fa-f]{3,8}$`)
	sizeRe    = regexp.MustCompile(`^[0-9]{1,4}$`)
)

// ProxyLetter ports UserAvatarsController#show_proxy_letter. The reference
// fetches whatever the URL names and renders the blank avatar when upstream
// refuses it; Disgo only asks upstream for well-formed segments, and keeps
// downloads in a bounded in-process cache instead of the reference's disk one.
func ProxyLetter(r *web.Request) *web.Response {
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasPrefix(s.String("external_system_avatars_url"), "/letter_avatar_proxy") {
		return request.Finish(notFound(), s)
	}
	version, letter, color := r.PathValue("version"), r.PathValue("letter"), r.PathValue("color")
	size, isPNG := strings.CutSuffix(r.PathValue("size"), ".png")
	if strings.Contains(version+letter+color+size, "/") {
		return request.Finish(notFound(), s) // a routing error: segments never hold a slash
	}
	oneLetter := letterRe.MatchString(letter) || utf8.RuneCountInString(letter) == 1
	if !isPNG || !versionRe.MatchString(version) || !oneLetter || !colorRe.MatchString(color) || !sizeRe.MatchString(size) {
		return request.Finish(renderBlank(), s)
	}
	path := "/" + url.PathEscape(version) + "/letter/" + url.PathEscape(letter) + "/" + url.PathEscape(color) + "/" + url.PathEscape(size) + ".png"
	body, ok := proxyCache.get(path, func() ([]byte, bool) { return download(ctx, Upstream+path) })
	if !ok {
		return request.Finish(renderBlank(), s)
	}
	out := web.Text(string(body)).
		WithHeader("Content-Type", "image/png").
		WithHeader("Cache-Control", "max-age=31556952, public, immutable")
	return request.Finish(image(out, epoch), s)
}

// download fetches url (FileHelper.download: follows redirects, 10 second
// read timeout, 1 MB cap). The download outlives the request that started
// it, because other requests may be waiting for it.
func download(ctx context.Context, url string) ([]byte, bool) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), downloadTimeout)
	defer cancel()
	res, err := httpclient.Stream(ctx, http.MethodGet, url)
	if err != nil || res == nil {
		return nil, false
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxFileSize+1))
	if err != nil || len(body) > maxFileSize {
		return nil, false
	}
	return body, true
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
