// Derived from Discourse app/controllers/forums_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-05.

// Package forums ports Discourse's ForumsController.
package forums

import (
	"net/url"
	"strings"

	"go.laravel.com/web"

	"app/services"
)

const textPlain = "text/plain; charset=utf-8"

// Status ports ForumsController#status (app/controllers/forums_controller.rb:11-21).
func Status(r *web.Request) *web.Response {
	if cluster, present := clusterParam(r.URL.RawQuery); present {
		name := services.From(r.Context()).ClusterName
		switch {
		case name == "":
			return text("cluster name not configured").WithStatus(500)
		case cluster == nil || name != *cluster:
			return text("cluster name does not match").WithStatus(500)
		}
	}
	return text("ok")
}

func text(s string) *web.Response {
	return web.Text(s).WithHeader("Content-Type", textPlain)
}

// clusterParam mimics Rack's parsing of params[:cluster]: the last occurrence
// wins; a bare key is nil (absent); "cluster[...]" is an array/hash (present,
// never equal to a name, returned as nil value); "cluster=" is "" (present).
func clusterParam(raw string) (value *string, present bool) {
	for _, pair := range strings.Split(raw, "&") {
		k, v, hasEq := strings.Cut(pair, "=")
		key, err := url.QueryUnescape(k)
		if err != nil {
			continue
		}
		switch {
		case key == "cluster":
			if !hasEq {
				value, present = nil, false
				continue
			}
			dec, err := url.QueryUnescape(v)
			if err != nil {
				continue
			}
			value, present = &dec, true
		case strings.HasPrefix(key, "cluster["):
			value, present = nil, true
		}
	}
	return value, present
}
