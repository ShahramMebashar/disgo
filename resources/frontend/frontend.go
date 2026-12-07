// Package frontend embeds the reference's built frontend vendored by
// cmd/vendorassets (ADR 0008): the Ember manifest and served JS (ember/), the
// public images, fonts and javascripts (public/), the compiled baseline CSS
// (css/), the theme -1 JS (theme/), the SVG sprite (svg-sprite/), the
// highlight.js bundle (highlight-js/), meta.json and mtimes.json (each
// static file's mtime in the reference image).
package frontend

import "embed"

// Files is the vendored tree.
//
//go:embed all:ember all:public all:css all:theme all:svg-sprite all:highlight-js meta.json mtimes.json
var Files embed.FS
