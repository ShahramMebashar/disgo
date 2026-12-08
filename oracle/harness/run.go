package harness

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"app/oracle/htmlnorm"
)

// Config holds the endpoints and settings for a harness run.
type Config struct {
	RefURL, DisgoURL, AdminPG string
	Volatile                  map[string][]string
	// VolatileJSON are JSON keys whose values differ per run (volatile.yaml
	// json_keys); see VolatileValue.
	VolatileJSON []string
	IDKeys       map[string]string
	// Migrations lists the framework migration names every template must have run.
	Migrations []string
	// Drain, when non-nil, is called for each side ("ref", "disgo") after the
	// request and before the after-snapshot, so queued jobs are flushed (spec
	// section 9). The reference drains itself (Jobs.run_immediately!) and Disgo
	// uses QUEUE_CONNECTION=sync for now; nil is a no-op.
	Drain func(ctx context.Context, side string) error
	// Reset, when non-nil, is called for each side right after its database is
	// reset and before the request, so per-process state (caches) starts clean.
	Reset func(ctx context.Context, side string) error
	// Settings, when non-nil, applies a case's site setting overrides to one
	// side after its reset hook. A case with settings needs it.
	Settings func(ctx context.Context, side string, values Settings) error
	// Rebrand is applied to reference bodies and header values before diffing.
	Rebrand Rebrand
}

// Result is the verdict for one case.
type Result struct {
	Case        string       `json:"case"`
	Units       []string     `json:"units"`
	Expect      string       `json:"expect"`
	Pass        bool         `json:"pass"`
	RefStatus   int          `json:"ref_status"`
	DisgoStatus int          `json:"disgo_status"`
	Differences []Difference `json:"differences"`
}

const (
	refDB = "disgo_ref"
	appDB = "disgo_app"
)

// judgeResponse is judge with the two sides' statuses recorded and the
// case's status pins enforced whatever it expects.
func judgeResponse(c Case, diffs []Difference, sides []*side) Result {
	pins := statusPinDiffs(c, sides[0].resp.status, sides[1].resp.status)
	r := judge(c, append(diffs, pins...))
	if len(pins) > 0 {
		r.Pass = false
	}
	r.RefStatus, r.DisgoStatus = sides[0].resp.status, sides[1].resp.status
	return r
}

// statusPinDiffs are the case's ref_status and disgo_status that the
// responses do not hold.
func statusPinDiffs(c Case, ref, disgo int) []Difference {
	var d []Difference
	if c.RefStatus != 0 && ref != c.RefStatus {
		d = append(d, Difference{"ref_status", fmt.Sprint(c.RefStatus), fmt.Sprintf("reference answered %d", ref)})
	}
	if c.DisgoStatus != 0 && disgo != c.DisgoStatus {
		d = append(d, Difference{"disgo_status", fmt.Sprint(c.DisgoStatus), fmt.Sprintf("Disgo answered %d", disgo)})
	}
	return d
}

// judge turns differences into a pass/fail verdict honoring Expect.
func judge(c Case, diffs []Difference) Result {
	r := Result{Case: c.ID, Units: c.Units, Expect: c.Expect, Differences: diffs}
	if r.Expect == "" {
		r.Expect = "match"
	}
	if r.Expect == "mismatch" {
		r.Pass = len(diffs) > 0
	} else {
		r.Pass = len(diffs) == 0
	}
	if r.Differences == nil {
		r.Differences = []Difference{}
	}
	return r
}

func resetDB(ctx context.Context, admin *pgx.Conn, db, template string) error {
	q := quoteIdent(db)
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+q+" WITH (FORCE)"); err != nil {
		return err
	}
	_, err := admin.Exec(ctx, "CREATE DATABASE "+q+" TEMPLATE "+quoteIdent(template))
	return err
}

type response struct {
	status  int
	headers http.Header
	body    []byte
}

func send(ctx context.Context, client *http.Client, base string, r Request) (*response, error) {
	var body io.Reader
	if r.Body != "" {
		body = strings.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, strings.TrimRight(base, "/")+r.Path, body)
	if err != nil {
		return nil, err
	}
	for k, v := range r.Headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return &response{resp.StatusCode, resp.Header, b}, nil
}

// sendCase sends the case's before requests, then its request, whose
// response it returns.
func sendCase(ctx context.Context, client *http.Client, base string, c Case) (*response, error) {
	for i, b := range c.Before {
		if _, err := send(ctx, client, base, b); err != nil {
			return nil, fmt.Errorf("before request %d: %w", i+1, err)
		}
	}
	return send(ctx, client, base, c.Request)
}

type side struct {
	name   string
	db     string
	url    string
	conn   *pgx.Conn
	before dbSnap
	after  dbSnap
	ids    IDMap
	resp   *response
}

// Run replays each case against both apps with freshly reset databases.
func Run(ctx context.Context, cfg Config, cases []Case) ([]Result, error) {
	admin, err := pgx.Connect(ctx, cfg.AdminPG)
	if err != nil {
		return nil, fmt.Errorf("admin pg: %w", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	client := &http.Client{
		Timeout:       60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	checked := map[string]bool{}
	for _, c := range cases {
		tpl, err := TemplateFor(c.Fixture)
		if err != nil {
			return nil, fmt.Errorf("case %s: %w", c.ID, err)
		}
		if checked[tpl] {
			continue
		}
		checked[tpl] = true
		if err := CheckTemplateCurrent(ctx, cfg.AdminPG, tpl, cfg.Migrations); err != nil {
			return nil, err
		}
	}
	var results []Result
	for _, c := range cases {
		diffs, sides, err := runCase(ctx, cfg, admin, client, c)
		if err != nil {
			return results, fmt.Errorf("case %s: %w", c.ID, err)
		}
		results = append(results, judgeResponse(c, diffs, sides))
	}
	return results, nil
}

func resetHook(ctx context.Context, cfg Config, side string) error {
	if cfg.Reset == nil {
		return nil
	}
	if err := cfg.Reset(ctx, side); err != nil {
		return fmt.Errorf("reset hook %s: %w", side, err)
	}
	return nil
}

func settingsHook(ctx context.Context, cfg Config, side string, values Settings) error {
	if len(values) == 0 {
		return nil
	}
	if cfg.Settings == nil {
		return fmt.Errorf("case has settings but the harness has no settings hook")
	}
	if err := cfg.Settings(ctx, side, values); err != nil {
		return fmt.Errorf("settings hook %s: %w", side, err)
	}
	return nil
}

func drainSides(ctx context.Context, cfg Config, sides []*side) error {
	if cfg.Drain == nil {
		return nil
	}
	for _, s := range sides {
		if err := cfg.Drain(ctx, s.name); err != nil {
			return fmt.Errorf("drain %s: %w", s.name, err)
		}
	}
	return nil
}

func runCase(ctx context.Context, cfg Config, admin *pgx.Conn, client *http.Client, c Case) ([]Difference, []*side, error) {
	tpl, err := TemplateFor(c.Fixture)
	if err != nil {
		return nil, nil, err
	}
	sides := []*side{
		{name: "ref", db: refDB, url: cfg.RefURL},
		{name: "disgo", db: appDB, url: cfg.DisgoURL},
	}
	if err := prepareSides(ctx, cfg, admin, client, c, tpl, sides); err != nil {
		return nil, nil, err
	}
	if c.Compare.DB {
		defer func() {
			for _, s := range sides {
				if s.conn != nil {
					_ = s.conn.Close(ctx)
				}
			}
		}()
		if err := snapshotBefore(ctx, cfg, sides); err != nil {
			return nil, nil, err
		}
	}
	for _, s := range sides {
		resp, err := sendCase(ctx, client, s.url, c)
		if err != nil {
			return nil, nil, fmt.Errorf("%s request: %w", s.name, err)
		}
		s.resp = resp
	}
	if err := drainSides(ctx, cfg, sides); err != nil {
		return nil, nil, err
	}
	var diffs []Difference
	if c.Compare.DB {
		d, err := dbDiffs(ctx, cfg, sides)
		if err != nil {
			return nil, nil, err
		}
		diffs = append(diffs, d...)
	}
	return append(diffs, responseDiffs(cfg, c, sides)...), sides, nil
}

// prepareSides resets each side's database and hooks, applies the case's
// settings, then warms the reference.
func prepareSides(ctx context.Context, cfg Config, admin *pgx.Conn, client *http.Client, c Case, tpl string, sides []*side) error {
	for _, s := range sides {
		if err := resetDB(ctx, admin, s.db, tpl); err != nil {
			return fmt.Errorf("reset %s: %w", s.db, err)
		}
		if err := resetHook(ctx, cfg, s.name); err != nil {
			return err
		}
		if err := settingsHook(ctx, cfg, s.name, c.Settings); err != nil {
			return err
		}
	}
	return warmReference(ctx, client, cfg.RefURL, c.WarmRef)
}

// snapshotBefore connects to each side's database and records its pre-request state.
func snapshotBefore(ctx context.Context, cfg Config, sides []*side) error {
	for _, s := range sides {
		u, err := dbURL(cfg.AdminPG, s.db)
		if err != nil {
			return err
		}
		if s.conn, err = pgx.Connect(ctx, u); err != nil {
			return err
		}
		if s.before, err = snapshot(ctx, s.conn, cfg.Volatile); err != nil {
			return err
		}
	}
	return nil
}

// dbDiffs snapshots each database after the request and diffs the normalized changes per table.
func dbDiffs(ctx context.Context, cfg Config, sides []*side) ([]Difference, error) {
	changes := map[string]any{}
	for _, s := range sides {
		var err error
		if s.after, err = snapshot(ctx, s.conn, cfg.Volatile); err != nil {
			return nil, err
		}
		for t, ids := range newIDs(s.before, s.after) {
			s.ids.Learn(t, ids)
		}
		changes[s.name] = normalizeChanges(changeSet(s.before, s.after), &s.ids, cfg.IDKeys)
	}
	refC, _ := changes["ref"].(map[string]any)
	disC, _ := changes["disgo"].(map[string]any)
	tables := map[string]bool{}
	for t := range refC {
		tables[t] = true
	}
	for t := range disC {
		tables[t] = true
	}
	names := make([]string, 0, len(tables))
	for t := range tables {
		names = append(names, t)
	}
	sort.Strings(names)
	var diffs []Difference
	for _, t := range names {
		diffs = append(diffs, prefixDiffs("db:"+t, DiffValues(valueOrEmpty(refC[t]), valueOrEmpty(disC[t])))...)
	}
	return diffs, nil
}

// responseDiffs compares status, headers and body of the two responses. The
// rebrand map applies to the reference only; volatile normalizers to both.
func responseDiffs(cfg Config, c Case, sides []*side) []Difference {
	var diffs []Difference
	ref, dis := sides[0].resp, sides[1].resp
	diffs = append(diffs, placeholderLeaks(dis.body, dis.headers)...)
	if c.Compare.Status && ref.status != dis.status {
		diffs = append(diffs, Difference{"status", fmt.Sprint(ref.status), fmt.Sprint(dis.status)})
	}
	diffs = append(diffs, refStatusDiffs(c, ref.status)...)
	for _, h := range c.Compare.Headers {
		a := normalizeVolatileHeader(h, cfg.Rebrand.ApplyString(strings.Join(ref.headers.Values(h), ", ")))
		b := normalizeVolatileHeader(h, strings.Join(dis.headers.Values(h), ", "))
		if slices.ContainsFunc(c.Compare.VolatileHeaders, func(v string) bool { return strings.EqualFold(v, h) }) {
			a, b = httpDateFormat(a), httpDateFormat(b)
		}
		if a != b {
			diffs = append(diffs, Difference{"header:" + h, a, b})
		}
	}
	scope := ""
	if c.Compare.Body == "js" {
		scope = ScopeLocales
	}
	refBody := normalizeVolatileBody(cfg.Rebrand.ApplyScope(ref.body, scope))
	disBody := normalizeVolatileBody(dis.body)
	switch c.Compare.Body {
	case "json":
		a, errA := NormalizeJSON(refBody, &sides[0].ids, cfg.IDKeys, cfg.VolatileJSON)
		b, errB := NormalizeJSON(disBody, &sides[1].ids, cfg.IDKeys, cfg.VolatileJSON)
		if errA != nil || errB != nil {
			diffs = append(diffs, Difference{"body", errOrOK(errA, refBody), errOrOK(errB, disBody)})
		} else {
			diffs = append(diffs, prefixDiffs("body", DiffValues(a, b))...)
		}
	case "html":
		diffs = append(diffs, htmlDiffs(refBody, disBody)...)
	case "html+preload":
		diffs = append(diffs, htmlPreloadDiffs(cfg, sides, refBody, disBody)...)
	case "text", "js":
		if string(refBody) != string(disBody) {
			diffs = append(diffs, Difference{"body", string(refBody), string(disBody)})
		}
	}
	return diffs
}

// refStatusDiffs refuses an undeclared error status on a match case that
// compares no body or database (both sides failing alike proves nothing);
// a declared ref_status is enforced by judgeResponse.
func refStatusDiffs(c Case, status int) []Difference {
	if c.RefStatus != 0 {
		return nil
	}
	vacuous := c.Expect != "mismatch" && (c.Compare.Body == "" || c.Compare.Body == "none") && !c.Compare.DB
	if vacuous && (status < 200 || status >= 400) {
		return []Difference{{"ref_status", "<undeclared>", fmt.Sprintf("reference answered %d: declare ref_status", status)}}
	}
	return nil
}

func valueOrEmpty(v any) any {
	if v == nil {
		return map[string]any{}
	}
	return v
}

func errOrOK(err error, body []byte) string {
	if err != nil {
		return "<invalid json: " + err.Error() + ">"
	}
	return string(body)
}

// htmlDiffs compares two HTML bodies; a parse failure on either side yields
// a single body difference, mirroring the JSON rule.
func htmlDiffs(ref, dis []byte) []Difference {
	d, err := htmlnorm.Diff(string(ref), string(dis))
	if err != nil {
		return []Difference{{"body", string(ref), string(dis)}}
	}
	out := make([]Difference, 0, len(d))
	for _, x := range d {
		out = append(out, Difference{"body" + strings.TrimPrefix(x.Path, "$"), x.Ref, x.Disgo})
	}
	return out
}

// ResetDatabase recreates db from template using a fresh admin connection.
func ResetDatabase(ctx context.Context, adminPG, db, template string) error {
	admin, err := pgx.Connect(ctx, adminPG)
	if err != nil {
		return fmt.Errorf("admin pg: %w", err)
	}
	defer func() { _ = admin.Close(ctx) }()
	return resetDB(ctx, admin, db, template)
}

// browserUA is a desktop browser's User-Agent: crawlers get the crawler
// layout, which links no stylesheets.
const browserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

// warmReference fetches paths from the reference as a browser, discarding
// the responses (Case.WarmRef).
func warmReference(ctx context.Context, client *http.Client, base string, paths []string) error {
	for _, p := range paths {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+p, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", browserUA)
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("warm %s: %w", p, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
	return nil
}
