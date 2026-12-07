//go:build disgotest

package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The 404 JSON extras (topics#show) carry the not-found page with hostile
// values escaped.
func TestNotFoundExtrasEscapesHostileValues(t *testing.T) {
	c := browser(t)
	seedHostile(t, c)
	r := c.Get("/__test/not-found-extras").AssertStatus(404).AssertHeader("X-Discourse-Route", "topics/show")
	var body struct {
		ErrorType string `json:"error_type"`
		Extras    struct{ Title, HTML string }
	}
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.ErrorType != "not_found" || body.Extras.Title != "Page Not Found" || !strings.Contains(body.Extras.HTML, `<div class="page-not-found">`) {
		t.Fatalf("extras = %+v", body)
	}
	r.Body = body.Extras.HTML
	assertNoBreakout(t, "extras.html", r)
}
