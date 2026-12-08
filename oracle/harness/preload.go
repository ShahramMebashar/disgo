package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const preloadID = "data-preloaded"

// preload is the decoded <script id="data-preloaded"> payload: a JSON object
// whose values are JSON documents encoded as strings.
type preload struct {
	keys   []string
	values map[string]string
}

// preloadPlaceholder replaces the preload script's text in the document that
// htmlnorm compares, so the element itself (tag, type, id, any other
// attribute) is still diffed.
const preloadPlaceholder = "<preload>"

// splitPreload decodes the preload script's text, the only part the client
// reads (frontend/discourse/app/lib/preload-store.js:61-66), and returns the
// document with that text replaced by preloadPlaceholder, plus the script's
// data-preloaded attribute (empty in the current layout). found is false
// without a script.
func splitPreload(doc []byte) (rest []byte, p preload, attr string, found bool, err error) {
	z := html.NewTokenizer(bytes.NewReader(doc))
	off, textStart := 0, -1
	var text string
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if z.Err() != io.EOF {
				return doc, p, "", false, z.Err()
			}
			if textStart >= 0 {
				return doc, p, attr, true, errors.New("unterminated preload script")
			}
			return doc, p, "", false, nil
		}
		n := len(z.Raw())
		switch {
		case textStart < 0 && tt == html.StartTagToken:
			if ok, a := isPreloadScript(z); ok {
				textStart, attr = off+n, a
			}
		case textStart >= 0 && tt == html.TextToken:
			text += string(z.Text())
		case textStart >= 0 && tt == html.EndTagToken:
			rest = append(append(append([]byte{}, doc[:textStart]...), preloadPlaceholder...), doc[off:]...)
			p, err = decodePreload(text)
			return rest, p, attr, true, err
		}
		off += n
	}
}

// isPreloadScript reports whether the current start tag is the preload
// script, with its data-preloaded attribute.
func isPreloadScript(z *html.Tokenizer) (bool, string) {
	name, hasAttr := z.TagName()
	if string(name) != "script" || !hasAttr {
		return false, ""
	}
	attrs := map[string]string{}
	for more := true; more; {
		var k, v []byte
		k, v, more = z.TagAttr()
		attrs[string(k)] = string(v)
	}
	return attrs["id"] == preloadID, attrs[preloadID]
}

func decodePreload(s string) (preload, error) {
	p := preload{values: map[string]string{}}
	dec := json.NewDecoder(strings.NewReader(s))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return p, fmt.Errorf("preload is not a JSON object")
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return p, err
		}
		k, _ := t.(string)
		var v string
		if err := dec.Decode(&v); err != nil {
			return p, fmt.Errorf("preload %q: value is not a JSON string: %w", k, err)
		}
		if _, dup := p.values[k]; !dup {
			p.keys = append(p.keys, k)
		}
		p.values[k] = v
	}
	if _, err := dec.Token(); err != nil {
		return p, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return p, errors.New("trailing data after preload object")
	}
	return p, nil
}

// htmlPreloadDiffs compares the preload keys as JSON (paths
// "preload:<key>.$…"), their order, then the rest of the documents.
func htmlPreloadDiffs(cfg Config, sides []*side, ref, dis []byte) []Difference {
	refRest, rp, rAttr, rFound, errA := splitPreload(ref)
	disRest, dp, dAttr, dFound, errB := splitPreload(dis)
	var diffs []Difference
	// The client ignores the attribute; a payload there means it boots empty.
	if rAttr != "" || dAttr != "" {
		diffs = append(diffs, Difference{"preload:attribute", rAttr, dAttr})
	}
	switch {
	case errA != nil || errB != nil:
		diffs = append(diffs, Difference{"preload", errText(errA), errText(errB)})
	case rFound != dFound:
		diffs = append(diffs, Difference{"preload", presence(rFound), presence(dFound)})
	case rFound:
		diffs = append(diffs, diffPreloads(cfg, sides, rp, dp)...)
	}
	return append(diffs, htmlDiffs(refRest, disRest)...)
}

func diffPreloads(cfg Config, sides []*side, rp, dp preload) []Difference {
	var diffs []Difference
	if a, b := strings.Join(rp.keys, ","), strings.Join(dp.keys, ","); a != b {
		diffs = append(diffs, Difference{"preload:order", a, b})
	}
	keys := append([]string{}, rp.keys...)
	for _, k := range dp.keys {
		if _, ok := rp.values[k]; !ok {
			keys = append(keys, k)
		}
	}
	for _, k := range keys {
		path := "preload:" + k
		rv, rok := rp.values[k]
		dv, dok := dp.values[k]
		if !rok || !dok {
			diffs = append(diffs, Difference{path, orAbsent(rv, rok), orAbsent(dv, dok)})
			continue
		}
		a, errA := NormalizeJSON([]byte(rv), &sides[0].ids, cfg.IDKeys, cfg.VolatileJSON)
		b, errB := NormalizeJSON([]byte(dv), &sides[1].ids, cfg.IDKeys, cfg.VolatileJSON)
		if errA != nil || errB != nil {
			diffs = append(diffs, Difference{path, errOrOK(errA, []byte(rv)), errOrOK(errB, []byte(dv))})
			continue
		}
		diffs = append(diffs, prefixDiffs(path+".$", DiffValues(a, b))...)
	}
	return diffs
}

func errText(err error) string {
	if err != nil {
		return "<invalid preload: " + err.Error() + ">"
	}
	return "<ok>"
}

func presence(found bool) string {
	if found {
		return "<present>"
	}
	return absent
}

func orAbsent(v string, ok bool) string {
	if !ok {
		return absent
	}
	return v
}

// Per-request values both apps randomize (research §3).
var (
	// Nonces are SecureRandom.alphanumeric(25); anything else (an
	// unreplaced placeholder) stays in the body and is compared.
	nonceAttrRe = regexp.MustCompile(`(\s)nonce="[A-Za-z0-9]{25}"`)
	nonceCSPRe  = regexp.MustCompile(`'nonce-[A-Za-z0-9]{25}'`)
	// A page embedded in a JSON string (extras.html) escapes its quotes.
	nonceJSONRe = regexp.MustCompile(`(\s)nonce=\\"[A-Za-z0-9]{25}\\"`)
	// placeholderRe is a placeholder the Injector should have replaced
	// (CSP nonce, track-view session id).
	placeholderRe = regexp.MustCompile(`\[\[[a-z_]+_placeholder_[0-9a-f]*\]\]`)
	// The track-view session id is SecureRandom.alphanumeric(32)
	// (TrackViewSessionIdInjector, RequestTracker::MAX_SESSION_ID_LENGTH).
	trackViewRe = regexp.MustCompile(`(<meta name="discourse-track-view-session-id" content=")[A-Za-z0-9]{32}"`)
	// The reference's exceptions app (a routing error's 404 page) never
	// reaches TrackViewSessionIdInjector, so its meta keeps the raw
	// placeholder (application_helper.rb:77, SecureRandom.hex); Disgo
	// sends a real id there by design (M1 follow-ups, routing errors).
	// Only that exact form counts as a session id; a placeholder in
	// Disgo's body still fails placeholderLeaks.
	trackViewPlaceholderRe = regexp.MustCompile(`(<meta name="discourse-track-view-session-id" content=")\[\[track_view_session_id_placeholder_[0-9a-f]{32}\]\]"`)
	csrfRe                 = regexp.MustCompile(`("csrf":")([^"]*)"`)
	// The layout links the locale bundles by content digest. Disgo's main
	// bundle is the reference's rebranded (ADR 0007), so its digest differs
	// by design; the other bundles' digests match and stay compared.
	localeDigestRe = regexp.MustCompile(`(/extra-locales/)[0-9a-f]{40}(/[A-Za-z_]+/main\.js)`)
	sessionRe      = regexp.MustCompile(`(^|[\s,])(_forum_session=)[^;,\s]*`)
	volatileHdrs   = map[string]bool{"X-Request-Id": true, "X-Runtime": true}
)

func normalizeVolatileBody(b []byte) []byte {
	b = nonceAttrRe.ReplaceAll(b, []byte(`${1}nonce="<nonce>"`))
	b = nonceJSONRe.ReplaceAll(b, []byte(`${1}nonce=\"<nonce>\"`))
	b = trackViewRe.ReplaceAll(b, []byte(`${1}<session>"`))
	b = trackViewPlaceholderRe.ReplaceAll(b, []byte(`${1}<session>"`))
	b = localeDigestRe.ReplaceAll(b, []byte(`${1}<digest>${2}`))
	// The CSRF token is random; only its length is compared.
	return csrfRe.ReplaceAllFunc(b, func(m []byte) []byte {
		g := csrfRe.FindSubmatch(m)
		return []byte(fmt.Sprintf(`%s<csrf %d>"`, g[1], len(g[2])))
	})
}

// httpDateFormat is "<http-date>" for an HTTP date (http.TimeFormat), else v.
func httpDateFormat(v string) string {
	if _, err := time.Parse(http.TimeFormat, v); err == nil {
		return "<http-date>"
	}
	return v
}

func normalizeVolatileHeader(name, v string) string {
	if v != "" && volatileHdrs[http.CanonicalHeaderKey(name)] {
		return "<volatile>"
	}
	v = sessionRe.ReplaceAllString(v, "${1}${2}<session>")
	return nonceCSPRe.ReplaceAllString(v, "'nonce-<nonce>'")
}

// placeholderLeaks reports any unreplaced placeholder in Disgo's body or
// headers: whatever the reference sends, Disgo must never ship one.
func placeholderLeaks(body []byte, headers http.Header) []Difference {
	var out []Difference
	if m := placeholderRe.Find(body); m != nil {
		out = append(out, Difference{"leak:body", absent, string(m)})
	}
	for name, vals := range headers {
		for _, v := range vals {
			if m := placeholderRe.FindString(v); m != "" {
				out = append(out, Difference{"leak:header:" + name, absent, m})
			}
		}
	}
	return out
}
