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

	"golang.org/x/net/html"
)

const preloadID = "data-preloaded"

// preload is the decoded <script id="data-preloaded"> payload: a JSON object
// whose values are JSON documents encoded as strings.
type preload struct {
	keys   []string
	values map[string]string
}

// splitPreload removes the preload script from an HTML document and decodes
// it. The payload is the element's text (current layout) or its
// data-preloaded attribute (older layout). found is false without a script.
func splitPreload(doc []byte) (rest []byte, p preload, found bool, err error) {
	z := html.NewTokenizer(bytes.NewReader(doc))
	off, start := 0, -1
	var payload string
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if z.Err() != io.EOF {
				return doc, p, false, z.Err()
			}
			if start >= 0 {
				return doc, p, true, errors.New("unterminated preload script")
			}
			return doc, p, false, nil
		}
		n := len(z.Raw())
		switch {
		case start < 0 && tt == html.StartTagToken:
			if ok, attr := isPreloadScript(z); ok {
				start, payload = off, attr
			}
		case start >= 0 && tt == html.TextToken:
			if payload == "" {
				payload = string(z.Text())
			}
		case start >= 0 && tt == html.EndTagToken:
			end := off + n
			rest = append(append([]byte{}, doc[:start]...), doc[end:]...)
			p, err = decodePreload(payload)
			return rest, p, true, err
		}
		off += n
	}
}

// isPreloadScript reports whether the current start tag is the preload
// script, with its data-preloaded attribute (empty in the current layout).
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
	refRest, rp, rFound, errA := splitPreload(ref)
	disRest, dp, dFound, errB := splitPreload(dis)
	var diffs []Difference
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
		a, errA := NormalizeJSON([]byte(rv), &sides[0].ids, cfg.IDKeys)
		b, errB := NormalizeJSON([]byte(dv), &sides[1].ids, cfg.IDKeys)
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
	nonceAttrRe  = regexp.MustCompile(`\bnonce="[^"]*"`)
	nonceCSPRe   = regexp.MustCompile(`'nonce-[^']*'`)
	trackViewRe  = regexp.MustCompile(`(<meta name="discourse-track-view-session-id" content=")[^"]*"`)
	volatileHdrs = map[string]bool{"X-Request-Id": true, "X-Runtime": true}
)

func normalizeVolatileBody(b []byte) []byte {
	b = nonceAttrRe.ReplaceAll(b, []byte(`nonce="<nonce>"`))
	return trackViewRe.ReplaceAll(b, []byte(`${1}<session>"`))
}

func normalizeVolatileHeader(name, v string) string {
	if v != "" && volatileHdrs[http.CanonicalHeaderKey(name)] {
		return "<volatile>"
	}
	return nonceCSPRe.ReplaceAllString(v, "'nonce-<nonce>'")
}
