// Derived from Discourse app/controllers/metadata_controller.rb and app/views/metadata/opensearch.xml.erb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package metadata

import (
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
	"app/services"
)

// Opensearch ports MetadataController#opensearch and its view. The route
// only exists with the .xml format (routes.rb:1821).
func Opensearch(r *web.Request) *web.Response {
	s, err := request.Settings(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	base := services.From(r.Context()).BaseURL
	title := esc(s.String("title"))
	favicon := s.Computed("site_favicon_url")
	image := `<Image type="image/png">`
	if strings.HasSuffix(favicon, ".ico") {
		image = `<Image height="16" width="16" type="image/vnd.microsoft.icon">`
	}
	body := `<?xml version="1.0" encoding="UTF-8"?>
<OpenSearchDescription xmlns="http://a9.com/-/spec/opensearch/1.1/">
  <ShortName>` + title + ` Search</ShortName>
  <Description>Search for posts on ` + title + `</Description>
  <Tags>disgo forum</Tags>
    ` + image + esc(request.Absolute(base, favicon)) + `</Image>
  <Url type="application/opensearchdescription+xml" rel="self" template="` + esc(base) + `/opensearch.xml"/>
  <Url type="text/html" template="` + esc(base) + `/search?q={searchTerms}"/>
  <Query role="example" searchTerms="search term"/>
</OpenSearchDescription>
`
	res := web.Text(body).
		WithHeader("Content-Type", "application/xml; charset=utf-8").
		WithHeader("Cache-Control", maxAge60)
	return request.Finish(res, s)
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// esc is ERB::Util.html_escape.
func esc(s string) string { return escaper.Replace(s) }
