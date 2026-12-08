package harness

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNegativeControlThatMatchesFails(t *testing.T) {
	r := judge(Case{ID: "x", Expect: "mismatch"}, nil)
	if r.Pass {
		t.Fatal("a matching negative control must fail")
	}
}

func TestJudge(t *testing.T) {
	d := []Difference{{Path: "status"}}
	if !judge(Case{}, nil).Pass || judge(Case{}, d).Pass {
		t.Fatal("match default wrong")
	}
	if !judge(Case{Expect: "mismatch"}, d).Pass {
		t.Fatal("mismatch with diffs must pass")
	}
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadCorpusRejectsDuplicateIDsAndMissingUnits(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "a", "1.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	write(t, filepath.Join(d, "b", "2.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	if _, err := LoadCorpus(d); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("want duplicate error, got %v", err)
	}
	d2 := t.TempDir()
	write(t, filepath.Join(d2, "a", "1.yaml"), "id: c1\nrequest: {method: GET, path: /}\n")
	if _, err := LoadCorpus(d2); err == nil || !strings.Contains(err.Error(), "units") {
		t.Fatalf("want units error, got %v", err)
	}
	d3 := t.TempDir()
	write(t, filepath.Join(d3, "a", "1.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\ncompare: {status: true}\n")
	cs, err := LoadCorpus(d3)
	if err != nil || len(cs) != 1 || cs[0].Expect != "match" || !cs[0].Compare.Status {
		t.Fatalf("%+v %v", cs, err)
	}
}

func TestLoadCorpusRejectsBadOrVacuousCompare(t *testing.T) {
	for name, cmp := range map[string]string{
		"vacuous":  "compare: {}\n",
		"dbfalse":  "compare: {db: false}\n",
		"none":     "compare: {body: none}\n",
		"badbody":  "compare: {status: true, body: JSON}\n",
		"nocmpkey": "",
	} {
		d := t.TempDir()
		write(t, filepath.Join(d, "a", "1.yaml"), "id: c1\nunits: [u]\nrequest: {method: GET, path: /}\n"+cmp)
		if _, err := LoadCorpus(d); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestHTMLBodyMode(t *testing.T) {
	c := Case{Compare: Compare{Body: "html"}}
	mk := func(a, b string) []*side {
		return []*side{{resp: &response{body: []byte(a)}}, {resp: &response{body: []byte(b)}}}
	}
	if d := responseDiffs(Config{}, c, mk(`<a href="x" class="b a">t</a>`, `<a class="a b" href="x">t</a>`)); len(d) != 0 {
		t.Fatalf("unexpected diffs: %+v", d)
	}
	d := responseDiffs(Config{}, c, mk(`<p>hello</p>`, `<p>hullo</p>`))
	if len(d) != 1 || d[0].Path != "body.p[0]#text" {
		t.Fatalf("diffs: %+v", d)
	}
}

func TestLoadCorpusParsesSettingsOverlayInOrder(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "a", "1.yaml"), "id: c1\nunits: [u]\nsettings: {title: Forum, login_required: true, max_tags_in_filter_list: 7}\nrequest: {path: /}\ncompare: {status: true}\n")
	cs, err := LoadCorpus(d)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(cs[0].Settings)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"title":"Forum","login_required":true,"max_tags_in_filter_list":7}`; string(b) != want {
		t.Fatalf("settings %s, want %s (file order)", b, want)
	}
}

func TestSettingsHookAppliesOverlayPerSide(t *testing.T) {
	ctx := t.Context()
	if err := settingsHook(ctx, Config{}, "ref", nil); err != nil {
		t.Fatalf("no settings needs no hook: %v", err)
	}
	if err := settingsHook(ctx, Config{}, "ref", Settings{{"a", 1}}); err == nil {
		t.Fatal("settings without a hook must fail")
	}
	var got []string
	cfg := Config{Settings: func(_ context.Context, side string, v Settings) error {
		got = append(got, side+":"+v[0].Value.(string))
		return nil
	}}
	for _, side := range []string{"ref", "disgo"} {
		if err := settingsHook(ctx, cfg, side, Settings{{"login_required", "t"}}); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(got, ",") != "ref:t,disgo:t" {
		t.Fatalf("hook calls %v", got)
	}
}

func TestWarmReferenceFetchesEachPathAsABrowser(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path+" "+r.UserAgent())
	}))
	defer srv.Close()
	if err := warmReference(context.Background(), srv.Client(), srv.URL, []string{"/", "/latest"}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "/ "+browserUA || got[1] != "/latest "+browserUA {
		t.Fatalf("requests %q", got)
	}
}

func TestLoadCorpusParsesWarmPaths(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.yaml"), "id: a\nunits: [u]\nfixture: basic\nwarm_ref: [/]\nrequest: {path: /x}\ncompare: {status: true}\n")
	cases, err := LoadCorpus(dir)
	if err != nil || len(cases[0].WarmRef) != 1 || cases[0].WarmRef[0] != "/" {
		t.Fatalf("%+v %v", cases, err)
	}
	write(t, filepath.Join(dir, "a.yaml"), "id: a\nunits: [u]\nfixture: basic\nwarm_ref: [x]\nrequest: {path: /x}\ncompare: {status: true}\n")
	if _, err := LoadCorpus(dir); err == nil {
		t.Fatal("want error for a warm path without a leading slash")
	}
}

func TestSendCaseSendsBeforeRequestsFirst(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.RequestURI())
		_, _ = w.Write([]byte(r.URL.Path))
	}))
	defer srv.Close()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.yaml"), "id: a\nunits: [u]\nbefore: [{path: /x}, {path: '/y?q=1'}]\nrequest: {path: /z}\ncompare: {status: true}\n")
	cases, err := LoadCorpus(dir)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := sendCase(context.Background(), srv.Client(), srv.URL, cases[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "GET /x,GET /y?q=1,GET /z" || string(resp.body) != "/z" {
		t.Fatalf("requests %q, body %q", got, resp.body)
	}
}

func statusSides(ref, dis int) []*side {
	return []*side{
		{name: "ref", resp: &response{ref, http.Header{}, nil}},
		{name: "disgo", resp: &response{dis, http.Header{}, nil}},
	}
}

// A match case that compares no body passes vacuously when both sides fail
// alike, so it must declare the reference status it expects, unless the
// reference answers 2xx or 3xx.
func TestStatusOnlyCaseNeedsRefStatusForAnError(t *testing.T) {
	c := Case{ID: "s", Expect: "match", Compare: Compare{Status: true, Headers: []string{"X-Foo"}}}
	if d := responseDiffs(Config{}, c, statusSides(404, 404)); len(d) != 1 || d[0].Path != "ref_status" {
		t.Fatalf("undeclared 404 = %+v", d)
	}
	if d := responseDiffs(Config{}, c, statusSides(302, 302)); len(d) != 0 {
		t.Fatalf("a 3xx reference needs no declaration: %+v", d)
	}
	c.RefStatus = 404
	if d := responseDiffs(Config{}, c, statusSides(404, 404)); len(d) != 0 {
		t.Fatalf("declared 404 = %+v", d)
	}
	c = Case{ID: "b", Expect: "match", Compare: Compare{Status: true, Body: "text"}}
	if d := responseDiffs(Config{}, c, statusSides(404, 404)); len(d) != 0 {
		t.Fatalf("a body comparison is not vacuous: %+v", d)
	}
}

// A negative control's expected difference must be the one it was written
// for: a status pin that does not hold fails the case whatever it expects,
// so an error page on either side cannot pass as the expected mismatch.
func TestStatusPinsFailAMismatchCase(t *testing.T) {
	c := Case{ID: "n", Expect: "mismatch", RefStatus: 200, DisgoStatus: 200, Compare: Compare{Status: true, Body: "json"}}
	diff := []Difference{{Path: "body.x"}}
	if r := judgeResponse(c, diff, statusSides(200, 200)); !r.Pass {
		t.Fatalf("value difference with both pins held must pass: %+v", r)
	}
	for _, s := range [][2]int{{200, 500}, {404, 200}} {
		r := judgeResponse(c, append(diff, Difference{Path: "status"}), statusSides(s[0], s[1]))
		if r.Pass {
			t.Fatalf("statuses %v must fail the pinned negative control: %+v", s, r)
		}
	}
	m := Case{ID: "m", RefStatus: 404, Compare: Compare{Status: true}}
	if r := judgeResponse(m, nil, statusSides(200, 200)); r.Pass || len(r.Differences) != 1 || r.Differences[0].Path != "ref_status" {
		t.Fatalf("a match case's ref_status pin: %+v", r)
	}
}

func TestJudgeRecordsStatuses(t *testing.T) {
	r := judgeResponse(Case{ID: "x"}, nil, statusSides(404, 200))
	if r.RefStatus != 404 || r.DisgoStatus != 200 {
		t.Fatalf("%+v", r)
	}
}

func TestCorpusSHA256CoversNamesAndContents(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "a/x.yaml"), "id: x\n")
	first, err := CorpusSHA256(d)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(d, "a/x.yaml"), "id: y\n")
	second, _ := CorpusSHA256(d)
	if err := os.Rename(filepath.Join(d, "a/x.yaml"), filepath.Join(d, "a/z.yaml")); err != nil {
		t.Fatal(err)
	}
	third, _ := CorpusSHA256(d)
	if first == second || second == third {
		t.Fatalf("hash ignores contents or names: %s %s %s", first, second, third)
	}
}
