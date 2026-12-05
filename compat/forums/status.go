// Derived from Discourse app/controllers/forums_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-05.

// Package forums ports Discourse's ForumsController.
package forums

import (
	"go.laravel.com/web"

	"app/services"
)

const textPlain = "text/plain; charset=utf-8"

// Status ports ForumsController#status (app/controllers/forums_controller.rb:11-21).
func Status(r *web.Request) *web.Response {
	// Ruby's params[:cluster] is truthy for an empty value, so test presence.
	if cluster, ok := r.URL.Query()["cluster"]; ok {
		name := services.From(r.Context()).ClusterName
		switch {
		case name == "":
			return text("cluster name not configured").WithStatus(500)
		case name != cluster[0]:
			return text("cluster name does not match").WithStatus(500)
		}
	}
	return text("ok")
}

func text(s string) *web.Response {
	return web.Text(s).WithHeader("Content-Type", textPlain)
}
