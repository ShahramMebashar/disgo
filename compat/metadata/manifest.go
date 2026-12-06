// Derived from Discourse app/controllers/metadata_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

// Package metadata ports Discourse's MetadataController: the web app manifest
// and the OpenSearch description.
package metadata

import (
	"context"
	"mime"
	"path"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/compat/request"
	"app/domain/colorscheme"
	"app/domain/i18n"
	"app/domain/rbjson"
	"app/domain/settings"
	"app/services"
	store "app/store/site"
	"app/store/uploads"
)

const (
	maxAge60 = "max-age=60, private"
	// shortNameLength is the length title.truncate(12, ...) cuts to.
	shortNameLength = 12
)

// Manifest ports MetadataController#manifest (metadata_controller.rb:11-14).
func Manifest(r *web.Request) *web.Response {
	ctx := r.Context()
	s, err := request.Settings(ctx)
	if err != nil {
		return web.Fail(err)
	}
	m, err := defaultManifest(ctx, s, r.Header.Get("User-Agent"))
	if err != nil {
		return web.Fail(err)
	}
	body, err := rbjson.Encode(m, true) // render json: to_json
	if err != nil {
		return web.Fail(err)
	}
	res := web.Text(string(body)).
		WithHeader("Content-Type", "application/manifest+json; charset=utf-8").
		WithHeader("Cache-Control", maxAge60).
		WithHeader("Vary", request.Vary)
	return request.Finish(res, s)
}

// defaultManifest is MetadataController#default_manifest for an anonymous visitor.
func defaultManifest(ctx context.Context, s *settings.Settings, userAgent string) (rbjson.Object, error) {
	base := services.From(ctx).BaseURL
	locale := s.String("default_locale")
	background, theme, err := schemeColors(ctx, s)
	if err != nil {
		return nil, err
	}
	icons := []rbjson.Object{}
	if logo := s.Computed("site_manifest_icon_url"); logo != "" {
		src := request.Absolute(base, logo)
		kind := mimeType(logo)
		icons = append(icons, icon(src, kind, ""), icon(src, kind, "maskable"))
	}
	m := rbjson.Object{
		{Key: "name", Val: s.String("title")},
		{Key: "short_name", Val: shortName(s)},
		{Key: "description", Val: s.String("site_description")},
		{Key: "display", Val: display(s, userAgent)},
		{Key: "start_url", Val: "/"},
		{Key: "background_color", Val: "#" + background},
		{Key: "theme_color", Val: "#" + theme},
		{Key: "icons", Val: icons},
		{Key: "share_target", Val: shareTarget(s)},
		{Key: "shortcuts", Val: shortcuts(locale)},
	}
	shots, err := screenshots(ctx, s, base)
	if err != nil {
		return nil, err
	}
	if len(shots) > 0 {
		m = append(m, rbjson.Member{Key: "screenshots", Val: shots})
	}
	return m, nil
}

// schemeColors is ColorScheme.hex_for_name("secondary" / "header_background",
// scheme_id): the default theme's color scheme, else the base palette.
func schemeColors(ctx context.Context, s *settings.Settings) (secondary, header string, err error) {
	var scheme *colorscheme.Scheme
	theme, err := store.DefaultTheme(ctx, s.Int("default_theme_id"))
	if err != nil {
		return "", "", err
	}
	if theme != nil {
		if scheme, err = store.ColorScheme(ctx, theme.ColorSchemeID); err != nil {
			return "", "", err
		}
	}
	secondary, _ = colorscheme.HexForName(scheme, "secondary")
	header, _ = colorscheme.HexForName(scheme, "header_background")
	return secondary, header, nil
}

func icon(src, kind, purpose string) rbjson.Object {
	o := rbjson.Object{{Key: "src", Val: src}, {Key: "sizes", Val: "512x512"}, {Key: "type", Val: kind}}
	if purpose != "" {
		o = append(o, rbjson.Member{Key: "purpose", Val: purpose})
	}
	return o
}

// mimeType is MiniMime.lookup_by_filename(name)&.content_type || "image/png".
func mimeType(name string) string {
	if t, _, _ := strings.Cut(mime.TypeByExtension(path.Ext(name)), ";"); t != "" {
		return t
	}
	return "image/png"
}

// shortName is short_title.presence || title.truncate(12, separator: " ",
// omission: "").
func shortName(s *settings.Settings) string {
	if short := s.String("short_title"); strings.TrimSpace(short) != "" {
		return short
	}
	title := []rune(s.String("title"))
	if len(title) <= shortNameLength {
		return string(title)
	}
	stop := shortNameLength
	for i := shortNameLength; i >= 0; i-- { // rindex(" ", 12): the last space at or before the cut
		if title[i] == ' ' {
			stop = i
			break
		}
	}
	return string(title[:stop])
}

// display is "browser" when the user agent matches pwa_display_browser_regex.
func display(s *settings.Settings, userAgent string) string {
	if userAgent != "" {
		if re, err := regexp.Compile("(?m)" + s.String("pwa_display_browser_regex")); err == nil && re.MatchString(userAgent) {
			return "browser"
		}
	}
	return "standalone"
}

var spaceOrDot = regexp.MustCompile(`[\s.]+`)

// shareTarget is the manifest's share_target; the accepted file types come
// from authorized_extensions (share_target_accept).
func shareTarget(s *settings.Settings) rbjson.Object {
	accept := []string{}
	exts := strings.Split(strings.ToLower(spaceOrDot.ReplaceAllString(s.String("authorized_extensions"), "")), "|")
	wildcard := false
	for _, e := range exts {
		switch e {
		case "":
		case "*":
			wildcard = true
		default:
			accept = append(accept, "."+e)
		}
	}
	if wildcard || len(accept) == 0 {
		accept = []string{"*/*"}
	}
	return rbjson.Object{
		{Key: "action", Val: "/share-target"}, {Key: "method", Val: "POST"}, {Key: "enctype", Val: "multipart/form-data"},
		{Key: "params", Val: rbjson.Object{
			{Key: "title", Val: "title"}, {Key: "text", Val: "text"}, {Key: "url", Val: "url"},
			{Key: "files", Val: []rbjson.Object{{{Key: "name", Val: "files"}, {Key: "accept", Val: accept}}}},
		}},
	}
}

// shortcuts are the four app shortcuts, named in the default locale.
func shortcuts(locale string) []rbjson.Object {
	t := func(key, fallback string) string { return i18n.TOr(locale, key, fallback, nil) }
	entry := func(name, short, url string) rbjson.Object {
		return rbjson.Object{{Key: "name", Val: name}, {Key: "short_name", Val: short}, {Key: "url", Val: url}}
	}
	inbox, top := t("js.user.messages.inbox", "Inbox"), t("js.filters.top.title", "Top")
	bookmarks := t("js.user.bookmarks", "Bookmarks")
	return []rbjson.Object{
		entry(t("js.topic.create_long", "Create a new topic"), t("js.topic.create", "New Topic"), "/new-topic"),
		entry(inbox, inbox, "/my/messages"),
		entry(bookmarks, bookmarks, "/my/activity/bookmarks"),
		entry(top, top, "/top"),
	}
}

// screenshots are the manifest_screenshots that are local uploads.
func screenshots(ctx context.Context, s *settings.Settings, base string) ([]rbjson.Object, error) {
	var out []rbjson.Object
	for _, image := range s.List("manifest_screenshots") {
		if !uploaded(image, base) {
			continue
		}
		sha1 := uploads.ExtractSHA1(image)
		if sha1 == "" {
			continue
		}
		u, err := uploads.BySHA1(ctx, sha1)
		if err != nil {
			return nil, err
		}
		if u == nil {
			continue
		}
		out = append(out, rbjson.Object{
			{Key: "src", Val: request.Absolute(base, image)},
			{Key: "sizes", Val: itoa(u.Width) + "x" + itoa(u.Height)},
			{Key: "type", Val: "image/" + u.Extension},
		})
	}
	return out, nil
}

// uploaded is LocalStore#has_been_uploaded?: a relative upload path or one
// under the base URL.
func uploaded(url, base string) bool {
	const prefix = "/uploads/default"
	return strings.HasPrefix(url, prefix) || strings.HasPrefix(url, strings.TrimSuffix(base, "/")+prefix)
}

func itoa(n int) string { return strconv.Itoa(n) }
