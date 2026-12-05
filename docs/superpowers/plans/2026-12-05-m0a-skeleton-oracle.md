# M0a: Skeleton, Oracle and Parity Tracker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the Disgo repo skeleton on Laravel Go, plus everything that proves later work. That means:
- a Discourse-compatible baseline schema;
- a pinned reference Discourse (the "oracle");
- a differential harness;
- a parity tracker that records and enforces milestone order.

The milestone ends with `/srv/status` proven identical to Discourse.

**Architecture:**
- **App:** a Laravel Go app (module `app`) at the repo root.
- **Layers:** the spec's layers; `domain/` must not import the framework, and a test enforces this.
- **Reference Discourse:** runs in docker at commit `b69b9c02`, with a test-only plugin that makes its background jobs run immediately.
- **Go tools:** `cmd/diffcheck` replays a request corpus against both apps and diffs the results. `cmd/parity` builds the unit inventory from the reference, computes evidence-backed status, and enforces milestone gates.

**Tech Stack:**
- Go 1.27+, Laravel Go (CLI 0.4.0, `go.laravel.com` pinned in `go.mod`);
- PostgreSQL 18 with pgvector, hstore, pg_trgm and unaccent; Redis 7;
- Docker Compose;
- `github.com/jackc/pgx/v5` (harness only) and `gopkg.in/yaml.v3`;
- golangci-lint, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-05-disgo-port-design.md` (§4, §6, §9, §10 M0a, §14, §17)

## Global Constraints

- License: GPLv2. Keep Discourse copyright notices in derived files. `README`/`COPYRIGHT.md` text: "Derived from Discourse (© Civilized Discourse Construction Kit, Inc.); not affiliated with or endorsed by it."
- No user-facing "Discourse" branding. Protocol identifiers that must keep the name are listed in `docs/branding-exceptions.md`.
- Reference pin: `github.com/discourse/discourse` @ `b69b9c02`. Never use a different commit in M0a.
- `domain/` imports neither `go.laravel.com/...`, nor `app/compat/...`, nor `app/store/...`.
- Each Laravel Go bypass (plain `net/http`, direct SQL/Redis in app code) gets an ADR in `docs/adr/`.
- Every commit carries a DCO `Signed-off-by:` line (`git commit -s`). No AI attribution or co-author lines.
- Go module name is `app`, as Laravel Go requires.
- PostgreSQL 18+ with extensions `hstore`, `pg_trgm`, `unaccent` and `vector`.
- Oracle ports: reference Discourse `127.0.0.1:9292`, Disgo `127.0.0.1:8000`, oracle Postgres `127.0.0.1:55432`, oracle Redis `127.0.0.1:56379`.
- Databases: template `disgo_snapshot`; per-run copies `disgo_ref` (Discourse) and `disgo_app` (Disgo).

## Review Focus

1. **Disgo started against an existing Discourse database** (the main adoption path). The baseline migration must be a no-op and must not fail on "relation already exists". Covered by a test in Task 3.
2. **`structure.sql` resets `search_path` to empty** (`set_config('search_path', '', false)`). After the baseline runs, unqualified framework queries on the same connection must still work. Covered by a test in Task 3.
3. **Corpus case or test marker naming a unit id that doesn't exist** (typo, or the unit was removed upstream). `parity check` must fail with the bad id named, not silently drop it. Covered by tests in Task 7.
4. **Negative-control case that unexpectedly matches** (for example, someone ports `/about.json` early). `diffcheck` must report it as a failure, because the control stopped proving anything. Covered by a test in Task 5.
5. **Re-running inventory on the same pin.** It must produce byte-identical files, with no churn and with human-set fields kept. Covered by a test in Task 6.

---

### Task 1: Toolchain, repo skeleton and open-source files

**Files:**
- Create: the Laravel Go app at the repo root (from `laravel new`), `.gitignore` additions, `LICENSE`, `NOTICE.md`, `COPYRIGHT.md`, `README.md`, `SECURITY.md`, `CONTRIBUTING.md`, `GOVERNANCE.md`, `CODE_OF_CONDUCT.md`, `docs/branding-exceptions.md`
- Create: `docs/adr/0001-record-architecture-decisions.md`, `docs/adr/0002-pin-laravel-go.md`, `docs/adr/0003-discourse-reference-pin.md`
- Create: `docs/superpowers/plans/README.md`, `Makefile`
- Delete: starter `models/user.go`, starter auth/user migrations, factories, the welcome handler/route and their tests (they collide with Discourse's `users` table and own `/`)

**Interfaces:**
- Produces: `make test` (`go test ./...`) and `make lint` (`golangci-lint run`); the module `app` with `bootstrap.Options()`, `routes.Web`, `routes.API`, `tests.New(t)`.

- [x] **Step 1: Install toolchain prerequisites**

Run: `brew upgrade go && brew install pgvector && go version`
Expected: `go version go1.27` or newer. If Go 1.27 isn't available, stop and report; Laravel Go requires it.

- [x] **Step 2: Generate the app and move it to the repo root**

Run `laravel new disgo --go` inside the scratchpad, then move its contents (dotfiles included) into `/Users/shaho/Desktop/Disgo`, keeping the existing `docs/` and `_reference/`. Then `git init -b main`.

- [x] **Step 3: Remove the starter user/auth/welcome code; keep the Vite/Inertia scaffolding (M13 needs it)**

Delete the starter user model, migrations, factories, welcome route, handler and tests. Remove any session-auth wiring in `bootstrap/app.go` that references the deleted user model. Keep `routes.Web`/`routes.API` as empty functions.

- [x] **Step 4: Verify the skeleton builds and its test suite runs empty**

Run: `createdb laravel 2>/dev/null; go build ./... && go test ./...`
Expected: build succeeds, and `go test` reports `ok` or `no test files` for every package with no failures.

- [x] **Step 5: Add the open-source and decision files**

- `LICENSE`: copy `_reference/discourse/LICENSE.txt` verbatim (GPLv2).
- `COPYRIGHT.md` and `README.md`: carry the derived-from sentence from Global Constraints. The README also states the pin, the 14-milestone roadmap from spec §10, and links to `PROGRESS.md`.
- `NOTICE.md`: GPLv2 §2(a) change summary ("Ported from Ruby/Ember to Go; rebranded; see git history").
- `CONTRIBUTING.md`: DCO (`git commit -s`), the parity workflow from spec §17 (pick a unit, mark it `in_progress` with a ticket, port it, tag tests with `// parity:<id>`, add corpus cases), and "one milestone open at a time".
- `SECURITY.md`: private disclosure address placeholder `security@<project-domain>`, and a 90-day disclosure policy.
- `GOVERNANCE.md`: spec §14 text.
- `CODE_OF_CONDUCT.md`: Contributor Covenant 2.1.
- `docs/branding-exceptions.md`: a table (identifier | why it must stay | spec ref) seeded with `X-Discourse-*` headers, `Discourse` JS globals, and the `/session/sso*` routes.
- ADR 0001: use Nygard ADRs.
- ADR 0002: pin the exact `go.laravel.com` version from `go.mod`, and the bypass rule.
- ADR 0003: reference pin `b69b9c02`, catch-up every 3 months.
- `docs/superpowers/plans/README.md`: a table (Milestone | Plan | State) with M0a → this file → `open`, and every other milestone `future`.
- `.gitignore`: add `_reference/`, `oracle/out/`, `test.json`, `oracle-results.json`.

- [x] **Step 6: Commit**

```bash
git add -A && git commit -s -m "chore: Laravel Go skeleton, license, governance and ADRs"
```

---

### Task 2: Layering rules enforced by test

**Files:**
- Create: `domain/doc.go`, `compat/doc.go`, `store/doc.go` (package docs stating each layer's rule from spec §6)
- Test: `tests/arch/layering_test.go`

**Interfaces:**
- Produces: `tests/arch` package. Later milestones add packages under `domain/` and are checked automatically.

- [x] **Step 1: Write the failing test**

```go
// tests/arch/layering_test.go
func TestDomainDoesNotImportFrameworkOrOuterLayers(t *testing.T) {
    deps := goListDeps(t, "app/domain/...") // runs `go list -deps -f '{{.ImportPath}}' app/domain/...` from repo root
    if len(deps) == 0 { t.Fatal("no domain packages found") }
    for _, d := range deps {
        for _, banned := range []string{"go.laravel.com", "app/compat", "app/store"} {
            if d == banned || strings.HasPrefix(d, banned+"/") {
                t.Errorf("domain depends on %s", d)
            }
        }
    }
}
```

- [x] **Step 2: Run it to verify it fails**

Run: `go test ./tests/arch/ -run TestDomainDoesNotImport -v`
Expected: FAIL with `no domain packages found` (or a go list error about the missing pattern).

- [x] **Step 3: Create the three `doc.go` package files**

- [x] **Step 4: Run it to verify it passes, then prove it bites**

Run: `go test ./tests/arch/ -v`. Expected: PASS.
Then temporarily add `import _ "go.laravel.com/web"` to `domain/doc.go` and re-run. Expected: FAIL naming `go.laravel.com/web`. Revert the import.

- [x] **Step 5: Commit**

```bash
git add domain compat store tests/arch && git commit -s -m "test: enforce domain layering"
```

---

### Task 3: Discourse baseline schema migration

**Files:**
- Create: `database/discourse/structure.sql` (copied verbatim from `_reference/discourse/db/structure.sql` at the pin), `database/discourse/discourse.go`
- Create: `database/migrations/2026_12_05_000000_discourse_baseline.go`
- Modify: `database/migrations/migrations.go` (register it)
- Test: `tests/feature/schema_test.go`

**Interfaces:**
- Produces:
  - `discourse.Structure string` (go:embed of `structure.sql`)
  - `discourse.TableNames() []string` (every `CREATE TABLE public.<name> (` in `Structure`, sorted)
  - `discourse.MigrationVersions() []string` (every version in the trailing `INSERT INTO "schema_migrations"`)
  - migration `discourseBaseline(ctx context.Context) error`, registered as `{Name: "2026_12_05_000000_discourse_baseline", Run: discourseBaseline}`

- [x] **Step 1: Write the failing tests**

```go
// tests/feature/schema_test.go  (package feature_test)
func TestBaselineCreatesEveryDiscourseTable(t *testing.T) {
    client := tests.New(t)
    got := publicTables(t, client.Context()) // db.Select[string] from information_schema.tables, BASE TABLE, schema public
    want := discourse.TableNames()
    if len(want) != 408 { t.Fatalf("reference has %d tables, spec says 408", len(want)) }
    assertSubset(t, want, got)                                  // every Discourse table exists
    assertSubset(t, without(got, want), frameworkTables)        // extras are framework-owned only
}

func TestBaselineRecordsDiscourseMigrationVersions(t *testing.T) {
    client := tests.New(t)
    n, _ := db.SelectOne[int64](client.Context(), "select count(*) from public.schema_migrations")
    if int(n) != len(discourse.MigrationVersions()) { t.Fatalf("got %d versions", n) }
}

func TestBaselineIsNoOpOnExistingDiscourseDatabase(t *testing.T) {
    client := tests.New(t)                                         // baseline already ran
    if err := migrations.DiscourseBaselineForTest(client.Context()); err != nil { t.Fatal(err) }
}

func TestSearchPathRestoredAfterBaseline(t *testing.T) {
    client := tests.New(t)
    p, _ := db.SelectOne[string](client.Context(), "show search_path")
    if !strings.Contains(p, "public") { t.Fatalf("search_path = %q", p) }
}
```

`frameworkTables` is a `[]string` in the test file. It starts empty; Step 4 fills it.

- [x] **Step 2: Run them to verify they fail**

Run: `go test ./tests/feature/ -run Baseline -v`
Expected: FAIL (`undefined: discourse.TableNames` / missing migration).

- [x] **Step 3: Implement the baseline**

- `discourse.go` holds the embed and the two parsers. Use regexes `(?m)^CREATE TABLE public\.(\w+) \(` and `\('(\d+)'\)` (versions are scanned only after the `INSERT INTO "schema_migrations"` line).
- `discourseBaseline`:
  1. If `select to_regclass('public.schema_migrations') is not null` is true **and** that table has rows, return nil. This is the existing-Discourse-database path.
  2. Otherwise run `db.Unprepared(ctx, discourse.Structure)`.
  3. Then run `select pg_catalog.set_config('search_path', '"$user", public', false)`.
- Export `DiscourseBaselineForTest = discourseBaseline` from an `export_test.go`-style file. The migrations package isn't a `_test` package, so export through a plain exported var named as above. That is acceptable for a migration.

- [x] **Step 4: Run the tests, then record the framework tables**

Run: `go test ./tests/feature/ -run Baseline -v`
Expected:
- Tests 2–4 PASS.
- Test 1 either PASSES or fails listing only Laravel Go's own tables, for example its migrations-tracking table. Copy exactly those names into `frameworkTables`, re-run, and expect PASS.
- If any listed table isn't clearly framework-owned, stop and report.

- [x] **Step 5: Commit**

```bash
git add database tests/feature/schema_test.go && git commit -s -m "feat: Discourse baseline schema migration"
```

---

### Task 4: Reference Discourse oracle (docker) with helper plugin

**Files:**
- Create: `oracle/docker-compose.yml`, `oracle/discourse/Dockerfile`, `oracle/discourse/disgo-oracle/plugin.rb`, `oracle/discourse/dump_routes.rb`
- Create: `oracle/bin/up`, `oracle/bin/snapshot`, `oracle/bin/dump-routes` (bash, `set -euo pipefail`)
- Modify: `Makefile` (targets `oracle-up`, `oracle-snapshot`, `oracle-routes`)

**Interfaces:**
- Produces:
  - reference Discourse answering on `http://127.0.0.1:9292`;
  - template database `disgo_snapshot` on `127.0.0.1:55432` (user `postgres`, password `disgo`);
  - `parity/sources/routes.json`, a JSON array of `{"verb","path","controller","action","engine"}` objects;
  - `GET /disgo-oracle/ping` on the reference, returning `{"oracle":true,"commit":"b69b9c02"}`.

- [x] **Step 1: Write the compose file and Dockerfile**

- Compose services:
  - `postgres`: `pgvector/pgvector:pg18`, `POSTGRES_PASSWORD=disgo`, port `55432:5432`.
  - `redis`: `redis:7`, port `56379:6379`.
  - `discourse`: build `oracle/discourse`, port `9292:3000`.
- Dockerfile:
  - `FROM discourse/base:release`. Record the resolved image digest in ADR 0003.
  - `git clone` Discourse and `git checkout b69b9c02`. Commit pinned via build arg `DISCOURSE_REF=b69b9c02`.
  - `bundle install` and `pnpm install`. Precompile assets only if production boot requires it.
  - Copy `disgo-oracle/` into `plugins/disgo-oracle`, and `dump_routes.rb` to `/disgo/dump_routes.rb`.
- Discourse environment:
  - `RAILS_ENV=production`, `DISCOURSE_HOSTNAME=localhost`, `DISCOURSE_DB_HOST=postgres`, `DISCOURSE_DB_NAME=disgo_ref`, `DISCOURSE_DB_USERNAME=postgres`, `DISCOURSE_DB_PASSWORD=disgo`
  - `DISCOURSE_REDIS_HOST=redis`, `DISCOURSE_DEVELOPER_EMAILS=admin@disgo.test`, a fixed `SECRET_KEY_BASE`, `DISGO_ORACLE=1`
- Entrypoint: `bin/rails db:migrate`, then the production web server (Pitchfork via `config/pitchfork.conf.rb`, listening on 3000).

- [x] **Step 2: Write the helper plugin**

`plugin.rb`, a Discourse plugin named `disgo-oracle`:
- Inside `after_initialize`, when `ENV["DISGO_ORACLE"] == "1"`, call `Jobs.run_immediately!`. Jobs then run inside the request, which satisfies spec §9 "queue draining" for the reference side.
- Append the route `get "/disgo-oracle/ping"`, which renders the JSON above.
- Do nothing when the env var is absent.

- [x] **Step 3: Write `oracle/bin/up` and boot the oracle**

`up` runs `docker compose up -d --build`, then polls `curl -fsS 127.0.0.1:9292/srv/status` until it returns `ok`, with a 15-minute timeout.
Run: `make oracle-up && curl -s 127.0.0.1:9292/srv/status && curl -s 127.0.0.1:9292/disgo-oracle/ping`
Expected: `ok` then `{"oracle":true,"commit":"b69b9c02"}`.

- [x] **Step 4: Write `oracle/bin/snapshot` and create the template database**

`snapshot`:
1. Stop the `discourse` service.
2. `DROP DATABASE IF EXISTS disgo_snapshot WITH (FORCE)`, then `CREATE DATABASE disgo_snapshot TEMPLATE disgo_ref`.
3. Start `discourse` again.

Run: `make oracle-snapshot && psql postgres://postgres:disgo@127.0.0.1:55432/disgo_snapshot -tAc "select count(*) from information_schema.tables where table_schema='public' and table_type='BASE TABLE'"`
Expected: `408` or more. Discourse adds no runtime tables, so a count other than 408 must be explained in ADR 0003.

- [x] **Step 5: Write the route dumper and generate `parity/sources/routes.json`**

`dump_routes.rb` walks `Rails.application.routes.routes` and, for mounted engines, each engine's `routes.routes`. It emits one object per route, stripping `(.:format)` and skipping internal Rails routes (`/rails/*`). Output is sorted by path, then verb.
Run: `make oracle-routes && jq length parity/sources/routes.json && jq -c '.[] | select(.path=="/srv/status")' parity/sources/routes.json`
Expected: a count above 2000, then `{"verb":"GET","path":"/srv/status","controller":"forums","action":"status","engine":""}`.

- [x] **Step 6: Commit**

```bash
git add oracle Makefile parity/sources/routes.json docs/adr/0003-discourse-reference-pin.md
git commit -s -m "feat: pinned reference Discourse oracle with helper plugin"
```

---

### Task 5: Differential harness (`cmd/diffcheck`)

**Files:**
- Create: `oracle/harness/case.go`, `normalize.go`, `idmap.go`, `dbdiff.go`, `run.go`; `cmd/diffcheck/main.go`
- Create: `oracle/volatile.yaml` (table → volatile columns; seed it with `users: [last_seen_at, updated_at]` and a `"*": [updated_at]` default), `oracle/idkeys.yaml` (JSON key → table; seed it with `topic_id: topics`, `post_id: posts`, `user_id: users`, `category_id: categories`)
- Test: `oracle/harness/normalize_test.go`, `idmap_test.go`, `run_test.go`

**Interfaces:**
- Produces (package `app/oracle/harness`):
  - `type Case struct { ID string; Units []string; Expect string /* "match" (default) | "mismatch" */; Request Request; Compare Compare }`
  - `type Request struct { Method, Path, Body string; Headers map[string]string }`
  - `type Compare struct { Status bool; Headers []string; Body string /* "json" | "text" | "none" */; DB bool }`
  - `func LoadCorpus(dir string) ([]Case, error)`: one YAML file per case under `oracle/corpus/<area>/`. Errors on duplicate ids or an empty `Units`.
  - `type IDMap struct{...}`; `func (m *IDMap) Learn(table string, newIDs []int64)` (sorted ascending, symbol `table#n` starting at 1); `func (m *IDMap) Symbol(table string, id int64) (string, bool)`
  - `func NormalizeJSON(raw []byte, ids *IDMap, idKeys map[string]string) (any, error)`
  - `type Difference struct { Path, Ref, Disgo string }`; `func DiffValues(ref, disgo any) []Difference`
  - `type Result struct { Case string; Units []string; Expect string; Pass bool; Differences []Difference }`
  - `func Run(ctx context.Context, cfg Config, cases []Case) ([]Result, error)`, with `Config{RefURL, DisgoURL, AdminPG string; Volatile map[string][]string; IDKeys map[string]string}`
- `cmd/diffcheck` flags: `-corpus oracle/corpus -ref http://127.0.0.1:9292 -disgo http://127.0.0.1:8000 -pg postgres://postgres:disgo@127.0.0.1:55432/postgres -out oracle-results.json`. It writes `[]Result` as JSON and exits 1 if any `Pass` is false.

- [x] **Step 1: Write the failing unit tests**

```go
func TestNormalizeJSONReplacesTimestampsAndSortsKeys(t *testing.T) {
    a, _ := NormalizeJSON([]byte(`{"b":1,"created_at":"2026-12-05T10:00:00.000Z"}`), &IDMap{}, nil)
    b, _ := NormalizeJSON([]byte(`{"created_at":"2027-01-01T00:00:00Z","b":1}`), &IDMap{}, nil)
    if d := DiffValues(a, b); len(d) != 0 { t.Fatalf("expected equal, got %v", d) }
}

func TestNormalizeJSONRewritesKnownIDKeys(t *testing.T) {
    m := &IDMap{}; m.Learn("topics", []int64{57, 42})          // 42 -> topics#1, 57 -> topics#2
    v, _ := NormalizeJSON([]byte(`{"topic_id":57,"id":57}`), m, map[string]string{"topic_id": "topics"})
    want := map[string]any{"topic_id": "topics#2", "id": float64(57)} // unlisted key untouched
    if d := DiffValues(v, want); len(d) != 0 { t.Fatal(d) }
}

func TestDiffValuesReportsJSONPath(t *testing.T) {
    d := DiffValues(map[string]any{"a": []any{1.0, 2.0}}, map[string]any{"a": []any{1.0, 3.0}})
    if len(d) != 1 || d[0].Path != "$.a[1]" { t.Fatalf("%+v", d) }
}

func TestNegativeControlThatMatchesFails(t *testing.T) {   // Review Focus 4
    r := judge(Case{ID: "x", Expect: "mismatch"}, nil)       // nil differences = the two sides matched
    if r.Pass { t.Fatal("a matching negative control must fail") }
}

func TestLoadCorpusRejectsDuplicateIDsAndMissingUnits(t *testing.T) { /* two fixtures under testdata/; assert both errors */ }
```

`judge(c Case, diffs []Difference) Result` is an unexported helper in `run.go`. It sets `Pass` to `len(diffs)==0` for `match` cases and `len(diffs)>0` for `mismatch` cases.

- [x] **Step 2: Run them to verify they fail**

Run: `go test ./oracle/harness/ -v`. Expected: FAIL (undefined symbols).

- [x] **Step 3: Implement the harness**

- Timestamps: replace any string matching `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$` with `"<time>"`.
- Id keys: rewrite only the keys listed in `idKeys`, and only when `IDMap` knows the value.
- `Run`:
  1. For each case, reset `disgo_ref` and `disgo_app` (`DROP DATABASE … WITH (FORCE)`, then `CREATE DATABASE … TEMPLATE disgo_snapshot`, through pgx on `AdminPG`).
  2. If `Compare.DB`, snapshot every table of both databases (rows ordered by primary key, volatile columns removed).
  3. Send the request to both apps.
  4. If `Compare.DB`, snapshot again, compute new or changed rows per table, `Learn` the new ids per side, rewrite them to symbols, and diff the change sets.
  5. Compare status, the listed headers, and the body as `json` (normalized) or `text` (exact).
- Prefix each difference's path with `status`, `header:<name>`, `body` or `db:<table>`.

- [x] **Step 4: Run the tests to verify they pass**

Run: `go test ./oracle/harness/ -v`. Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add oracle/harness oracle/volatile.yaml oracle/idkeys.yaml cmd/diffcheck
git commit -s -m "feat: differential harness with normalization, id matching and db diff"
```

---

### Task 6: Parity inventory (`cmd/parity inventory`)

**Files:**
- Create: `parity/unit.go`, `parity/milestones.go`, `parity/extract.go`, `parity/merge.go`, `cmd/parity/main.go`
- Create: `parity/milestones.yaml`, `parity/units/*.yaml` (generated)
- Test: `parity/extract_test.go`, `parity/merge_test.go`

**Interfaces:**
- Produces (package `app/parity`):
  - `type Kind string`, with constants `Route, Action, Serializer, Model, Job, ScheduledJob, SiteSetting, Migration, Spec, Plugin` (values `route`, `action`, `serializer`, `model`, `job`, `scheduled_job`, `site_setting`, `migration`, `spec`, `plugin`)
  - `type Status string`, with constants `Todo, InProgress, Ported, Deferred, WontPort, ChangedUpstream, RemovedUpstream` (values `todo`, `in_progress`, `ported`, `deferred`, `wontport`, `changed_upstream`, `removed_upstream`)
  - `type Source struct { Path string \`yaml:"path"\`; SHA256 string \`yaml:"sha256"\` }`
  - `type Unit struct { ID string; Kind Kind; Source Source; Milestone string; Status Status; Ticket, Disgo, Reason, ADR string }` (yaml tags in snake_case; empty fields omitted)
  - `func LoadUnits(dir string) ([]Unit, error)` / `func SaveUnits(dir string, us []Unit) error`: one file per kind, `parity/units/<kind>.yaml`, sorted by ID, deterministic output
  - `type Rule struct { Kind Kind; Match string /* path.Match glob on the part of ID after "<kind>:" */ }`
  - `type Milestone struct { ID, Title, State /* open|gated|future */, Plan, Tag string; Rules []Rule }`
  - `func LoadMilestones(path string) ([]Milestone, error)`: errors unless exactly one milestone is `open`
  - `func Assign(us []Unit, ms []Milestone) []Unit`: the first matching rule wins; no match gives `unassigned`
  - `func Extract(refRoot string, routesJSON io.Reader) ([]Unit, error)`
  - `func Merge(existing, fresh []Unit) []Unit`
- Unit id formats (these are fixed; later milestones rely on them):
  - `route:<VERB> <path>`, for example `route:GET /srv/status`
  - `action:<controller>#<action>`, for example `action:forums#status`. The source is `app/controllers/<controller>_controller.rb`.
  - `serializer:<path under app/serializers, no .rb>`, `model:<path under app/models, no .rb>`
  - `job:<path under app/jobs, no .rb>`. Jobs under `app/jobs/scheduled/` use the kind `scheduled_job`.
  - `site_setting:<key>`. The source SHA is the SHA-256 of that setting's YAML node re-marshaled, so a change to one setting flags only that setting.
  - `migration:<version>` (from `db/migrate` and `db/post_migrate`)
  - `spec:<path>` (for `spec/requests`, `spec/models`, `spec/services`, `spec/lib`, `spec/jobs`, `spec/serializers`)
  - `plugin:<dir under plugins/>`
- `parity/milestones.yaml`:
  - All milestones from spec §10 in order (M0a … M13), with tags: M0a `v0.1`, M0b `v0.2`, M1 `v0.3` … M10 `v0.12`, M11 `v1.0.0`, M12 `v1.1`, M13 `v1.2`.
  - M0a is `open`, with plan `docs/superpowers/plans/2026-12-05-m0a-skeleton-oracle.md` and rules `{kind: route, match: "GET /srv/status"}` and `{kind: action, match: "forums#status"}`.
  - All other milestones are `future`, with no rules yet. Each milestone's own plan adds them.

- [x] **Step 1: Write the failing tests**

```go
func TestExtractFindsSrvStatusRouteAndAction(t *testing.T) {
    us := mustExtract(t, "testdata/ref", "testdata/routes.json")   // tiny fake reference tree
    assertHas(t, us, "route:GET /srv/status", Route)
    assertHas(t, us, "action:forums#status", Action)
    assertHas(t, us, "scheduled_job:scheduled/about_stats", ScheduledJob) // from testdata/ref/app/jobs/scheduled/about_stats.rb
    assertHas(t, us, "site_setting:title", SiteSetting)
}

func TestMergeKeepsHumanFields(t *testing.T) {
    old := []Unit{{ID: "a", Source: Source{SHA256: "1"}, Status: Ported, Ticket: "#9", Disgo: "app/compat/x"}}
    got := Merge(old, []Unit{{ID: "a", Source: Source{SHA256: "1"}, Status: Todo}})
    if got[0].Status != Ported || got[0].Ticket != "#9" { t.Fatalf("%+v", got[0]) }
}
func TestMergeMarksChangedUpstreamOnlyIfWorkStarted(t *testing.T) { /* Ported+new sha -> ChangedUpstream; Todo+new sha -> Todo with new sha */ }
func TestMergeMarksRemovedUpstream(t *testing.T)                   { /* missing from fresh -> RemovedUpstream, record kept */ }
func TestMergeAddsNewUnitsAsTodo(t *testing.T)                     { /* new id -> Todo */ }

func TestInventoryIsIdempotent(t *testing.T) {                       // Review Focus 5
    dir := t.TempDir()
    runInventory(t, dir); first := readAll(t, dir)
    runInventory(t, dir); second := readAll(t, dir)
    if first != second { t.Fatal("second inventory run changed files") }
}
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test ./parity/ -v`. Expected: FAIL (undefined symbols).

- [x] **Step 3: Implement the extractors, merge, save/load, and `cmd/parity inventory -ref _reference/discourse -routes parity/sources/routes.json -units parity/units -milestones parity/milestones.yaml`**

The command order is extract → `Merge` with the existing units → `Assign` → `SaveUnits`.

- [x] **Step 4: Run the tests, then run the real inventory**

Run: `go test ./parity/ -v && go run ./cmd/parity inventory -ref _reference/discourse -routes parity/sources/routes.json -units parity/units -milestones parity/milestones.yaml && grep -c "^- id:" parity/units/serializer.yaml parity/units/scheduled_job.yaml parity/units/job.yaml`
Expected:
- Tests PASS.
- Serializer count is 246.
- `job` + `scheduled_job` together are about 250. Other job subfolders, such as `onceoff`, stay as `job`.
- Running the inventory a second time leaves `git status` clean.

- [x] **Step 5: Commit**

```bash
git add parity cmd/parity && git commit -s -m "feat: parity inventory of every unit to port"
```

---

### Task 7: Parity status, check, report and gate

**Files:**
- Create: `parity/evidence.go`, `parity/check.go`, `parity/report.go`, `parity/gate.go`; extend `cmd/parity/main.go`
- Create: `parity/gates/M0a.md`, `PROGRESS.md` (generated)
- Test: `parity/evidence_test.go`, `parity/check_test.go`, `parity/report_test.go`, `parity/gate_test.go`

**Interfaces:**
- Consumes: Task 6 types; Task 5 `[]harness.Result` JSON.
- Produces:
  - `type Evidence struct { Tested, Proven map[string]bool; Markers map[string][]string /* unit id -> test names */; CaseUnits map[string][]string /* unit id -> case ids */ }`
  - `func ScanMarkers(repoRoot string) (map[string][]string, error)`: finds `// parity:<unit id>` comment lines directly above `func TestXxx(`. Keys use the test identity `<import path>.<TestName>`, where the import path is `app/<dir>`.
  - `func LoadEvidence(repoRoot, testJSON, oracleJSON string) (Evidence, error)`:
    - `Tested[id]` is true when at least one marked test has a `"Action":"pass"` event in the `go test -json` output.
    - `Proven[id]` is true when `Tested[id]` is true and at least one `match` case lists the unit and all such cases passed. Negative controls never prove.
  - `func Effective(u Unit, ev Evidence) string`:
    - `deferred`, `wontport`, `changed_upstream` and `removed_upstream` are returned as they are.
    - Otherwise: `proven` if the status is `ported` and `Proven`; `tested` if `ported` and `Tested`; `ported (untested)` if `ported`; else the raw status.
  - `type Problem struct { UnitID, Msg string }`
  - `func Check(us []Unit, ms []Milestone, ev Evidence, repoRoot string) []Problem`
  - `func Report(us []Unit, ms []Milestone, ev Evidence) string`: the deterministic `PROGRESS.md` content
  - `func Gate(id string, us []Unit, ms []Milestone, ev Evidence, repoRoot string) (next []Milestone, report string, err error)`
- CLI:
  - `parity report -test-json test.json -oracle-json oracle-results.json -write`: writes `PROGRESS.md`
  - `parity check …same flags`: exits 1 on problems or a stale `PROGRESS.md`
  - `parity gate M0a …same flags`: on success rewrites `milestones.yaml` (M0a `gated`, M0b `open`), writes `docs/parity/M0a.md`, updates `docs/superpowers/plans/README.md`, and prints `git tag -s v0.1 -m "M0a"`

- [x] **Step 1: Write the failing tests**

```go
func TestCheckFailsOnUnknownMarkerAndCaseUnitIDs(t *testing.T) {          // Review Focus 3
    ev := Evidence{Markers: map[string][]string{"route:GET /nope": {"app/x.TestA"}},
                   CaseUnits: map[string][]string{"route:GET /typo": {"c1"}}}
    ps := Check(nil, oneOpen("M0a"), ev, t.TempDir())
    assertProblem(t, ps, "route:GET /nope", "unknown unit id")
    assertProblem(t, ps, "route:GET /typo", "unknown unit id")
}
func TestCheckFailsWhenFutureMilestoneHasWork(t *testing.T)    { /* unit in future M1 with Status InProgress -> problem "milestone M1 is not open" */ }
func TestCheckFailsInProgressWithoutTicket(t *testing.T)       { /* -> problem "in_progress requires ticket" */ }
func TestCheckFailsDeferredWithoutReasonOrADR(t *testing.T)    { /* -> problem "deferred requires reason and adr" */ }
func TestCheckFailsWhenOpenMilestonePlanMissing(t *testing.T)  { /* Plan path absent -> problem "plan file missing" */ }

func TestEffectiveCapsClaimByEvidence(t *testing.T) {
    u := Unit{ID: "a", Status: Ported}
    if got := Effective(u, Evidence{}); got != "ported (untested)" { t.Fatal(got) }
    if got := Effective(u, Evidence{Tested: set("a")}); got != "tested" { t.Fatal(got) }
    if got := Effective(u, Evidence{Tested: set("a"), Proven: set("a")}); got != "proven" { t.Fatal(got) }
}

func TestReportIsDeterministic(t *testing.T) { /* same inputs twice -> identical string; contains "| M0a | open |" */ }

func TestGateRefusesWithUncheckedPlanBox(t *testing.T)   { /* plan file with "- [ ]" -> error mentioning "unchecked" */ }
func TestGateRefusesUnprovenUnit(t *testing.T)           { /* ported but not Proven -> error naming the unit */ }
func TestGateRefusesUnsignedRefactorChecklist(t *testing.T) { /* parity/gates/M0a.md lacking "Signed-off-by:" -> error */ }
func TestGateOpensNextMilestone(t *testing.T)            { /* all satisfied -> M0a gated, M0b open, exactly one open */ }
```

- [x] **Step 2: Run them to verify they fail**

Run: `go test ./parity/ -v`. Expected: FAIL (undefined symbols).

- [x] **Step 3: Implement evidence, check, report, gate and the CLI subcommands**

`PROGRESS.md` layout:
1. A title and a "generated by `parity report`, do not edit" note.
2. The open milestone with its plan link.
3. A table `| Milestone | State | Units | todo | in progress | ported | tested | proven | deferred/wontport |` with rows in milestone order and a final `unassigned` row.
4. A per-kind table with the same columns.

No timestamps, so the freshness check is stable. `parity/gates/M0a.md` is the spec §9 refactor definition of done as a checklist, ending with `Signed-off-by:` (left blank until Task 9).

- [x] **Step 4: Run the tests to verify they pass**

Run: `go test ./parity/ -v`. Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add parity cmd/parity && git commit -s -m "feat: parity evidence, check, report and gate"
```

---

### Task 8: `/srv/status` ported and proven, `/about.json` as negative control

**Files:**
- Create: `compat/forums/status.go`, `routes/bare.go`
- Modify: `bootstrap/app.go` (`Routes.Bare: routes.Bare`), `services/services.go` (field `ClusterName string` from `env.String("DISGO_CLUSTER_NAME", "")`)
- Create: `oracle/corpus/forums/srv-status.yaml`, `srv-status-cluster-unset.yaml`, `oracle/corpus/about/about-json-negative.yaml`
- Modify: `parity/units/route.yaml`, `parity/units/action.yaml` (status → `ported`, `disgo: app/compat/forums`)
- Test: `tests/feature/srv_status_test.go`

**Interfaces:**
- Consumes: `services.From(r).ClusterName`; the harness `Case` YAML format (Task 5); unit ids (Task 6).
- Produces: `func Status(r *web.Request) *web.Response` in package `app/compat/forums`; `func Bare(route *routing.Router, cfg *config.Config)` registering `route.Get("/srv/status", forums.Status)`.

- [x] **Step 1: Write the failing tests**

```go
// parity:route:GET /srv/status
// parity:action:forums#status
func TestSrvStatusReturnsOK(t *testing.T) {
    tests.New(t).Get("/srv/status").AssertOK().AssertSee("ok").
        AssertHeader("Content-Type", "text/plain; charset=utf-8")
}

// parity:action:forums#status
func TestSrvStatusClusterNotConfigured(t *testing.T) {
    tests.New(t, laraveltest.Env(map[string]string{"DISGO_CLUSTER_NAME": ""})).
        Get("/srv/status?cluster=a").AssertStatus(500).AssertSee("cluster name not configured")
}

// parity:action:forums#status
func TestSrvStatusClusterMismatch(t *testing.T) {
    tests.New(t, laraveltest.Env(map[string]string{"DISGO_CLUSTER_NAME": "b"})).
        Get("/srv/status?cluster=a").AssertStatus(500).AssertSee("cluster name does not match")
}
```

These strings mirror `ForumsController#status` in `_reference/discourse/app/controllers/forums_controller.rb:11-21`.

- [x] **Step 2: Run them to verify they fail**

Run: `go test ./tests/feature/ -run SrvStatus -v`. Expected: FAIL (404).

- [x] **Step 3: Implement `forums.Status` and the bare route; set the Content-Type explicitly if Laravel Go's default differs**

- [x] **Step 4: Run the tests to verify they pass**

Run: `go test ./tests/feature/ -run SrvStatus -v`. Expected: PASS.

- [x] **Step 5: Write the corpus cases**

- `srv-status.yaml`: `units: ["route:GET /srv/status", "action:forums#status"]`, `GET /srv/status`, compare `status`, header `Content-Type`, body `text`.
- `srv-status-cluster-unset.yaml`: the same with `?cluster=a` (the oracle sets no cluster name, so both sides should return 500 "cluster name not configured").
- `about-json-negative.yaml`: `units: ["route:GET /about"]`, `expect: mismatch`, `GET /about.json`, compare `status` and body `json`.

- [x] **Step 6: Prove against the oracle**

Run:

```bash
make oracle-up
go run . migrate --force   # with DATABASE_URL=postgres://postgres:disgo@127.0.0.1:55432/disgo_app (baseline no-ops on the snapshot copy)
DATABASE_URL=postgres://postgres:disgo@127.0.0.1:55432/disgo_app SERVER_PORT=8000 QUEUE_CONNECTION=sync go run . &   # sync queue = Disgo-side drain until M1 adds a drain endpoint
go run ./cmd/diffcheck -out oracle-results.json
```

Expected: all three cases `Pass: true`, exit 0. The `/about.json` case passes *because* the harness detected a mismatch.

- [x] **Step 7: Mark the units ported and refresh the report**

Run: `go test -json ./... > test.json; go run ./cmd/parity report -test-json test.json -oracle-json oracle-results.json -write && grep "M0a" PROGRESS.md`
Expected: the M0a row shows 2 units, both `proven`.

- [x] **Step 8: Commit**

```bash
git add compat routes bootstrap services oracle/corpus tests/feature/srv_status_test.go parity/units PROGRESS.md
git commit -s -m "feat: port /srv/status, proven against reference Discourse"
```

---

### Task 9: CI, `make ci`, and the M0a gate

**Files:**
- Create: `.github/workflows/ci.yml`, `.golangci.yml`
- Modify: `Makefile` (targets `ci`, `ci-oracle`)
- Modify: `parity/gates/M0a.md` (sign-off), this plan (all boxes ticked)

**Interfaces:**
- Consumes: every command above.
- Produces:
  - `make ci`: `go vet ./... && golangci-lint run && go test -race -json ./... > test.json && go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json`
  - `make ci-oracle`: oracle up, Disgo up, `diffcheck`
  - workflow jobs `test` (service `pgvector/pgvector:pg18`), `oracle` (builds the reference image with the docker layer cache and uploads `oracle-results.json`) and `parity` (needs both, downloads the artifacts, runs `parity check`)

- [x] **Step 1: Write `.golangci.yml`**

Enable `govet`, `staticcheck`, `errcheck`, `gocyclo` (`min-complexity: 15`, per spec §9) and `dupl`.

- [x] **Step 2: Write the workflow and Makefile targets; run locally**

Run: `make ci-oracle && make ci`
Expected: exit 0; `parity check` prints no problems.

- [x] **Step 3: Prove the gate refuses while work is unfinished**

Run: `go run ./cmd/parity gate M0a -test-json test.json -oracle-json oracle-results.json`
Expected: error listing the unchecked boxes in this plan (Task 9 boxes) and the unsigned `parity/gates/M0a.md`.

- [x] **Step 4: Refactor pass and ticking**

Run the spec §9 definition of done: lint clean, no `TODO` without an issue, `dupl` clean, exported identifiers documented, ADRs current. Fill `parity/gates/M0a.md` (every item ticked, `Signed-off-by:` left blank) and tick every box in this plan.

#### Maintainer follow-up (after sign-off)

These steps need the maintainer and cannot happen before the gate runs.

1. Add `Signed-off-by: <maintainer>` to `parity/gates/M0a.md`.
2. Run the gate: `go run ./cmd/parity gate M0a -test-json test.json -oracle-json oracle-results.json && go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json`. Expected:
   - The gate succeeds and writes `docs/parity/M0a.md`, `PROGRESS.md`, `docs/superpowers/plans/README.md` and `milestones.yaml`.
   - `milestones.yaml` shows M0a `gated` and M0b `open`.
   - It prints `git tag -s v0.1 -m "M0a"`.
   - The follow-up `check` fails with "plan file missing" for M0b. That is correct: the M0b plan must be written next.
3. Commit and tag:

   ```bash
   git add -A && git commit -s -m "chore: CI and M0a gate"
   git tag -s v0.1 -m "M0a"
   ```
