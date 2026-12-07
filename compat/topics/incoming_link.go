// Derived from Discourse app/models/incoming_link.rb (add, referer=, referer_valid), app/models/incoming_domain.rb (to_url) and app/controllers/topics_controller.rb (track_visit_to_topic, defer_add_incoming_link) (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-07.

package topics

import (
	"net"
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
	if host == requestHost(h) || (userID == nil && referer == "") {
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
	if err != nil {
		return "", nil, ""
	}
	kept = truncateChars(referer, 1000)
	if u2, err := url.Parse(kept); err == nil {
		return u.Hostname(), u2, kept
	}
	return u.Hostname(), u, kept
}

// requestHost is request.host.
func requestHost(h *handler) string {
	host := h.r.Host
	if hn, _, err := net.SplitHostPort(host); err == nil {
		return hn
	}
	return host
}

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
