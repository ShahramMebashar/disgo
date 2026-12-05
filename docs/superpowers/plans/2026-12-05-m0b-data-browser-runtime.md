# M0b: Data, Browser and Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Finish the proof tooling: named test-data fixtures, a large-volume data generator, an HTML normalizer, a cooking corpus recorded from the reference, a test build to pick the JavaScript engine (ADR), a benchmark harness, and a Playwright end-to-end harness. Also clear the M0a follow-ups that block M1.

**Architecture:** All data starts in Postgres template databases created through the reference Discourse, so both apps start from identical rows and ids.
- `disgo_snapshot` is the base. Each fixture is a `disgo_fx_<name>` template and each volume set a `disgo_vol_<name>` template.
- The oracle helper plugin gains test-only endpoints: `reset`, `seed` and `cook`.
- Disgo gains a test-build-only `/__test/*` route group (build tag `disgotest`).
- The harness learns per-case fixtures, an `html` body mode, and a drain/reset call on each side.
- `parity` learns tooling milestones and benchmark evidence.

**Tech Stack:** Go 1.27, Laravel Go v0.2.0, `golang.org/x/net/html`, `github.com/dop251/goja`, `rogchap.com/v8go`, Node 24 (`@playwright/test`), Ruby inside the reference image, PostgreSQL 18 + pgvector, Docker Compose.

**Spec:** `docs/superpowers/specs/2026-12-05-disgo-port-design.md` (§4 runtime dependencies, §8 test data, §9 verification, §10 M0b, §17)

## Global Constraints

- Reference pin `b69b9c02e63f78d44c1598919081d0e6406abf4f` (short `b69b9c02`). No other commit.
- The oracle helper plugin and all `/disgo-oracle/*` endpoints act only when `DISGO_ORACLE=1`. They are never shipped.
- Disgo `/__test/*` routes compile only with `-tags disgotest`. The default build must not contain them, and a test proves it.
- `domain/` imports neither `go.laravel.com/...`, nor `app/compat/...`, nor `app/store/...`. Test/oracle tooling is exempt from the bypass ADR rule (ADR 0004). Spike code lives under `spike/` and is tooling.
- Every `.go` file under `compat/` carries the GPLv2 derived-file notice. Hand-written `.go` files stay at or under 500 lines; gocyclo stays at or under 15.
- Template names: `disgo_snapshot`, `disgo_fx_<name>`, `disgo_vol_<name>`. Per-run copies: `disgo_ref`, `disgo_app`.
- Ports: reference `127.0.0.1:9292`, Disgo `127.0.0.1:8000`, oracle Postgres `127.0.0.1:55432`, oracle Redis `127.0.0.1:56379`.
- Performance gate (spec §9): for each endpoint, Disgo's p95 must not be higher than the reference's, with a ±3% band counted as equal. Each endpoint gets 5 runs and the median is used. The reference baseline runs with Sidekiq on and `DISGO_ORACLE=0`.
- JS-runtime fallback rule (spec §4): a permanent Node sidecar is allowed only if both embedded candidates (goja and v8go) fail the spike.
- Commits use `git commit -s`. No AI attribution or co-author lines.

## Review Focus

1. **A fixture template that is stale against the current migrations.** For example, a Disgo framework migration added after the template was built. `oracle/bin/fixture` must rebuild, or the harness must refuse with a clear message, instead of comparing against a database missing tables. Covered by a test in Task 3.
2. **A cooking corpus input that makes the reference raise.** For example, invalid UTF-8 or input over the size limit. The recorder must store the error as the expected outcome, not drop the input silently, so the engine test build is judged on errors too. Covered by a test in Task 6.
3. **The `disgotest` build tag missing in CI's oracle job.** Disgo then has no `/__test/drain`, and each case would fail with a confusing 404. `cmd/diffcheck` must detect a missing endpoint at startup and exit 2 naming the build tag. Covered by a test in Task 4.
4. **A benchmark run where one side returns errors (5xx or timeouts).** A fast error must never count as a fast p95. A run with any non-2xx or failed request fails the endpoint. Covered by a test in Task 8.
5. **A Playwright run started without a fixture reset.** It inherits the state of the previous spec. The global setup must reset to the spec's declared fixture, and a spec with no declared fixture fails. Covered by a test in Task 9.

---

### Task 1: Tooling milestones, spec updates and parity hardening

**Files:**
- Modify: `parity/milestones.go`, `parity/gate.go`, `parity/evidence.go`, `parity/milestones.yaml`
- Modify: `docs/superpowers/specs/2026-12-05-disgo-port-design.md` (§9 fixture wording, §9 cooking-parity note, §17 tooling milestones)
- Modify: `docs/adr/0004-tooling-exempt-from-bypass-rule.md` (app-code list), `.github/workflows/ci.yml` (pin the golangci-lint `version:`)
- Test: `parity/gate_test.go`, `parity/evidence_test.go`

**Interfaces:**
- Produces: `Milestone.Tooling bool` (yaml `tooling`). Gate accepts a tooling milestone with zero units. All other gate conditions still apply.

- [x] **Step 1: Write the failing tests**

```go
func TestGateAllowsZeroUnitToolingMilestone(t *testing.T) { /* M0b{Tooling:true}, no units, plan ticked, signed, green → no error */ }
func TestGateStillRefusesZeroUnitNonToolingMilestone(t *testing.T) { /* Tooling:false, no units → error mentions "no units" */ }
func TestAllSkippedSubtestsDoNotCountAsTested(t *testing.T) {
    // go test -json: parent TestX pass, TestX/a skip, TestX/b skip → Tested[id] == false
}
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./parity/ -run 'Tooling|AllSkipped' -v`. Expected: FAIL.

- [x] **Step 3: Implement the changes**

- Add `Tooling` and set `tooling: true` on M0b in `milestones.yaml`, with `plan: docs/superpowers/plans/2026-12-05-m0b-data-browser-runtime.md`.
- In `readTestResults`, a marked parent test counts as tested only if it has no subtests, or at least one subtest passed.
- Spec edits, worded as follows:
  - **§9 item 3:** "Data is seeded into named template databases through the reference's helper plugin; both backends reset from the same template. A Go test-build API (`/__test/*`) provides drain and cache reset."
  - **§9 cooking parity:** "M0b records and compares `PrettyText.cook`; `CookedPostProcessor` parity is added in M3, where posts exist."
  - **§17:** "A milestone marked `tooling: true` may have zero units; every other gate condition applies."
- ADR 0004: the bypass rule applies to every directory except the listed tooling ones.

- [x] **Step 4: Run tests and check**

Run: `go test -count=1 ./parity/ -v && go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json`
Expected: tests PASS. `check` reports only problems that later tasks resolve, or none.

- [x] **Step 5: Commit**

```bash
git add parity docs .github && git commit -s -m "feat: tooling milestones; subtest-skip evidence; spec updates for M0b"
```

---

### Task 2: Reference image with precompiled assets and helper endpoints

**Files:**
- Modify: `oracle/discourse/Dockerfile` (run `bin/rake assets:precompile` with `RAILS_ENV=production`)
- Modify: `oracle/discourse/disgo-oracle/plugin.rb`
- Create: `oracle/discourse/disgo-oracle/lib/seeder.rb`, `oracle/discourse/disgo-oracle/lib/cook_recorder.rb`
- Modify: `docs/adr/0003-discourse-reference-pin.md` (assets now precompiled, and why)

**Interfaces:**
- Produces these reference endpoints, active only when `DISGO_ORACLE=1`, all JSON:
  - `GET /disgo-oracle/ping` returns `{"oracle":true,"commit":"b69b9c02"}` (unchanged).
  - `POST /disgo-oracle/reset` flushes Redis for the site (`Discourse.redis.flushdb`), clears `Rails.cache` and `SiteSetting.refresh!`, reconnects ActiveRecord, and returns `{"reset":true}`.
  - `POST /disgo-oracle/seed` takes a fixture document (Task 3 format) as the JSON body. It creates the records through Discourse model and service APIs: `User.create!` plus `UserEmail`, `Category.create!`, `PostCreator.create!` with `skip_validations: false`, and `SiteSetting.public_send("#{k}=", v)`. It returns `{"seeded":{"users":N,"categories":N,"topics":N,"posts":N}}`. Any failure returns 422 with `{"error": "..."}`.
  - `POST /disgo-oracle/cook` takes `{"raw": string, "opts": object}` and returns `{"cooked": string|null, "error": string|null, "helper_calls": [{"method": string, "args": array, "result": any}]}`. It records every `PrettyText::Helpers` call made during `PrettyText.cook(raw, opts)` by wrapping the attached methods for the duration of the call.

- [x] **Step 1: Rebuild the image with assets precompiled and boot it**

Run: `make oracle-up && curl -s -o /dev/null -w '%{http_code}\n' 127.0.0.1:9292/ && curl -s 127.0.0.1:9292/ | grep -c '<script'`
Expected: `200`, and a script-tag count of at least 1. Record the build time in ADR 0003.

- [x] **Step 2: Implement reset and seed, then exercise them**

Run:

```bash
curl -s -XPOST 127.0.0.1:9292/disgo-oracle/reset
curl -s -XPOST -H 'Content-Type: application/json' 127.0.0.1:9292/disgo-oracle/seed \
  -d '{"name":"probe","users":[{"username":"probe1","email":"probe1@disgo.test"}],"categories":[],"topics":[]}'
```

Expected: `{"reset":true}`, then `{"seeded":{"users":1,"categories":0,"topics":0,"posts":0}}`. Then run `make oracle-snapshot` to discard the probe.

- [x] **Step 3: Implement cook and exercise it**

Run: `curl -s -XPOST -H 'Content-Type: application/json' 127.0.0.1:9292/disgo-oracle/cook -d '{"raw":"**hi** @probe1 #general","opts":{}}' | jq '{cooked, error, n: (.helper_calls|length)}'`
Expected: `cooked` contains `<strong>hi</strong>`, `error` is `null`, and `n` is at least 1 (the mention or hashtag lookups were recorded).

- [x] **Step 4: Commit**

```bash
git add oracle docs/adr/0003-discourse-reference-pin.md && git commit -s -m "feat: oracle precompiled assets; reset, seed and cook helper endpoints"
```

---

### Task 3: Named fixtures as template databases; framework tables in templates

**Files:**
- Create: `fixtures/basic.yaml`, `oracle/bin/fixture`, `oracle/harness/fixture.go`
- Modify: `oracle/bin/snapshot` (after creating `disgo_snapshot`, run Disgo's migrations against it so framework tables exist)
- Modify: `oracle/harness/case.go` (`Case.Fixture string`, yaml `fixture`; default `snapshot`), `oracle/harness/run.go` (reset from `TemplateFor(c.Fixture)`)
- Test: `oracle/harness/fixture_test.go`

> **Ruling:** `cmd/fixture` (the `tojson` helper) was created in this task, not Task 9; Task 9 added `reset`.

**Interfaces:**
- Fixture YAML (`fixtures/<name>.yaml`), also the `/disgo-oracle/seed` body:

```yaml
name: basic
site_settings: { title: "Disgo Test Forum" }
users:
  - { username: admin1, email: admin1@disgo.test, admin: true, trust_level: 4 }
  - { username: alice,  email: alice@disgo.test,  trust_level: 1 }
categories:
  - { name: General, slug: general, color: "0088CC" }
topics:
  - title: "Welcome to the test forum"
    category: general
    user: alice
    raw: "First post with **bold** and a link https://example.com"
    replies: [ { user: admin1, raw: "A reply from the admin." } ]
```

- `func TemplateFor(fixture string) (string, error)`: `snapshot` (or empty) maps to `disgo_snapshot`, `<name>` to `disgo_fx_<name>`. It errors on names outside `^[a-z0-9_]+$`.
- `func CheckTemplateCurrent(ctx context.Context, adminPG, template string, wantMigrations []string) error`: errors with `template <t> is stale: missing migrations [...]; run oracle/bin/fixture <name>` when the template's framework migrations table lacks any of the given names.
- `oracle/bin/fixture <name>` performs these steps:
  1. Reset `disgo_ref` from `disgo_snapshot`.
  2. `POST /disgo-oracle/reset`.
  3. `POST /disgo-oracle/seed` with the YAML converted to JSON (via `yq` or a small Go helper `go run ./cmd/fixture tojson`).
  4. Stop discourse, then `CREATE DATABASE disgo_fx_<name> TEMPLATE disgo_ref`, then start discourse.
  5. Run `go run . migrate --force` against `disgo_fx_<name>`.
- `basic.yaml` creates an admin, so `/` no longer resolves to `finish_installation`.

- [x] **Step 1: Write the failing tests**

```go
func TestTemplateForMapsNames(t *testing.T) { /* "", "snapshot" -> disgo_snapshot; "basic" -> disgo_fx_basic; "Bad-Name" -> error */ }
func TestCaseFixtureDefaultsToSnapshot(t *testing.T) { /* LoadCorpus case without fixture -> Fixture == "snapshot" */ }
func TestCheckTemplateCurrentReportsMissingMigrations(t *testing.T) { /* pure helper: missing(wanted, present) -> names; error text contains "is stale" and the fixture rebuild hint */ }
```

`CheckTemplateCurrent` splits into a pure `missingMigrations(want, have []string) []string` plus a thin DB query. The unit test covers the pure part.

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./oracle/harness/ -run 'TemplateFor|FixtureDefaults|TemplateCurrent' -v`. Expected: FAIL.

- [x] **Step 3: Implement the fixture code, the script, the snapshot change and the harness wiring**

`Run` calls `CheckTemplateCurrent` once per distinct template before replaying, and exits 2 on error. `wantMigrations` comes from `migrations.All` names. `cmd/diffcheck` imports `app/database/migrations` for this.

- [x] **Step 4: Run the tests, then build the fixture and check it**

Run:

```bash
go test -count=1 ./oracle/harness/ -v
make oracle-snapshot && oracle/bin/fixture basic
psql postgres://postgres:disgo@127.0.0.1:55432/disgo_fx_basic -tAc "select count(*) from topics where title='Welcome to the test forum'; select count(*) from information_schema.tables where table_name='sessions'"
```

Expected: tests PASS, then `1` and `1`.

- [x] **Step 5: Commit**

```bash
git add fixtures oracle cmd && git commit -s -m "feat: named fixture templates; framework tables in templates; per-case fixtures"
```

---

### Task 4: Disgo test-build API and harness drain/reset wiring

**Files:**
- Create: `routes/testapi.go` (`//go:build disgotest`), `routes/testapi_off.go` (`//go:build !disgotest`), `compat/testapi/testapi.go` (`//go:build disgotest`, with the GPLv2 notice exemption reasoned in its doc comment. It is not derived from Discourse, so add it to the derived-notice test's skip list by build tag.)
- Modify: `routes/bare.go` (call `registerTestAPI(route)`), `cmd/diffcheck/main.go` (wire `Config.Drain`/reset; startup probe), `oracle/bin/ci` (`go run -tags disgotest .`)
- Test: `tests/feature/testapi_test.go` (`//go:build disgotest`), `tests/feature/testapi_absent_test.go` (`//go:build !disgotest`), `cmd/diffcheck/probe_test.go`

**Interfaces:**
- `POST /__test/drain`: processes the Disgo queue until empty and returns `{"drained": <int>}`. With `QUEUE_CONNECTION=sync` it returns `{"drained":0}`. With any other connection it uses Laravel Go's queue API to work jobs until empty. Find the worker API in the `go.laravel.com` module source; if none exists, return 501 with `{"error":"drain requires QUEUE_CONNECTION=sync"}`.
- `POST /__test/reset`: flushes the Laravel Go cache store and returns `{"reset":true}`.
- `func registerTestAPI(route *routing.Router)`: the routes above under the tag, and a no-op without it.
- `cmd/diffcheck`:
  - `Config.Drain` POSTs `/__test/drain` on the Disgo side. On the reference side it is a no-op, because `Jobs.run_immediately!` already drains it.
  - After each DB reset, `Run` POSTs `/disgo-oracle/reset` (ref) and `/__test/reset` (Disgo) before sending the request.
  - Startup probe `func probeTestAPI(ctx context.Context, disgoURL string) error` returns `disgo has no /__test/drain: build it with -tags disgotest` on a 404.

- [x] **Step 1: Write the failing tests**

```go
// testapi_test.go (disgotest)
func TestDrainReturnsZeroOnSyncQueue(t *testing.T) { tests.New(t).Post("/__test/drain", nil).AssertOK().AssertSee(`"drained":0`) }
func TestResetReturnsOK(t *testing.T)             { tests.New(t).Post("/__test/reset", nil).AssertOK().AssertSee(`"reset":true`) }
// testapi_absent_test.go (!disgotest)
func TestTestAPIAbsentInDefaultBuild(t *testing.T) { tests.New(t).Post("/__test/drain", nil).AssertNotFound() }
// probe_test.go
func TestProbeTestAPIReports404(t *testing.T) { /* httptest server returning 404 → error contains "-tags disgotest" */ }
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 -tags disgotest ./tests/feature/ -run 'Drain|Reset' -v; go test -count=1 ./tests/feature/ -run Absent -v; go test -count=1 ./cmd/diffcheck/ -v`
Expected: the disgotest tests FAIL (404). The absent test may already PASS, which is fine because it guards a regression. The probe test FAILS (undefined).

- [x] **Step 3: Implement the test API, the build-tagged registration and the diffcheck wiring**

- [x] **Step 4: Run the tests, then the oracle comparison**

Run: `go test -count=1 -tags disgotest ./... && go test -count=1 ./... && make ci-oracle`
Expected: both suites PASS. `ci-oracle` reports `3 cases, 0 failed`.

- [x] **Step 5: Commit**

```bash
git add routes compat/testapi cmd/diffcheck oracle/bin/ci tests && git commit -s -m "feat: disgotest build-only drain/reset API wired into the harness"
```

---

### Task 5: HTML normalizer and harness `html` body mode

**Files:**
- Create: `oracle/htmlnorm/htmlnorm.go`, `oracle/htmlnorm/htmlnorm_test.go`
- Modify: `oracle/harness/case.go` (allow `body: html`), `oracle/harness/run.go` (compare with `htmlnorm.Diff`)

> **Ruling:** `htmlnorm` defines its own `Difference` type instead of importing `harness.Difference` (harness imports htmlnorm, so the plan's direction would be an import cycle). The final fix added full-document parsing (doctype, `<html>`/`<body>` attributes, `<head>`).

**Interfaces:**
- `func Normalize(r io.Reader) (*html.Node, error)` parses a fragment with `html.ParseFragment` in a `<body>` context and then normalizes it:
  - attributes sorted by name;
  - the `class` attribute's tokens sorted and de-duplicated;
  - entities decoded, so that `&amp;` and `&#38;` are equal;
  - whitespace-only text nodes between block elements removed, and other text runs collapsed to single spaces;
  - comments dropped;
  - void elements unified, so `<br>` equals `<br/>`.
- `func Diff(ref, disgo string) ([]harness.Difference, error)` lives in package `htmlnorm` and imports `app/oracle/harness` only for the `Difference` type. Paths look like `$.p[0].strong[0]#text` or `$.a[1]@href`. It reports text and structure differences exactly.

- [x] **Step 1: Write the failing tests**

```go
func TestAttributeOrderIgnored(t *testing.T)   { requireEqual(t, `<a href="x" class="b a">t</a>`, `<a class="a b" href="x">t</a>`) }
func TestEntitiesCanonical(t *testing.T)       { requireEqual(t, `<p>a &amp; b</p>`, `<p>a &#38; b</p>`) }
func TestVoidElementsUnified(t *testing.T)     { requireEqual(t, `<p>a<br>b</p>`, `<p>a<br/>b</p>`) }
func TestInterBlockWhitespaceIgnored(t *testing.T) { requireEqual(t, "<p>a</p>\n\n<p>b</p>", "<p>a</p><p>b</p>") }
func TestTextDifferenceReported(t *testing.T)  { d := mustDiff(t, `<p>hello</p>`, `<p>hullo</p>`); want1(t, d, "$.p[0]#text") }
func TestStructureDifferenceReported(t *testing.T) { d := mustDiff(t, `<p><em>x</em></p>`, `<p><strong>x</strong></p>`); if len(d) == 0 { t.Fatal("missed tag change") } }
func TestAttributeValueDifferenceReported(t *testing.T) { d := mustDiff(t, `<a href="/a">x</a>`, `<a href="/b">x</a>`); want1(t, d, "$.a[0]@href") }
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./oracle/htmlnorm/ -v`. Expected: FAIL (undefined).

- [x] **Step 3: Implement the normalizer and the harness mode**

Add `golang.org/x/net/html` as a direct dependency. In the harness, a body of `html` that fails to parse on either side yields a `body` difference, mirroring the JSON rule.

- [x] **Step 4: Run the tests to verify they pass**

Run: `go test -count=1 ./oracle/htmlnorm/ ./oracle/harness/ -v`. Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add oracle go.mod go.sum && git commit -s -m "feat: HTML normalizer and harness html body mode"
```

---

### Task 6: Cooking corpus recorded from the reference

**Files:**
- Create: `oracle/discourse/extract_cook_inputs.rb` (copied into the image like `dump_routes.rb`), `cmd/cookcorpus/main.go`, `cook/corpus/README.md`
- Create (generated, committed): `cook/corpus/spec.jsonl`, `cook/corpus/generated.jsonl`
- Test: `cmd/cookcorpus/record_test.go`

**Interfaces:**
- `extract_cook_inputs.rb` parses `spec/lib/pretty_text_spec.rb` (and `spec/lib/pretty_text/**/*_spec.rb`) with Ripper. It emits a JSON array of every string literal passed as the first argument of `PrettyText.cook(...)` or `cook(...)`, as `{"source": "<file>:<line>", "raw": "..."}`. Inputs built by interpolation are skipped and counted on stderr.
- `cmd/cookcorpus` subcommands:
  - `extract`: runs the Ruby extractor in the oracle container and writes `cook/corpus/inputs-spec.json`.
  - `generate -n 10000 -seed 1`: deterministic markdown posts covering headings, emphasis, lists, nested quotes, code fences with languages, tables, links, autolinks, images, mentions of `basic` fixture users, hashtags of `basic` categories, emoji shortcodes, HTML passthrough, and long lines. Writes `cook/corpus/inputs-generated.json`.
  - `record -in <inputs.json> -out <corpus.jsonl>`: for each input, POSTs `/disgo-oracle/cook` against the `basic` fixture (it resets `disgo_ref` from `disgo_fx_basic` once first). Writes one JSON object per line: `{"id": "<sha256(raw)[:16]>", "source": ..., "raw": ..., "opts": {}, "cooked": ..., "error": ..., "helper_calls": [...]}`.
- `func recordOne(ctx context.Context, refURL string, in Input) (Entry, error)` is exported for the test through `export_test.go`.

- [x] **Step 1: Write the failing tests**

```go
func TestRecordStoresReferenceErrorAsExpectedOutcome(t *testing.T) { // Review Focus 2
    // httptest server answers {"cooked":null,"error":"invalid byte sequence","helper_calls":[]}
    e, err := recordOne(ctx, srv.URL, Input{Raw: "\xff"})
    if err != nil || e.Error == "" || e.Cooked != nil { t.Fatalf("%+v %v", e, err) }
}
func TestRecordIDIsStableHashOfRaw(t *testing.T) { /* same raw twice -> same id; different raw -> different id */ }
func TestGenerateIsDeterministic(t *testing.T)    { /* generate(n=50, seed=1) twice -> identical; seed=2 differs */ }
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./cmd/cookcorpus/ -v`. Expected: FAIL.

- [x] **Step 3: Implement the extractor, generator and recorder, then record**

Run:

```bash
go run ./cmd/cookcorpus extract
go run ./cmd/cookcorpus generate -n 10000 -seed 1
go run ./cmd/cookcorpus record -in cook/corpus/inputs-spec.json -out cook/corpus/spec.jsonl
go run ./cmd/cookcorpus record -in cook/corpus/inputs-generated.json -out cook/corpus/generated.jsonl
wc -l cook/corpus/*.jsonl
```

Expected:
- `spec.jsonl` has at least 150 lines; record the actual count and the skipped-interpolation count in `cook/corpus/README.md`.
- `generated.jsonl` has 10000 lines.
- A second `record` run gives byte-identical files, as long as no timestamps or random ids leak into the output. If any do, normalize them in the recorder and document it in the README.

- [x] **Step 4: Run the tests to verify they pass**

Run: `go test -count=1 ./cmd/cookcorpus/ -v`. Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add oracle/discourse/extract_cook_inputs.rb oracle/discourse/Dockerfile cmd/cookcorpus cook/corpus
git commit -s -m "feat: cooking corpus recorded from the reference with helper-call logs"
```

---

### Task 7: JS-runtime test build and ADR 0005

**Files:**
- Create: `spike/cook/bundle/` (the reference core bundle `tmp/pretty-text-processor/pretty-text-*.js`, copied out of the image by `spike/cook/fetch-bundle.sh`; GPLv2 notice in `spike/cook/bundle/NOTICE`)
- Create: `spike/cook/engine.go` (interface and corpus runner), `spike/cook/goja.go`, `spike/cook/v8go.go` (`//go:build cgo`), `spike/cook/node.go` plus `spike/cook/node-host.mjs`, `spike/cook/cmd/cookspike/main.go`
- Create: `docs/adr/0005-js-runtime.md`
- Test: `spike/cook/engine_test.go`

> **Ruling:** the v8go engine is behind the `v8go` build tag, not `cgo` (`cgo` is on by default on most hosts, so plain `go build ./...` would have needed V8).

**Interfaces:**
- `type Engine interface { Name() string; Cook(raw string, opts map[string]any, helpers HelperReplay) (string, error); Close() error }`
- `type HelperReplay struct{ ... }` is built from an entry's `helper_calls`. It answers `__Ruby.<method>(args...)` with the recorded result for equal args, and returns an error for unrecorded calls, recording them as fidelity failures.
- Engine setup mirrors `lib/pretty_text.rb` `create_es6_context`:
  - `window = globalThis; window.devicePixelRatio = 2`
  - a `console` shim and `__PRETTY_TEXT = true`
  - `__Ruby.*` attached before the bundle is evaluated
  - then evaluate the bundle and call `__PrettyText.setUnicode(<emoji json>)`. Dump the emoji json from the reference with a new `GET /disgo-oracle/emoji-unicode` endpoint added in this task.
  - Cooking calls the bundle's cook entry the same way `PrettyText.cook` does. Read `lib/pretty_text.rb` `markdown` for the exact JS call and options.
- `func RunCorpus(e Engine, entries []Entry) Result` returns `Result{Engine string; Total, Exact, NormalizedEqual, Errors int; P50, P95 time.Duration; RSSBytes uint64}`. Equality uses `htmlnorm.Diff`. A reference `error` matches when the engine also errors.
- `cookspike -engines goja,v8go,node -corpus cook/corpus/spec.jsonl,cook/corpus/generated.jsonl -out spike/cook/results.json` runs each engine in a fresh subprocess, so its RSS is measured on its own.

- [x] **Step 1: Write the failing tests**

```go
func TestHelperReplayAnswersRecordedCall(t *testing.T)   { /* recorded format_username("alice") -> "alice" */ }
func TestHelperReplayErrorsOnUnrecordedCall(t *testing.T) { /* unknown args -> error */ }
func TestRunCorpusCountsNormalizedEquality(t *testing.T)  { /* fake engine returning ref cooked with attrs reordered -> NormalizedEqual==1, Exact==0 */ }
func TestRunCorpusMatchesReferenceErrors(t *testing.T)    { /* entry with error, engine errors -> counted equal */ }
func TestGojaCooksBold(t *testing.T) { /* real bundle; "**hi**" -> contains "<strong>hi</strong>"; skip with t.Skip if bundle not fetched */ }
```

- [x] **Step 2: Run them to verify they fail**

Run: `spike/cook/fetch-bundle.sh && go test -count=1 ./spike/cook/ -v`. Expected: FAIL (undefined).

- [x] **Step 3: Implement the three engines and the runner, then run the test build**

Run: `go run ./spike/cook/cmd/cookspike -engines goja,v8go,node -corpus cook/corpus/spec.jsonl,cook/corpus/generated.jsonl -out spike/cook/results.json && jq . spike/cook/results.json`
Expected: one result per engine. An engine that fails to build or initialise is recorded with its error, not omitted.

- [x] **Step 4: Write ADR 0005**

1. Put the results table in the ADR.
2. Pick an engine by these rules:
   - **Exclude** any engine whose normalized equality is below 100% on `spec.jsonl` or below 99.9% on `generated.jsonl`, unless each miss is explained as a known shim difference with a fix plan.
   - **Among the rest:** choose goja if its p95 per cook is at most 3× v8go's. Otherwise choose v8go.
   - **Node sidecar** only if goja and v8go are both excluded (spec §4).
3. Record the consequences:
   - **Binary:** cgo for v8go; single static binary for goja.
   - **CI:** the toolchain the chosen engine needs.
   - **Reused later:** the same engine runs theme JS and settings migrations in M8.

- [x] **Step 5: Run the tests to verify they pass**

Run: `go test -count=1 ./spike/cook/ -v`. Expected: PASS.

- [x] **Step 6: Commit**

```bash
git add spike docs/adr/0005-js-runtime.md oracle/discourse/disgo-oracle && git commit -s -m "spike: JS runtime comparison on the cooking corpus; ADR 0005"
```

---

### Task 8: Benchmark harness and evidence

**Files:**
- Create: `oracle/bench/load.go`, `oracle/bench/stats.go`, `oracle/bench/rss.go`, `cmd/bench/main.go`, `bench/endpoints.yaml`
- Modify: `oracle/docker-compose.yml` (a `bench` profile: a `discourse-bench` service with `DISGO_ORACLE=0`, `UNICORN_SIDEKIQS=1` and the same image, port `9393:3000`, database `disgo_bench`)
- Modify: `parity/evidence.go`, `cmd/parity/main.go` (`-bench-json`, optional; if absent, nothing is bench-checked)
- Create: `docs/parity/bench-M0b.md` (generated by `cmd/bench -report`)
- Test: `oracle/bench/stats_test.go`, `oracle/bench/load_test.go`, `parity/evidence_test.go`

**Interfaces:**
- `bench/endpoints.yaml`: `- {unit: "route:GET /srv/status", method: GET, path: /srv/status, fixture: snapshot}`
- `type Sample struct{ Latency time.Duration; Status int; Err error }`
- `func Load(ctx context.Context, url string, concurrency int, d time.Duration) []Sample`
- `func P95(samples []Sample) (time.Duration, error)` errors if any sample has `Err != nil` or a non-2xx status (Review Focus 4).
- `func Median(xs []time.Duration) time.Duration`
- `func ProcessRSS(pid int) (uint64, error)` uses `ps -o rss=`. `func ContainerRSS(name string) (uint64, error)` uses `docker stats --no-stream --format '{{.MemUsage}}'`, parsed to bytes.
- `type EndpointResult struct{ Unit string; RefP95, DisgoP95 time.Duration; Pass bool; Note string }`, with JSON tags `unit`, `ref_p95_ns`, `disgo_p95_ns`, `pass`, `note`.
- The bench results file holds `{"endpoints": [EndpointResult], "ref_rss_bytes": N, "disgo_rss_bytes": N}`.
- `Pass` is true when `DisgoP95 <= RefP95*1.03`.
- `cmd/bench` flags: `-endpoints bench/endpoints.yaml -ref http://127.0.0.1:9393 -disgo http://127.0.0.1:8000 -runs 5 -concurrency 16 -duration 20s -out bench-results.json -report docs/parity/bench-M0b.md`
- Evidence: every bench endpoint with `pass:false` goes into `Evidence.Failures` as `bench <unit>: disgo p95 X > ref p95 Y`. A bench unit id unknown to the inventory is a `Check` problem.

- [x] **Step 1: Write the failing tests**

```go
func TestP95RejectsErrorsAndNon2xx(t *testing.T) { _, err := P95([]Sample{{Latency: 1, Status: 200}, {Latency: 1, Status: 500}}); if err == nil { t.Fatal("5xx must fail") } }
func TestP95Value(t *testing.T)                 { /* 100 samples 1..100ms → 95ms (nearest-rank) */ }
func TestMedianOdd(t *testing.T)                { /* [3,1,2] → 2 */ }
func TestLoadCountsRequests(t *testing.T)       { /* httptest 200 server, concurrency 4, 200ms → >0 samples all 200 */ }
func TestBenchFailureBlocksGate(t *testing.T)   { /* evidence with bench pass:false → Failures non-empty, names the unit */ }
func TestBenchUnknownUnitIsCheckProblem(t *testing.T) { /* bench unit "route:GET /nope" → Check problem "unknown unit id" */ }
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./oracle/bench/ ./parity/ -run 'P95|Median|Load|Bench' -v`. Expected: FAIL.

- [x] **Step 3: Implement the load generator, stats, RSS, the bench profile, the command and the evidence**

- [x] **Step 4: Run the tests, then a real benchmark**

Run:

```bash
go test -count=1 ./oracle/bench/ ./parity/ -v
docker compose -p disgo-oracle -f oracle/docker-compose.yml --profile bench up -d discourse-bench
go run ./cmd/bench -out bench-results.json -report docs/parity/bench-M0b.md && cat docs/parity/bench-M0b.md
```

Expected: tests PASS. The report shows `/srv/status` with both p95 values, `pass`, and both RSS numbers. If Disgo fails the gate on `/srv/status`, stop and report; do not loosen the rule.

- [x] **Step 5: Commit**

```bash
git add oracle/bench cmd/bench bench parity cmd/parity oracle/docker-compose.yml docs/parity/bench-M0b.md
git commit -s -m "feat: benchmark harness with per-endpoint p95 gate and RSS"
```

---

### Task 9: Playwright end-to-end harness

**Files:**
- Create: `e2e/package.json` (`@playwright/test` pinned to `1.65.2`), `e2e/playwright.config.ts`, `e2e/global-setup.ts`, `e2e/fixtures.ts`, `e2e/specs/smoke-ref.spec.ts`, `e2e/specs/srv-status.spec.ts`
- Create: `cmd/fixture/main.go` (`reset -fixture <name> -db disgo_ref|disgo_app` reuses `harness.ResetDatabase`; `tojson <file>` for Task 3)
- Modify: `oracle/harness/run.go` (export `func ResetDatabase(ctx context.Context, adminPG, db, template string) error`), `Makefile` (target `e2e`), `.gitignore` (`e2e/node_modules`, `e2e/test-results`, `e2e/playwright-report`)
- Test: `e2e/specs/fixture-required.spec.ts`, `cmd/fixture/main_test.go`

**Interfaces:**
- Playwright projects: `ref` (baseURL `http://127.0.0.1:9292`) and `disgo` (baseURL `http://127.0.0.1:8000`).
- Each spec declares `test.use({ fixture: 'basic' })` through the custom option in `e2e/fixtures.ts`. The per-test fixture hook runs `go run ./cmd/fixture reset -fixture <f> -db <disgo_ref|disgo_app per project>`, then POSTs the side's reset endpoint. A test with no declared fixture throws `every spec must declare a fixture` (Review Focus 5).
- `smoke-ref.spec.ts` (project `ref` only, fixture `basic`): the home page shows "Welcome to the test forum". This proves assets, seeding and fixture reset end to end.
- `srv-status.spec.ts` (both projects, fixture `snapshot`): the page text is `ok`.
- Parity markers for e2e are deferred until UI parity starts in M1. Record this in the plan README.

- [x] **Step 1: Write the failing tests**

- `fixture-required.spec.ts` asserts that a test without `fixture` fails with the message above. Use `test.fail()` around an inner run, or the documented Playwright expected-failure mechanism.
- `cmd/fixture/main_test.go`: `TestResetRejectsBadNames` (the `-fixture Bad-Name` error comes from `TemplateFor`).

- [x] **Step 2: Run them to verify they fail**

Run: `cd e2e && npm ci && npx playwright install chromium && npx playwright test --project=ref; cd .. && go test -count=1 ./cmd/fixture/ -v`
Expected: FAIL (specs and command not implemented).

- [x] **Step 3: Implement the config, the fixture option, the specs and `cmd/fixture`**

- [x] **Step 4: Run the end-to-end suite**

Run: `make e2e`. This starts the oracle and Disgo (with `-tags disgotest`), then runs `npx playwright test`.
Expected: `smoke-ref` passes on `ref`, `srv-status` passes on both projects, and `fixture-required` passes because it expects the failure.

- [x] **Step 5: Commit**

```bash
git add e2e cmd/fixture oracle/harness Makefile .gitignore && git commit -s -m "feat: Playwright harness with mandatory per-spec fixture reset"
```

---

### Task 10: M0a follow-ups that block M1

**Files:**
- Modify: `compat/forums/status.go`, `tests/feature/srv_status_test.go`, `oracle/corpus/forums/` (new cases)
- Modify: `oracle/harness/normalize.go` (date-only `YYYY-MM-DD` values become `"<date>"`), `oracle/harness/normalize_test.go`
- Modify: `docs/parity/M0a-followups.md` (mark each resolved item with its commit, and leave the rest with a target milestone)

**Interfaces:**
- `/srv/status` matches Rails for:
  - a bare `?cluster` (no `=`): Rack gives nil, so the response is `ok`;
  - `/srv/status.txt`: same as `/srv/status`;
  - a repeated `cluster=a&cluster=b`: Rails uses the last value;
  - `cluster[]=a`: Rails treats it as present (an array, which can't equal a string name), so the response is 500 "cluster name does not match" when a name is configured and 500 "cluster name not configured" otherwise.

  Before encoding any of these, check each against the live reference with curl and record the observed output in the test comments.

- [x] **Step 1: Write the failing tests**

- One Go test per behaviour above, each with `// parity:action:forums#status`.
- Corpus cases `srv-status-bare-cluster.yaml`, `srv-status-txt.yaml` and `srv-status-cluster-array.yaml` (the reference has no cluster name).
- `TestNormalizeJSONReplacesDateOnly`.

- [x] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./tests/feature/ -run SrvStatus -v && go test -count=1 ./oracle/harness/ -run DateOnly -v`. Expected: the new tests FAIL.

- [x] **Step 3: Implement the changes**

For `.txt`, register `/srv/status.txt` as a second route to the same handler. A route-level format parameter is not needed.

> **Ruling:** the live reference answers `/srv/status.txt` with 404, so Disgo registers no `.txt` route (checked with curl; recorded in the test comments).

- [x] **Step 4: Run the tests, then the oracle comparison**

Run: `go test -count=1 ./... && make ci-oracle`. Expected: PASS, with all cases passing (6 or more).

- [x] **Step 5: Commit**

```bash
git add compat tests oracle docs/parity/M0a-followups.md && git commit -s -m "fix: /srv/status Rails param edge cases; date-only normalization; follow-up ledger"
```

---

### Task 11: CI, `make ci`, refactor pass and M0b gate preparation

**Files:**
- Modify: `.github/workflows/ci.yml` with these jobs:
  - `test` runs both the default build and `-tags disgotest`.
  - `oracle` builds with precompiled assets, then runs `fixture basic` before `ci-oracle`.
  - `e2e` (needs `oracle`) uploads the Playwright report.
  - `cook-corpus-check` checks that `cook/corpus/*.jsonl` is unchanged by re-recording a 200-entry sample (`record -sample 200 -verify`).
  - `parity` needs `test`, `oracle` and `e2e`.
  - The benchmark is manual (`workflow_dispatch`), because shared CI runners make timing too noisy to block on. Record that in the workflow comment and in `docs/parity/bench-M0b.md`.
- Modify: `Makefile` (`ci` adds `-tags disgotest` tests; new `ci-e2e` and `bench` targets), `parity/gates/M0b.md` (spec §9 definition of done checklist, ending with `Signed-off-by:` left blank), `docs/superpowers/plans/README.md`
- Modify: `cmd/cookcorpus` (add `-sample N -verify`: re-record N entries chosen by a fixed seed, exit 1 on any difference)

**Interfaces:**
- `make ci`: vet, lint, `go test -race -json ./... > test.json` with pipefail, `go test -tags disgotest ./...`, then `go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json` (plus `-bench-json bench-results.json` if the file exists).

- [x] **Step 1: Write the workflow, the Makefile targets and the cookcorpus `-verify`; run locally**

Run: `make ci-oracle && make ci-e2e && make ci && go run ./cmd/cookcorpus record -in cook/corpus/inputs-generated.json -out cook/corpus/generated.jsonl -sample 200 -verify`
Expected: all exit 0. Run `actionlint` on the workflow and expect it clean.

- [x] **Step 2: Prove the gate refuses while work is unfinished**

Run: `go run ./cmd/parity gate M0b -test-json test.json -oracle-json oracle-results.json -bench-json bench-results.json`
Expected: refusal listing unticked plan boxes and the unsigned `parity/gates/M0b.md`.

- [x] **Step 3: Refactor pass and tick boxes**

1. Run the spec §9 definition of done: lint clean, file length and cyclomatic limits, no `TODO` without an issue, exported identifiers documented, ADRs 0005 (and 0003/0004 edits) current.
2. Regenerate `docs/parity/coverage-M0b.txt` with `make cover`; coverage must not fall below the M0a baseline in the shared packages.
3. Tick every box in this plan and every genuinely satisfied item in `parity/gates/M0b.md`. Leave `Signed-off-by:` blank.
4. Re-run the gate. Expected: refusal **only** for the missing sign-off, and no file writes.

- [x] **Step 4: Commit**

```bash
git add -A && git commit -s -m "chore: M0b CI, refactor pass and gate preparation"
```

#### Maintainer follow-up (after sign-off)

1. Sign `parity/gates/M0b.md`.
2. Run `go run ./cmd/parity gate M0b -test-json test.json -oracle-json oracle-results.json -bench-json bench-results.json`.
3. Commit, then run `git tag -a v0.2 -m "M0b"`.
