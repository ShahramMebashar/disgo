// Derived from Discourse app/controllers/theme_javascripts_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
)

// themeDigestRe is the route constraint digest: /\h{40}/ with format js.
var themeDigestRe = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

// ThemeJavascript ports ThemeJavascriptsController#show for the vendored
// theme -1 JS (Foundation). Last-Modified is the JavascriptCache row's
// updated_at captured at vendoring; an unknown digest is 404.
func ThemeJavascript(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	m, err := loadMeta()
	if err != nil {
		return web.Fail(err)
	}
	digest, isJS := strings.CutSuffix(r.PathValue("digest"), ".js")
	lastModified, known := m.ThemeLastModified[digest]
	if !isJS || !themeDigestRe.MatchString(digest) || !known {
		return request.Finish(notFound(), s)
	}
	if notModified(r, httpTime(lastModified)) {
		return request.Finish(web.Text("").WithStatus(http.StatusNotModified), s)
	}
	raw, ok := readVendored("theme/" + digest + ".js")
	if !ok {
		return request.Finish(notFound(), s)
	}
	res := web.Text(string(raw)).
		WithHeader("Content-Type", "text/javascript").
		WithHeader("Content-Disposition", `inline; filename="`+digest+`.js"; filename*=UTF-8''`+digest+".js").
		WithHeader("Content-Transfer-Encoding", "binary").
		WithHeader("Last-Modified", lastModified).
		WithHeader("Cache-Control", immutableForAYear).
		WithHeader("Access-Control-Allow-Origin", "*")
	return request.Finish(res, s)
}
