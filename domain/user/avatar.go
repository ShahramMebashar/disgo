// Package user is Discourse's User as the read side needs it.
//
// Derived from Discourse (GPLv2): app/models/user.rb (avatar templates),
// app/models/user_avatar.rb, lib/url_helper.rb.
package user

import (
	"crypto/md5" //nolint:gosec // User.color_index hashes with MD5 (user.rb:1231-1233).
	"encoding/binary"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"app/domain/settings"
)

// SystemUserID is Discourse::SYSTEM_USER_ID.
const SystemUserID = -1

// optimizedImageVersion is OptimizedImage::VERSION.
const optimizedImageVersion = 2

// letterAvatarVersion is LetterAvatar::VERSION. The reference appends the
// ImageMagick version at runtime; only the /letter_avatar fallback (no
// external_system_avatars_url) uses it.
const letterAvatarVersion = "5"

// Avatar is what avatar_template reads from a users row.
type Avatar struct {
	ID               int64
	Username         string
	UploadedAvatarID *int64
}

// Context is what avatar templates read besides the user.
type Context struct {
	Settings *settings.Settings
	// Hostname is Discourse.current_hostname.
	Hostname string
}

// AvatarTemplate is User#avatar_template (user.rb:1239-1248): the system
// user may use the small logo; others their uploaded avatar or the default.
func AvatarTemplate(x Context, u Avatar) string {
	if u.ID == SystemUserID && x.Settings.Bool("use_site_small_logo_as_system_avatar") {
		if logo, ok := x.Settings.UploadURL("logo_small"); ok {
			return logo // Discourse.store.cdn_url without a CDN
		}
	}
	if u.UploadedAvatarID == nil {
		return defaultTemplate(x, u.Username)
	}
	return "/user_avatar/" + x.Hostname + "/" + strings.ToLower(u.Username) + "/{size}/" +
		strconv.FormatInt(*u.UploadedAvatarID, 10) + "_" + strconv.Itoa(optimizedImageVersion) + ".png"
}

// defaultTemplate is User.default_template (user.rb:1179-1186).
func defaultTemplate(x Context, username string) string {
	if avatars := strings.TrimSpace(x.Settings.String("default_avatars")); avatars != "" {
		if urls := strings.Split(avatars, "\n"); len(urls) > 0 {
			return urls[usernameHash(username)%len(urls)]
		}
	}
	return systemAvatarTemplate(x, username)
}

// systemAvatarTemplate is User.system_avatar_template (user.rb:1195-1211).
func systemAvatarTemplate(x Context, username string) string {
	normalized := strings.ToLower(norm.NFC.String(username))
	tpl := x.Settings.String("external_system_avatars_url")
	if tpl == "" {
		return "/letter_avatar/" + normalized + "/{size}/" + letterAvatarVersion + ".png"
	}
	first := ""
	if normalized != "" {
		first = string([]rune(normalized)[:1])
	}
	return strings.NewReplacer("{color}", letterAvatarColor(x.Settings, normalized),
		"{username}", url.PathEscape(username), "{first_letter}", url.PathEscape(first),
		"{hostname}", x.Hostname).Replace(tpl)
}

// letterAvatarColor is User.letter_avatar_color (user.rb:1217-1229).
func letterAvatarColor(s *settings.Settings, username string) string {
	if colors := s.String("restrict_letter_avatar_colors"); colors != "" {
		n := strings.Count(colors, "|") + 1
		i := colorIndex(username, n) * 7
		if i+6 <= len(colors) {
			return colors[i : i+6]
		}
		return ""
	}
	return letterAvatarColors[colorIndex(username, len(letterAvatarColors))]
}

// colorIndex is User.color_index: the first 8 MD5 bytes, big-endian, >> 4.
func colorIndex(username string, length int) int {
	sum := md5.Sum([]byte(username)) //nolint:gosec // see import.
	return int((binary.BigEndian.Uint64(sum[:8]) >> 4) % uint64(length))
}

// usernameHash is User.username_hash (user.rb:1170-1177).
func usernameHash(username string) int {
	var r int64
	for _, cp := range username {
		r = ((r << 5) - r + int64(cp)) & 0xFFFFFFFF
		if r >= 0x80000000 {
			r -= 0x100000000
		}
	}
	if r < 0 {
		r = -r
	}
	return int(r)
}
