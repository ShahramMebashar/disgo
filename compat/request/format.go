// Derived from Discourse app/controllers/application_controller.rb (check_xhr, rescue_discourse_actions) and the Rails ActionDispatch::Http::MimeNegotiation it relies on (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-08.

package request

import (
	"path"
	"regexp"
	"strings"

	"go.laravel.com/web"
)

// browserLikeAccept is BROWSER_LIKE_ACCEPTS: an Accept header listing */*
// among other types is a browser's, and Rails then ignores it.
var browserLikeAccept = regexp.MustCompile(`,\s*\*/\*|\*/\*\s*,`)

// JSONFormat is request.format.json?: a .json extension, else the first
// type of a non-browser Accept header. Without either Rails picks HTML.
func JSONFormat(r *web.Request) bool {
	if ext := path.Ext(r.URL.Path); ext != "" {
		return ext == ".json"
	}
	return AcceptsJSON(r)
}

// AcceptsJSON is request.format.json? from the Accept header alone, as the
// exceptions app sees a routing error (its path is /404).
func AcceptsJSON(r *web.Request) bool {
	accept := r.Header.Get("Accept")
	if accept == "" || browserLikeAccept.MatchString(accept) {
		return false
	}
	first, _, _ := strings.Cut(accept, ",")
	first, _, _ = strings.Cut(first, ";")
	switch strings.TrimSpace(first) {
	case "application/json", "text/x-json", "application/jsonrequest":
		return true
	}
	return false
}

// XHR is request.xhr?: X-Requested-With names XMLHttpRequest.
func XHR(r *web.Request) bool {
	return strings.Contains(strings.ToLower(r.Header.Get("X-Requested-With")), "xmlhttprequest")
}

// FormatJSON is request.format.json? as Rails resolves it: the extension,
// else the Accept header's first type, which an XHR request is trusted
// with even when it looks like a browser's (valid_accept_header).
func FormatJSON(r *web.Request) bool {
	if ext := path.Ext(r.URL.Path); ext != "" {
		return ext == ".json"
	}
	accept := r.Header.Get("Accept")
	if !XHR(r) || accept == "" {
		return AcceptsJSON(r)
	}
	first, _, _ := strings.Cut(accept, ",")
	first, _, _ = strings.Cut(first, ";")
	switch strings.TrimSpace(first) {
	case "application/json", "text/x-json", "application/jsonrequest":
		return true
	}
	return false
}
