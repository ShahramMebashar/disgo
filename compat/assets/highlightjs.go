// Derived from Discourse app/controllers/highlight_js_controller.rb and lib/highlight_js.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
)

// HighlightJS ports HighlightJsController#show for the vendored bundle of
// the default highlighted_languages (another setting value is unsupported
// until M8, ADR 0008). Another version redirects to the current path.
func HighlightJS(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	m, err := loadMeta()
	if err != nil {
		return web.Fail(err)
	}
	version, isJS := strings.CutSuffix(r.PathValue("file"), ".js")
	if !isJS || !hostnameRe.MatchString(r.PathValue("hostname")) {
		return request.Finish(notFound(), s)
	}
	if version != m.HighlightJSVersion {
		return request.Finish(redirectToCurrent(r, "/highlight-js/%s/"+m.HighlightJSVersion+".js"), s)
	}
	raw, ok := readVendored("highlight-js/" + version + ".js")
	if !ok {
		return request.Finish(notFound(), s)
	}
	return request.Finish(generatedJS(raw), s)
}
