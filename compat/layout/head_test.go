package layout

import (
	"encoding/json"
	"testing"
)

// The sitelinks JSON-LD keeps a title with "</script>" or "<!--" inside its
// <script> element, and the value decodes unchanged.
func TestScriptSafeJSON(t *testing.T) {
	in := `{"name":"x</script><script>alert(1)</script><!--"}`
	got := scriptSafeJSON(in)
	if want := `{"name":"x<\/script><script>alert(1)<\/script>\u003c!--"}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	var a, b map[string]string
	if err := json.Unmarshal([]byte(in), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &b); err != nil {
		t.Fatal(err)
	}
	if a["name"] != b["name"] {
		t.Errorf("value changed: %q vs %q", a["name"], b["name"])
	}
}
