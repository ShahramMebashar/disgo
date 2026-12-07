// Derived from Discourse app/controllers/stylesheets_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/request"
)

var (
	// stylesheetNameRe is the route constraint name: /[-a-z0-9_]+/.
	stylesheetNameRe = regexp.MustCompile(`^[-a-z0-9_]+$`)
	// digestSplitRe is params[:name].split(/_([a-f0-9]{40})/).
	digestSplitRe = regexp.MustCompile(`^(.*?)_([a-f0-9]{40})`)
)

// Stylesheet ports StylesheetsController#show for the compiled baseline CSS
// vendored in css/ (ADR 0008: SCSS compilation is M8). A target without a
// digest serves its vendored stylesheet, as the reference serves the latest.
// Last-Modified is the vendoring time; the reference sends its
// StylesheetCache row's created_at, absent on the very first request.
func Stylesheet(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	m, err := loadMeta()
	if err != nil {
		return web.Fail(err)
	}
	base, isCSS := strings.CutSuffix(r.PathValue("name"), ".css")
	if !isCSS || !stylesheetNameRe.MatchString(base) {
		return request.Finish(notFound(), s)
	}
	name, ok := vendoredStylesheet(m.Stylesheets, base)
	if !ok {
		return request.Finish(notFound(), s)
	}
	modified := httpTime(m.VendoredAt)
	if notModified(r, modified) {
		return request.Finish(web.Text("").WithStatus(http.StatusNotModified), s)
	}
	raw, ok := readVendored("css/" + name + ".css")
	if !ok {
		return request.Finish(notFound(), s)
	}
	res := web.Text(string(raw)).
		WithHeader("Content-Type", "text/css").
		WithHeader("Content-Disposition", `inline; filename="`+name+`.css"; filename*=UTF-8''`+name+".css").
		WithHeader("Content-Transfer-Encoding", "binary").
		WithHeader("Last-Modified", modified.UTC().Format(http.TimeFormat)).
		WithHeader("Cache-Control", immutableForAYear).
		WithHeader("Access-Control-Allow-Origin", "*")
	return request.Finish(res, s)
}

// vendoredStylesheet finds the stylesheet a request names: target_digest
// exactly, or a bare target.
func vendoredStylesheet(names []string, requested string) (string, bool) {
	target, digest := requested, ""
	if m := digestSplitRe.FindStringSubmatch(requested); m != nil {
		target, digest = m[1], m[2]
	}
	for _, n := range names {
		if m := digestSplitRe.FindStringSubmatch(n); m != nil && m[1] == target && (digest == "" || m[2] == digest) {
			return n, true
		}
	}
	return "", false
}

// httpTime parses a vendored HTTP date, zero when absent.
func httpTime(s string) time.Time {
	t, _ := http.ParseTime(s)
	return t
}
