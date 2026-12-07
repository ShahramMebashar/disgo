// Derived from Discourse app/controllers/svg_sprite_controller.rb and lib/svg_sprite.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package assets

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/compat/request"
	"app/services"
)

var (
	// hostnameRe is the route constraint hostname: /[\w\.-]+/.
	hostnameRe = regexp.MustCompile(`^[\w.-]+$`)
	// spriteFileRe is svg-:theme_id-:version.js with theme_id /(-?[0-9]+)?/
	// and version /\h{40}/.
	spriteFileRe = regexp.MustCompile(`^svg-(-?[0-9]+)?-([0-9a-fA-F]{40})\.js$`)
)

// SVGSprite ports SvgSpriteController#show for the vendored baseline sprite
// (core icons plus the Foundation theme's; theme ids that add no icons share
// its version, as on the reference). Another version redirects to the
// current path for the requested theme id.
func SVGSprite(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	m, err := loadMeta()
	if err != nil {
		return web.Fail(err)
	}
	match := spriteFileRe.FindStringSubmatch(r.PathValue("file"))
	if match == nil || !hostnameRe.MatchString(r.PathValue("hostname")) {
		return request.Finish(notFound(), s)
	}
	if match[2] != m.SVGSpriteVersion {
		themeID := ""
		if match[1] != "" {
			n, _ := strconv.Atoi(match[1])
			themeID = strconv.Itoa(n)
		}
		return request.Finish(redirectToCurrent(r, "/svg-sprite/%s/svg-"+themeID+"-"+m.SVGSpriteVersion+".js"), s)
	}
	raw, ok := readVendored("svg-sprite/svg--1-" + m.SVGSpriteVersion + ".js")
	if !ok {
		return request.Finish(notFound(), s)
	}
	return request.Finish(generatedJS(raw), s)
}

// generatedJS is how the sprite and highlight.js actions render their
// bundle: render plain as application/javascript, a Last-Modified ten years
// back and a year of immutable caching.
func generatedJS(raw []byte) *web.Response {
	return web.Text(string(raw)).
		WithHeader("Content-Type", "application/javascript; charset=utf-8").
		WithHeader("Last-Modified", time.Now().AddDate(-10, 0, 0).UTC().Format(http.TimeFormat)).
		WithHeader("Cache-Control", immutableForAYear).
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Vary", request.Vary)
}

// redirectToCurrent is the redirect to the current bundle path; %s in path
// stands for Discourse.current_hostname.
func redirectToCurrent(r *web.Request, path string) *web.Response {
	base := services.From(r.Context()).BaseURL
	location := request.Absolute(base, strings.Replace(path, "%s", request.HostOf(base), 1))
	return web.Redirect(location).
		WithHeader("Content-Type", "text/html; charset=utf-8").
		WithHeader("Cache-Control", noCache).
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Vary", "Accept")
}
