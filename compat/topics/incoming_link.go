// Derived from Discourse app/models/incoming_link.rb (add, referer=, referer_valid), app/models/incoming_domain.rb (to_url) and app/controllers/topics_controller.rb (track_visit_to_topic, defer_add_incoming_link) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"net/url"
	"strconv"
	"strings"

	"app/domain/topicview"
	storetopics "app/store/topics"
)

// addIncomingLink is IncomingLink.add for an anonymous visitor. The
// reference defers it (Scheduler::Defer); Disgo writes it before answering.
func addIncomingLink(h *handler, v *topicView, referer, username string) error {
	ctx := h.r.Context()
	var userID *int64
	if username != "" {
		var err error
		if userID, err = storetopics.UserIDByUsername(ctx, username); err != nil {
			return err
		}
	}
	host, parsed, referer := parseReferer(referer)
	// Hostname has the trusted X-Forwarded-Host applied, as request.host.
	if host == h.r.Hostname() || (userID == nil && referer == "") {
		return nil
	}
	postNumber := 1
	if hi := v.highest(); hi > 0 {
		postNumber = topicview.CurrentPostNumber(v.postNumber, hi)
	}
	l := storetopics.IncomingLink{TopicID: v.topic.ID, PostNumber: postNumber, UserID: userID, IP: h.r.IP()}
	if parsed != nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != "" {
		l.Scheme, l.Host, l.Path = parsed.Scheme, parsed.Hostname(), parsed.EscapedPath()
		l.Port = defaultPort(parsed)
	}
	return storetopics.AddIncomingLink(ctx, l, refererURL)
}

// refererURL is IncomingLink#referer: IncomingDomain#to_url and the path.
func refererURL(name string, https bool, port int, path string) string {
	u := "http"
	if https {
		u += "s"
	}
	u += "://" + name
	if (https && port != 443) || (!https && port != 80) {
		u += ":" + strconv.Itoa(port)
	}
	return u + path
}

// parseReferer is IncomingLink.add's URI.parse of the referer: its host,
// and the referer cut to 1000 characters; "" for a blank or unparsable one.
func parseReferer(referer string) (host string, parsed *url.URL, kept string) {
	if strings.TrimSpace(referer) == "" {
		return "", nil, ""
	}
	u, err := url.Parse(referer)
	if err != nil || !rfc3986(referer) {
		return "", nil, ""
	}
	kept = truncateChars(referer, 1000)
	if u2, err := url.Parse(kept); err == nil {
		return u.Hostname(), u2, kept
	}
	return u.Hostname(), u, kept
}

// rfc3986 is whether URI.parse (Ruby's RFC 3986 parser) accepts the
// characters of s: unreserved and reserved characters and well-formed
// percent escapes only. Anything else (non-ASCII, spaces) raises
// URI::InvalidURIError, which IncomingLink.add rescues by writing nothing.
func rfc3986(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("-._~:/?#[]@!$&'()*+,;=", c) >= 0:
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			i += 2
		default:
			return false
		}
	}
	return true
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

// defaultPort is URI#port: the explicit port, else the scheme's.
func defaultPort(u *url.URL) int {
	if p, err := strconv.Atoi(u.Port()); err == nil {
		return p
	}
	if u.Scheme == "https" {
		return 443
	}
	return 80
}

// truncateChars is String#[0..n-1].
func truncateChars(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
