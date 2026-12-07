# M1: Anonymous Read-Only Forum Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An anonymous visitor can browse a seeded forum in the unmodified, rebranded Discourse Ember UI served entirely by Disgo. That covers the home page, the latest, top and category lists, the categories page, topic pages, public profiles and the about page, plus the crawler HTML for each. Every endpoint is proven against the reference and meets the performance floor.

**Architecture:**
- **Layers** (spec §6):
  - `compat/` presenters and controllers produce Discourse's wire format.
  - `domain/` holds the anonymous Guardian, topic queries, the topic view and user rules.
  - `store/` holds the SQL over the Discourse schema.
  - Generated site settings live in `domain/settings` (pure) with a `store/settings` provider.
  - The Ember build, CSS, locale bundles and static files are vendored from the pinned reference image, after a rebrand pass, and served by `compat/assets`.
- **Proof:** the harness gains an `html+preload` mode and a declared rebrand map, so full pages compare against the reference.
- **Performance:** the performance gate becomes **2× faster than the reference (blocking)** with a **10× target**, and both sides are measured inside the Docker network.

**Tech Stack:** Go 1.27, Laravel Go v0.2.0, PostgreSQL 18, Redis 7, pgx/v5 (tooling only), `golang.org/x/net/html`, Playwright 1.65.2, the reference Discourse at b69b9c02.

**Spec:** `docs/superpowers/specs/2026-12-05-disgo-port-design.md` (§3, §4, §6, §7, §9, §10 M1, §17)
**Research (exact Discourse file:line references; read the section named in each task):** `docs/superpowers/research/2026-12-06-m1-research.md`

## Global Constraints

- **Reference pin:** `b69b9c02e63f78d44c1598919081d0e6406abf4f`. Discourse source is at `_reference/discourse` (read-only).
- **Layering:** `domain/` imports neither `go.laravel.com/...`, nor `app/compat/...`, nor `app/store/...`. App code that bypasses Laravel Go gets an ADR (ADR 0004 lists the tooling exemptions).
- **Derived-file notice:** every `.go` file under `compat/` carries "Derived from Discourse … GPLv2". So does any other file ported from Discourse source.
- **Limits:** gocyclo ≤ 15; hand-written `.go` files ≤ 500 lines; `golangci-lint run` (and `--build-tags disgotest`) reports 0 issues.
- **Anonymous only:** no endpoint in M1 may reveal anything a logged-in user would see. Every M1 endpoint goes through `domain/guardian` with the anonymous principal.
- **Performance gate (spec §9, changed in Task 1):**
  - An endpoint passes only if `Disgo p95 × 2 ≤ reference p95 × 1.03` (5 runs, median). This blocks.
  - The **10× target** is reported for every endpoint.
  - An endpoint below 10× must have a profile entry with its DB time share in `bench/endpoints.yaml` (`profile:` field), or the gate refuses.
- **Rebranding:**
  - No user-facing "Discourse" string ships, with the protocol exceptions listed in `docs/branding-exceptions.md`.
  - Harness diffs apply the declared rebrand map (`oracle/rebrand.yaml`) to the reference's bodies only.
- **Fixtures:** M1 cases use `basic` (`disgo_fx_basic`), `anon` (`disgo_fx_anon`, built in Task 2) or `vol_small` (`disgo_vol_small`). All carry the M1 baseline from Task 2: plugins off, `has_login_hint=f`, `global_notice=''`, derived data refreshed.
- **Proof per endpoint:**
  - unit tests;
  - Go tests tagged `// parity:<unit id>`;
  - oracle corpus cases tagged with the unit (match, not mismatch);
  - for HTML endpoints, a Playwright check in Task 15.
- **Commits:** `git commit -s`, with no AI attribution or co-author lines.

## Review Focus

1. **A read-restricted category or topic reached by direct URL, page number, `post_ids[]` or `/posts.json`.** The response must be the same 404 the reference gives, and no body field may leak the content. Covered by `anon` cases in Tasks 9, 11 and 12.
2. **Pagination edges.** These are page past the end, page 0 vs 1, pinned topics at a page boundary, and `bumped_at` ties. List order must equal the reference's, including the tie order (Postgres plan dependent), or the case must document a deterministic tiebreak the reference also gets. Covered in Task 9.
3. **Setting-driven behaviour on the same request.** Examples: `login_required`, `hide_user_profiles_from_public`, `hide_new_user_profiles`, `detailed_404`, `show_category_definitions_in_topic_lists`. Changing a setting in a fixture must change Disgo's output exactly as the reference's changes. Each task with a setting-dependent branch adds a case with the setting flipped.
4. **Non-ASCII and HTML-special data in titles, usernames and category names.** The data must be escaped identically in JSON (including ` `) and in the preload's double-encoded values (`<\/`). Covered by `anon` fixture rows with `<script>`, ZWJ emoji and RTL text in Task 2; asserted in Tasks 8, 9 and 11.
5. **A request that makes the reference write to the database.** Profile views, topic views and request counters. Disgo must do the same visible writes, or the case must allowlist the table with a documented reason. Covered in Tasks 2, 6 and 12.

---

### Task 1: Performance gate (2× floor, 10× target), in-network measurement, quick mode, M0b follow-ups

**Files:**
- Modify: `oracle/bench/stats.go` (`Passes`, `Gate`), `oracle/bench/*_test.go`, `cmd/bench/main.go` (`-quick`, restart skip, report columns), `bench/endpoints.yaml` (per-endpoint `profile:`), `parity/evidence.go` / `parity/benchfresh.go` (profile requirement; N2 untracked files; N3 `--no-renames`)
- Create: `Dockerfile` (multi-stage Disgo image, default build), `oracle/docker-compose.yml` service `disgo-bench` (bench profile, port `127.0.0.1:8100:8000`, on the compose network), `docs/adr/0006-performance-gate.md`
- Modify: `oracle/htmlnorm/htmlnorm.go` (N4), `oracle/bin/volume` (N5), `oracle/discourse/bulk/disgo_volume.rb` (N1), spec §1, §3 and §9, `docs/parity/M0b-followups.md`, `Makefile` (`bench-quick`)

**Interfaces:**
- `func Passes(ref, disgo time.Duration) bool` returns `int64(disgo)*2*100 <= int64(ref)*103`.
- `func Speedup(ref, disgo time.Duration) float64`.
- `EndpointResult` gains `Speedup float64 \`json:"speedup"\`` and `Profile string \`json:"profile,omitempty"\`` (copied from `endpoints.yaml`).
- `Gate()` is true when the endpoint passes the 2× floor **and** (`Speedup ≥ 10` **or** `Profile != ""`).
- `cmd/bench -quick` means 3 runs, 8 s duration and 5 s warm-up, and writes `bench-quick.json`. The gate rejects quick results: they carry `"quick": true`, and `BenchFresh` refuses them.
- Restart skip: if the `disgo_bench` template and the fixture template are unchanged since the last run (compare `pg_database` OID plus a template-name file), skip the reset and restart.
- In-network: `cmd/bench -disgo` defaults to `http://localhost:8100`, the containerized Disgo behind the same Docker port-forward as the reference. The flag `-disgo-native` keeps the old native mode, labelled "native (biased)" in the report.

- [ ] **Step 1: Record the M0b follow-ups as the first commit**

Add these five items to `docs/parity/M0b-followups.md` under "Open → M1", in this commit only:
- **N1:** volume cooking lacks the `Post#cook` options (`omit_nofollow` for TL3, onebox).
- **N2:** `git describe --dirty` misses untracked `.go` files.
- **N3:** `--no-renames` is missing in `parity/benchfresh.go`.
- **N4:** htmlnorm document detection edge cases.
- **N5:** the volume name has no length cap (63-character identifier limit).

Run: `git add docs/parity/M0b-followups.md && git commit -s -m "docs: record M0b final re-review follow-ups"`

- [ ] **Step 2: Write the failing tests**

```go
func TestPassesRequires2x(t *testing.T) {          // 2× floor with the ±3% band
    if !Passes(1000, 515) { t.Fatal("2x within band must pass") }   // 515*2*100 = 103000 ≤ 1000*103
    if Passes(1000, 516)  { t.Fatal("just over 2x band must fail") }
}
func TestGateNeedsProfileBelow10x(t *testing.T) {
    r := EndpointResult{RefP95: 1000, DisgoP95: 400}           // 2.5× → floor ok
    if r.Gate() { t.Fatal("below 10x without profile must fail") }
    r.Profile = "db 70%: topic list query"; if !r.Gate() { t.Fatal("profiled must pass") }
    r2 := EndpointResult{RefP95: 1000, DisgoP95: 90}; if !r2.Gate() { t.Fatal("11x passes without profile") }
}
func TestBenchFreshRefusesQuick(t *testing.T)            { /* results with quick:true → refused */ }
func TestBenchFreshSeesUntrackedGoFiles(t *testing.T)    { /* temp repo, untracked x.go → dirty */ }   // N2
func TestBenchFreshRenameIntoBenchDocIsStale(t *testing.T) { /* git mv code.go docs/parity/bench-x.md → stale */ } // N3
func TestDocumentDetectionStrict(t *testing.T) { /* "<html-foo>" fragment; "<!-- c --><!doctype html>…" document */ } // N4
```

- [ ] **Step 3: Run them to verify they fail**

Run: `go test -count=1 ./oracle/bench/ ./parity/ ./oracle/htmlnorm/ -run 'Passes|Gate|Quick|Untracked|Rename|DocumentDetection' -v`
Expected: FAIL.

- [ ] **Step 4: Implement the gate, the containerized Disgo, quick mode, restart skip, N1–N5 and the spec change**

- **Spec changes:**
  - §1 item 1: "**At least 10× faster** than Discourse is the goal".
  - §9 per-endpoint rule: "Disgo p95 × 2 ≤ Discourse p95 (±3%), blocking; 10× is the target; endpoints below 10× must carry a profile (DB-time share and the dominant cost) in `bench/endpoints.yaml`".
  - §9 known bias: replace the M0b line with "both sides measured through the Docker network (ADR 0006)".
  - Headline targets: 10× throughput on read endpoints, ≤ 10% of the reference's RSS.
- **ADR 0006:** the 2× floor and 10× target, the user's decision of 2026-12-06, the in-network method and the profile rule.
- **N1:** pass `omit_nofollow` from the author's trust level to `PrettyText.cook` in the volume generator; cache per `(raw, omit_nofollow)`. Onebox stays deferred, noted in the ledger.
- **N5:** cap the volume name so that `disgo_vol_<name>_verify` is ≤ 63 characters.

- [ ] **Step 5: Run the tests, then a real benchmark**

Run:

```bash
go test -count=1 ./... && make bench-quick
docker compose -p disgo-oracle -f oracle/docker-compose.yml --profile bench up -d --build disgo-bench discourse-bench
go run ./cmd/bench -out bench-results.json -report docs/parity/bench-M1.md
```

Expected:
- the tests pass;
- quick mode finishes in under 2 minutes after boot;
- the full report shows `/srv/status` in-network with a speedup column and passes the 2× floor.

Record the in-network numbers alongside the M0b native ones in ADR 0006.

- [ ] **Step 6: Commit**

```bash
git add -A && git commit -s -m "feat: 2x performance floor with 10x target, in-network Disgo bench, quick mode; M0b follow-ups N1-N5"
```

---

### Task 2: M1 oracle baseline, edge-case `anon` fixture, derived-data refresh, harness `html+preload` mode, rebrand map

**Files:**
- Modify: `oracle/discourse/disgo-oracle/lib/seeder.rb`, `oracle/discourse/disgo-oracle/plugin.rb` (`POST /disgo-oracle/refresh-derived`), `oracle/bin/fixture`, `oracle/bin/volume` (apply the baseline after import)
- Create: `fixtures/_baseline.yaml` (merged into every fixture), `fixtures/anon.yaml`, `oracle/rebrand.yaml`, `oracle/harness/preload.go`, `oracle/harness/rebrand.go`
- Modify: `oracle/harness/case.go` (body modes `html+preload` and `js`), `oracle/harness/run.go`, `oracle/volatile.yaml`, `parity/milestones.yaml` (M1 `rules:`)
- Test: `oracle/harness/preload_test.go`, `oracle/harness/rebrand_test.go`

**Interfaces:**
- **Baseline** (research §0.2, §0.1):
  - `site_settings` values `f` for these 16 plugin settings: `chat_enabled`, `checklist_enabled`, `details_enabled`, `lazy_videos_enabled`, `discourse_local_dates_enabled`, `discourse_narrative_bot_enabled`, `presence_enabled`, `discourse_reactions_enabled`, `solved_enabled`, `discourse_templates_enabled`, `topic_voting_enabled`, `enable_markdown_footnotes`, `poll_enabled`, `spoiler_enabled`, `boards_enabled`, `enable_discourse_workflows`;
  - `has_login_hint=f`;
  - `global_notice=''`.
- **Seeder additions** (YAML keys):
  - `categories[].parent`, `categories[].read_restricted_groups: [staff]`;
  - topics: `pinned_globally`, `pinned`, `closed`, `archived`, `visible: false`, `deleted: true`;
  - posts: `post_type: whisper|small_action`, `hidden: true`, `deleted: true`;
  - `likes: [{user, topic, post_number}]`;
  - users: `hide_profile`, `active: false`, `trust_level: 0` with zero posts, `moderator: true`.
  - Seeder methods use model APIs as before, inside the existing transaction.
- **`POST /disgo-oracle/refresh-derived`:** runs `TopTopic.refresh!`, `CategoryFeaturedTopic.feature_topics`, `Category.update_stats` and `UserSummary`-related caches clear. Returns `{"refreshed":true}`. `oracle/bin/fixture` and `oracle/bin/volume` call it before snapshotting.
- **`fixtures/anon.yaml`** covers every Review Focus edge:
  - a restricted category `staff-only` plus a subcategory;
  - a globally pinned topic, a category-pinned topic, an unlisted topic, a deleted topic;
  - a topic with a whisper, a small action, a hidden post and a deleted post;
  - titles with `<script>`, a ZWJ emoji and RTL text;
  - a hidden-profile user, a TL0 user with no posts, an inactive user and a moderator.
- **Harness modes:**
  - `body: html+preload`: extract `<script id="data-preloaded">`, JSON-decode the outer object, JSON-decode each value and diff it as JSON with the key `preload:<key>`. Then compare the remaining document with `htmlnorm.Diff` after removing the script.
  - `body: js`: exact text after the rebrand map.
  - Volatile normalizers (applied to both sides):
    - the CSP nonce;
    - `discourse-track-view-session-id`;
    - the `X-Request-Id` and `X-Runtime` headers.
- **`oracle/rebrand.yaml`:** an ordered list of `{from, to}` literal replacements applied to **reference** bodies and header values before diffing. Start from the touch points in research §4: `Discourse` → `Disgo` in titles, opensearch, manifest, the generator meta and `powered_by`; the logo paths. Every entry needs a comment naming its source.
- **Side-effect allowlist** in `oracle/volatile.yaml`, `ignore_tables:`: `application_requests` (Redis-buffered counters, admin reports in M7). Every other anonymous write must match.
- **`parity/milestones.yaml` M1 `rules:`:** routes, actions and serializers named in research §1–§2 and §6, plus `site_setting:*` keys with `client: true`. Every rule must match at least one unit (`parity check` reports rules that match nothing).

- [ ] **Step 1: Write the failing tests**

```go
func TestPreloadModeDiffsEachKeyAsJSON(t *testing.T) {
    ref := `<html><body><script type="application/json" id="data-preloaded" data-preloaded="{&quot;site&quot;:&quot;{\&quot;a\&quot;:1}&quot;}"></script><p>x</p></body></html>`
    // … disgo identical except site a:2  →  exactly one difference at path "preload:site.$.a"
}
func TestPreloadModeComparesRestOfDocument(t *testing.T) { /* <p>x</p> vs <p>y</p> → body difference */ }
func TestRebrandAppliesOnlyToReference(t *testing.T)    { /* ref "Discourse Search", disgo "Disgo Search" → equal; disgo "Discourse" → difference */ }
func TestRebrandMapEntriesHaveSourceComment(t *testing.T) { /* every rebrand.yaml entry has a non-empty `source` */ }
```

The preload attribute format must be checked against the live reference HTML before encoding the test fixture (research §3: double-encoded values, `<\/` and ` ` escaping). Use the captured `/` HTML.

- [ ] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./oracle/harness/ -run 'Preload|Rebrand' -v`. Expected: FAIL.

- [ ] **Step 3: Implement the baseline, seeder, refresh endpoint, fixtures, harness modes, rebrand map and rules**

- [ ] **Step 4: Run the tests, then build the fixtures and check them**

Run:

```bash
go test -count=1 ./oracle/... ./parity/ -v
make oracle-up && oracle/bin/snapshot && oracle/bin/fixture basic && oracle/bin/fixture anon
oracle/bin/volume small --seed 1 --users 200 --topics 1000 --posts 10000
curl -s -o /dev/null -w '%{http_code} %header{x-discourse-route}\n' localhost:9292/            # after resetting disgo_ref from disgo_vol_small
curl -s localhost:9292/top.json | jq '.topic_list.topics | length'
go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json
```

Expected:
- `200 list/latest`;
- top topics greater than 0;
- `check` reports no rule that matches nothing.

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -s -m "feat: M1 oracle baseline, anon edge-case fixture, derived refresh, html+preload harness mode, rebrand map"
```

---

### Task 3: Site settings generator and provider

**Files:**
- Create: `cmd/gensettings/main.go` (reads `_reference/discourse/config/site_settings.yml` and every `plugins/*/config/settings.yml` in Discourse's plugin load order)
- Create (generated): `domain/settings/zz_generated.go`
- Create: `domain/settings/settings.go` (types, casting, client JSON, themeable split, upcoming changes), `store/settings/provider.go` (DB overrides from `site_settings`, upload id → URL)
- Test: `domain/settings/settings_test.go`, `tests/feature/settings_test.go`

**Interfaces:**
- `type Def struct { Name string; Type Type; Default string; LocaleDefaults map[string]string; Client, Hidden, Secret, Themeable bool; ListType string; Choices []string; Upcoming *Upcoming; Plugin string }`
- `var Defs []Def`: generated, in exact load order. This is the order of `siteSettings` keys after the leading `default_locale` (research §5).
- `type Values interface { Get(name string) (raw string, ok bool) }` is the DB override source.
- `func ClientJSON(defs []Def, v Values, uploads UploadURLs) ([]byte, error)`:
  - key order: `default_locale` first, then client defs in load order;
  - skips themeable settings;
  - typed values;
  - `upload` resolves to a URL; `uploaded_image_list` is joined with `|`.
- `func ThemeOverridesJSON(...) ([]byte, error)` builds the `themeSiteSettingOverrides` object.
- `func UpcomingChangesJSON(...) ([]byte, error)` builds the `upcomingChanges` preload. `stable` status means enabled unless overridden (research §0.2, §5).
- `func (s *Settings) Bool/String/Int(name string) …` are typed getters used across `domain/`.
- The generator runs in CI as a check: `go run ./cmd/gensettings -check` exits 1 if the generated file is stale.

- [ ] **Step 1: Write the failing tests**

```go
func TestClientJSONKeyOrderMatchesReference(t *testing.T) {
    // golden: testdata/site_settings_client_keys.txt — key list captured from the reference preload (basic fixture)
    got := keysInOrder(mustClientJSON(t, Defs, emptyValues{}, testUploads))
    assertEqualLines(t, golden("site_settings_client_keys.txt"), got)
}
func TestClientJSONSkipsThemeableAndTypesValues(t *testing.T) { /* search_experience absent; an int setting is a JSON number; a bool override "f" → false */ }
func TestUploadSettingResolvesToURL(t *testing.T)            { /* logo upload id -5 → "/images/discourse-logo-sketch.png" (then rebranded path in compat) */ }
func TestUpcomingStableEnabledByDefault(t *testing.T)        { /* boards_enabled upcoming stable → true unless DB override f */ }
func TestGeneratedFileIsCurrent(t *testing.T)                { /* run generator into temp, compare with zz_generated.go */ }
```

Capture the golden key list from the reference's `siteSettings` preload on the `basic` fixture. Script it under `oracle/bin/capture-settings-keys` and commit the script too.

- [ ] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./domain/settings/ -v`. Expected: FAIL.

- [ ] **Step 3: Implement the generator, domain settings and store provider**

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -count=1 ./domain/settings/ ./store/settings/ ./tests/feature/ -run Settings -v && go run ./cmd/gensettings -check`
Expected: PASS, and `-check` exits 0. A parity marker per site-setting unit is not required. Site-setting units become `tested` through a single table-driven test that iterates all client defs and tags each with `// parity:site_setting:<name>` through generated markers in `domain/settings/zz_markers_test.go`.

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -s -m "feat: generated site settings from core and plugin yml, typed provider, client JSON in reference order"
```

---

### Task 4: i18n — server strings and vendored client locale bundles

**Files:**
- Create: `domain/i18n/i18n.go` (YAML loader: `server.<locale>.yml` with fallbacks and pluralization; `T(locale, key, args)`), `cmd/vendorlocales/main.go`, `compat/locales/extra_locales.go` (controller), `vendor/locales/<locale>/{main,mf}.js` (generated, rebranded)
- Modify: `oracle/rebrand.yaml` (locale entries)
- Test: `domain/i18n/i18n_test.go`, `tests/feature/extra_locales_test.go`, `oracle/corpus/locales/*.yaml`

**Interfaces:**
- **Ruling, recorded in ADR 0007:** M1 **vendors** the reference's compiled `main` and `mf` bundles for every locale shipped in `config/locales` and applies the rebrand map. It does not generate them natively. This removes the need for a MessageFormat compiler or JS runtime in M1. Native generation, needed for admin translation overrides, is deferred to M7. `cmd/vendorlocales` fetches `/extra-locales/<digest>/<locale>/{main,mf}.js` from the reference for each locale. It runs against the `basic` fixture with the baseline.
- **Digest:** `sha1("3|" + js)` of the **served** (rebranded) content, as the reference computes it from its own content (research §4).
- **`GET /extra-locales/:digest/:locale/:bundle`** follows research §4:
  - 404 for an unknown bundle or locale;
  - 400 when the digest length is not 40;
  - `Cache-Control: max-age=31556952, public, immutable` only when the digest matches;
  - `Access-Control-Allow-Origin: *`;
  - `application/javascript`.
- **`domain/i18n.T`:** used for the server strings listed in research §4: filter titles, poster descriptions, error messages, `powered_by_html` and the manifest shortcut names. Strings are rebranded at load time through the same map.

- [ ] **Step 1: Write the failing tests**

```go
// parity:route:GET /extra-locales/:digest/:locale/:bundle
// parity:action:extra_locales#show
func TestExtraLocalesServesVendoredMainWithDigest(t *testing.T) { /* digest of vendored main.js → 200, immutable cache, JS content type */ }
// parity:action:extra_locales#show
func TestExtraLocalesBadDigestLength400(t *testing.T) {}
// parity:action:extra_locales#show
func TestExtraLocalesUnknownBundle404(t *testing.T) {}
func TestI18nFallbackAndPlural(t *testing.T) { /* de missing key → en; count 1 vs 2 */ }
func TestServerStringsRebranded(t *testing.T) { /* powered_by_html contains no "Discourse" */ }
```

Add corpus cases `extra-locales-main-en`, `extra-locales-mf-en`, `extra-locales-main-de`, `extra-locales-bad-bundle` and `extra-locales-bad-digest`. Use `body: js` on the reference's rebranded content, and write each case's request path with Disgo's digest. The reference ignores a non-matching digest except for caching, so compare `Cache-Control` only where both digests match. Otherwise exclude that header and record why in the case comment.

- [ ] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./domain/i18n/ ./tests/feature/ -run 'I18n|ExtraLocales|ServerStrings' -v`. Expected: FAIL.

- [ ] **Step 3: Implement the loader, the vendoring command, the rebrand entries and the controller; vendor all locales**

- [ ] **Step 4: Run the tests, then the oracle comparison**

Run: `go test -count=1 ./... && make ci-oracle`. Expected: PASS; the new cases pass.

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -s -m "feat: server i18n and vendored rebranded client locale bundles with extra-locales endpoint"
```

---

### Task 5: Anonymous Guardian, categories, `/site.json`, `/site/basic-info.json`

**Files:**
- Create: `domain/guardian/guardian.go`, `domain/guardian/anonymous.go` (research §7), `domain/category/category.go`, `store/categories/categories.go` (`secured` scope, all-categories cache), `compat/site/site.go`, `compat/site/serializer.go` (`SiteSerializer` anon branch), `compat/category/basic.go` (`BasicCategorySerializer`, `SiteCategorySerializer`)
- Test: `domain/guardian/anonymous_test.go`, `tests/feature/site_test.go`, `oracle/corpus/site/*.yaml`

**Interfaces:**
- `type Principal interface { Anonymous() bool; ... }`
- `func Anonymous(s *settings.Settings) Principal`
- `type Guardian struct{ ... }` with:
  - `CanSeeCategory(c category.Category) bool`
  - `AllowedCategoryIDs(all []category.Category) []int64`
  - `CanSeeTopic(t TopicFacts) bool`
  - `CanSeePost(p PostFacts) bool`
  - `CanSeeProfile(u UserFacts) bool`
  - `CanSeeUserActions(u UserFacts) bool`
  - `PublicCanSeeProfiles() bool`
  - `CanSearch() bool`
  - `LoginRequired() bool`

  Facts types are plain structs in `domain/`, filled by `store/`.
- `GET /site.json`:
  - the `SiteSerializer` anonymous branch, with the key set from research §2.5;
  - the `login_required` reduced hash;
  - the anonymous cache keyed by locale plus the `/site_json` MessageBus `last_id`, stored in Redis like the reference.
- `GET /site/basic-info.json`: research §2.5 key set.

- [ ] **Step 1: Write the failing tests**

```go
func TestAnonCannotSeeReadRestrictedCategory(t *testing.T) {}
func TestAnonCanSeeUnlistedTopicByDirectLinkButNotInLists(t *testing.T) {}   // CanSeeTopic true; listable false
func TestAnonCannotSeeWhisperDeletedOrHiddenPost(t *testing.T) {}
func TestHideNewUserProfilesHidesTL0WithoutPosts(t *testing.T) {}
// parity:route:GET /site
// parity:action:site#site
// parity:serializer:site_serializer
func TestSiteJSONAnonymousKeys(t *testing.T) {}
// parity:action:site#basic_info
func TestSiteBasicInfo(t *testing.T) {}
```

Corpus:
- `site-json-anon` (`basic`);
- `site-json-anon-restricted-hidden` (`anon`);
- `site-json-login-required` (`anon` plus a setting override; add a fixture variant `anon_login_required` or a per-case setting overlay; per-case overlays are preferred, so implement a `settings:` key on corpus cases, applied after the template reset on both sides through `/disgo-oracle/reset` + a site_settings upsert);
- `site-basic-info` (`basic`).

- [ ] **Step 2: Run them to verify they fail**

Run: `go test -count=1 ./domain/guardian/ ./tests/feature/ -run 'Anon|Site|Hide' -v`. Expected: FAIL.

- [ ] **Step 3: Implement Guardian, categories, site serializers and the per-case `settings:` overlay**

- [ ] **Step 4: Run the tests, then the oracle comparison**

Run: `go test -count=1 ./... && make ci-oracle`. Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add -A && git commit -s -m "feat: anonymous Guardian, categories store, /site.json and basic-info; per-case setting overlays"
```

---

### Task 6: Metadata and static endpoints

**Files:**
- Create: `compat/metadata/{manifest,opensearch}.go`, `compat/robots/robots.go`, `compat/static/{favicon,service_worker}.go`, `compat/session/csrf.go`, `compat/pageview/pageview.go`, `compat/avatars/{letter,user}.go`
- Test: `tests/feature/meta_test.go`, `oracle/corpus/meta/*.yaml`

**Interfaces** (research §1c, §1b):
- `/manifest.webmanifest` and `/manifest.json`
- `/opensearch.xml`
- `/robots.txt` (plus a `login_required` variant)
- `/favicon/proxied`
- `/service-worker.js`
- `/session/csrf`: `{"csrf":"…"}` plus the session cookie. The token is volatile and normalized in the harness.
- `POST /srv/pv`:
  - 204 on a same-origin request, otherwise 403, as in the reference;
  - with a `topic_id`, records a topic view exactly as `TopicViewItem.add` does.
- `/letter_avatar_proxy/:version/letter/:letter/:color/:size.png`: proxies the configured external system avatars URL, as the reference does. **Ruling:** behaviour must match, so proxy the same upstream. The privacy and rebrand concern is an ADR-tracked follow-up for M7. Corpus cases compare status and headers only (`body: none`), because the upstream bytes are network-dependent.
- `/user_avatar/:hostname/:username/:size/:version.png`: renders the blank avatar (`render_blank`) for unknown users, out-of-range sizes or no upload, exactly as the reference does (Ruling: corrected from an earlier "letter fallback" wording).

- [ ] **Step 1: Write a failing Go test per route, each with its `// parity:` markers, plus corpus cases**

Corpus cases:
- `manifest`, `manifest-json`, `opensearch`;
- `robots-txt`, `robots-txt-login-required` (setting overlay);
- `favicon-proxied`, `service-worker`;
- `session-csrf` (body JSON with the token normalized);
- `srv-pv-same-origin`, `srv-pv-cross-origin-403`, `srv-pv-topic-view` (`compare.db: true`; must match the `topic_views` write);
- `letter-avatar` (`body: none`).

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./tests/feature/ -run Meta -v`. Expected: FAIL.

- [ ] **Step 3: Implement**

- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS.

- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: manifest, opensearch, robots, favicon, service worker, csrf, page-view beacon, avatars"`

---

### Task 7: Vendored Ember build, CSS, theme JS, SVG sprite, highlight-js; asset serving

**Files:**
- Create: `cmd/vendorassets/main.go` (copies from the running pinned reference container), `vendor/ember/` (the manifest plus `public/assets/js/**`, with `.br`), `vendor/public/{images,fonts,javascripts}/`, `vendor/css/` (compiled CSS for theme −1, light-default and dark scheme 13, plugins off), `vendor/theme/` (theme −1 JS), `vendor/svg-sprite/`, `vendor/highlight-js/`
- Create: `compat/assets/{static,stylesheets,theme_javascripts,svg_sprite,highlight_js,ember_assets}.go`
- Create: `docs/adr/0008-vendored-frontend.md`
- Test: `tests/feature/assets_test.go`, `oracle/corpus/assets/*.yaml`

**Interfaces:**
- `func EmberAssets(manifestPath string) (*Ember, error)` loads `frontend/discourse/dist/manifest/manifest.json`.
- `(*Ember).ScriptChunks(entry string) []string` and `(*Ember).ImportMap() map[string]string` mirror `lib/ember_assets.rb` (research §3).
- Serving rules:
  - `/assets/*` uses `Accept-Encoding: br` negotiation (serving `.br`) with `Vary: accept-encoding` and `Cache-Control: max-age=31556952, public, immutable`.
  - `/images/*` and `/fonts/*` are static.
  - `/stylesheets/:name.:format`, `/theme-javascripts/:digest.:format`, `/svg-sprite/:hostname/svg-:theme_id-:version.js` and `/highlight-js/:hostname/:version.js` serve the vendored files. Headers match the reference: `immutable`, `Last-Modified`, content types.
- **Rebrand pass on vendored assets:** apply `oracle/rebrand.yaml` text entries to `.js` and `.css` only where the entry is marked `assets: true`. Brand images are replaced by Disgo images at the same paths, in `vendor/public/images` overrides. Digests in filenames are kept, because the Ember manifest references them. The pass must not change any `.js` byte the manifest integrity relies on: check for `integrity=` attributes, and if any exist, recompute them.
- **ADR 0008:** M1 vendors compiled CSS because SCSS compilation is M8. The CSS is valid only for the baseline settings; a setting change that affects CSS digests is unsupported until M8. Record the exact settings and plugins state.
- `cmd/vendorassets -check` verifies that the vendored manifest matches the pinned image (by `BUILD_INFO.json` `core_tree_hash`).

- [ ] **Step 1: Write the failing tests**

```go
// parity:action:stylesheets#show
func TestStylesheetServedImmutable(t *testing.T) {}
// parity:action:theme_javascripts#show
func TestThemeJavascriptServed(t *testing.T) {}
// parity:action:svg_sprite#show
func TestSVGSpriteServed(t *testing.T) {}
// parity:action:highlight_js#show
func TestHighlightJSServed(t *testing.T) {}
func TestAssetsBrotliNegotiation(t *testing.T) { /* Accept-Encoding: br → .br bytes + Content-Encoding br; without → raw */ }
func TestEmberScriptChunksMatchManifest(t *testing.T) { /* chunk list for "discourse" equals manifest's */ }
```

Corpus cases cover headers and status for each asset kind, with byte equality (`body: text`) for one stylesheet and one chunk.

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./tests/feature/ ./compat/assets/ -run 'Stylesheet|Theme|SVG|Highlight|Brotli|Ember' -v`. Expected: FAIL.

- [ ] **Step 3: Implement the vendoring command, vendor the files and implement serving**

The vendored tree size goes in the report. Large binaries are acceptable, but put `vendor/ember` behind `.gitattributes` `-diff` so diffs stay readable.

- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle && go run ./cmd/vendorassets -check`. Expected: PASS.

- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: vendored Ember build and compiled frontend assets with immutable serving (ADR 0008)"`

---

### Task 8: Bootstrap HTML, preload, minimal MessageBus, 404 page

**Files:**
- Create: `compat/layout/{application,head,preload,setup_data,csp,splash,noscript}.go` and `compat/layout/templates/*.html` (Go `html/template`, ported from `app/views/layouts/application.html.erb`, `_head.html.erb`, `common/_discourse_splash`, `common/_discourse_stylesheet`, `_plugin_js`; derived notices required)
- Create: `compat/messagebus/poll.go`, `store/messagebus/lastid.go`, `compat/exceptions/not_found.go`
- Test: `tests/feature/layout_test.go`, `tests/feature/messagebus_test.go`, `oracle/corpus/layout/*.yaml`

**Interfaces:**
- `func Render(w io.Writer, page Page) error`. `Page{ Title, Description, Canonical, ControllerPreload []PreloadEntry, Noscript template.HTML, BodyClasses, HeadExtra template.HTML, HTTPStatus int }`.
- **Preload:** the controller entries first, then the anonymous keys in order (research §1a): `site`, `siteSettings`, `themeSiteSettingOverrides`, `customHTML`, `banner`, `customEmoji`, `isReadOnly`, `isStaffWritesOnly`, `activatedThemes`, `upcomingChanges`. Values are double-encoded with `</` → `<\/` and ` ` escaping (research §3).
- **Headers** (research §3), with the CSP nonce generated per request: `X-Frame-Options`, `X-XSS-Protection`, `X-Content-Type-Options`, `X-Permitted-Cross-Domain-Policies`, `Referrer-Policy`, `X-Discourse-Route`, `Vary`, `Link` (markdown alternate), `Cross-Origin-Opener-Policy`, `Cache-Control: no-cache, no-store`, `Content-Security-Policy`, `X-Discourse-Cached: skip`, `X-Discourse-TrackView: 1`. `X-Discourse-*` names are protocol exceptions.
- **`POST /message-bus/:client_id/poll`** follows research §1d:
  - form-encoded `channel=last_id` pairs;
  - replies with a 200 `text/plain` chunked `__status` frame of last ids (0 when none);
  - the `[]|` framing;
  - `Dont-Chunk` means an immediate reply;
  - otherwise holds up to 25 s, configurable and 0 in tests.
- `store/messagebus.LastID(channel) int64` reads the Redis backlog id in the reference's key format. This is how `message_bus_last_id` and the `/site_json` sequence are computed.
- **404 HTML and the JSON `extras.html` body** follow research §2.3.

- [ ] **Step 1: Write the failing tests**

```go
func TestPreloadOrderControllerKeyFirst(t *testing.T) {}
func TestPreloadEscaping(t *testing.T) { /* value containing "</script>" and U+2028 encodes as reference */ }
func TestCSPNoncePerRequest(t *testing.T) {}
// parity:action:about#index   (HTML shell only; about JSON is Task 14)
func TestAboutHTMLShellBoots(t *testing.T) {}
func TestMessageBusPollStatusFrame(t *testing.T) { /* Dont-Chunk → [{"global_id":-1,"message_id":-1,"channel":"/__status","data":{...}}] | [] | */ }
// parity:action:exceptions#not_found
func TestNotFoundHTML(t *testing.T) {}
```

Corpus (`html+preload`, `basic`):
- `html-about`, `html-u-summary`, `html-404`;
- `mb-poll-anon-status` (`body: text`, `Dont-Chunk: 1`).

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./tests/feature/ -run 'Preload|CSP|AboutHTML|MessageBus|NotFound' -v`. Expected: FAIL.

- [ ] **Step 3: Implement the layout, preloader, MessageBus poll and 404**

- [ ] **Step 4: Run tests, the oracle comparison and a browser smoke check**

Run: `go test -count=1 ./... && make ci-oracle && make ci-e2e`.
Expected: PASS. Add one Playwright spec `disgo-boots.spec.ts` (project `disgo`, fixture `basic`): `/about` renders the app's header with no console errors. Browse at `http://localhost:8000`, not 127.0.0.1 (research §0.7).

- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: bootstrap HTML with preload, CSP, minimal MessageBus poll and 404 page"`

---

### Task 9: Topic lists (latest, top, category, anonymous `/new`)

**Files:**
- Create: `domain/topicquery/{query,pinned,ordering,period}.go`, `store/topics/list.go`, `compat/list/{controller,serializer,item,poster}.go` (`TopicListSerializer`, `TopicListItemSerializer`, `ListableTopicSerializer`, `TopicPosterSerializer`)
- Test: `domain/topicquery/*_test.go`, `tests/feature/list_test.go`, `oracle/corpus/list/*.yaml`

**Interfaces** (research §2.1):
- `func (q Query) Latest(ctx, opts Options) (List, error)`, `Top(ctx, period, opts)`, `Category(ctx, categoryID, filter, opts)`.
- `Options` holds `page`, `per_page` (default 30), `order`, `ascending`, `no_definitions`, `no_subcategories`, `before`, `bumped_before`, `status`, `min_posts`, `max_posts`. Validation matches `TopicQuery.validators` (400 on invalid).
- **Pinned prioritization**, exactly as the reference:
  - page 0 is (pinned + unpinned) cut to `per_page`;
  - page n is unpinned, offset by `page*per_page - len(pinned)`;
  - applied only to the default and activity orders.
- **`best_period_for`:** the anonymous fallback chain.
- `/top/<period>` returns a 301 to `/top.json?period=<p>`.
- **Category slug handling:**
  - a wrong slug returns a 301 to the canonical path;
  - an unknown category returns 404;
  - a restricted category returns 404 (403 with `detailed_404`).
- **Anonymous `/new` and `/unread`:** 403 JSON `not_logged_in`, 404 HTML.
- **HTML:** preload `topic_list` through Task 8's layout, plus `rel=next`, RSS alternates and og meta in `HeadExtra`.
- **SQL tie order:** for `bumped_at` ties, check the reference's actual query plan order on `vol_small`. If the tie order is not deterministic in the reference, add a case comment and a harness rule that compares those lists as multisets within equal-timestamp groups. Record it in the follow-up ledger.

- [ ] **Step 1: Write the failing tests**

- **Pure domain tests:** pinned page math, ordering mapping (`SORTABLE_MAPPING`), period fallback and options validation.
- **Feature tests,** each with `// parity:` markers: `action:list#latest`, `action:list#top`, `action:list#category_default`, `action:list#category_latest`, `action:list#category_none_latest`, `action:list#new`, and the matching routes and serializers.
- **Corpus, `vol_small`:**
  - `latest-json`, `latest-json-page-1`, `latest-json-page-2`;
  - `latest-order-views`, `latest-order-created-asc`;
  - `c-general-latest`, `c-category-page-1`;
  - `top-json-yearly`, `top-json-weekly`, `top-period-redirect`;
  - `html-latest-preload` (`html+preload`).
- **Corpus, `anon`:**
  - `c-staff-404`, `c-wrong-slug-301`;
  - `latest-excludes-unlisted`, `latest-pinned-globally-first`, `c-pinned-in-category`;
  - `c-subcategory-included`, `c-none-excludes-subcats`;
  - `new-json-403`, `new-html-404`;
  - `latest-login-required-403` (setting overlay);
  - `latest-show-definitions` (setting overlay `show_category_definitions_in_topic_lists=t`);
  - `latest-escaping` (the `<script>`, ZWJ and RTL titles).

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./domain/topicquery/ ./tests/feature/ -run 'List|Pinned|Period|Latest|Top|Category' -v`. Expected: FAIL.

- [ ] **Step 3: Implement the query, store and serializers, and the HTML list page**

- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS; every list case passes.

- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: anonymous topic lists (latest, top, category) with pinned paging and HTML preload"`


### Task 9b: Performance foundation (added after Task 9 benchmarks)

Task 9's quick benchmark measured Disgo **slower** than the reference on the topic lists: `/latest.json` 15.1 ms vs 10.7 ms, `/latest` HTML 50.9 ms vs 12.3 ms. Every later task builds on these paths, so they are fixed before Task 10.

**Files:**
- Create: `compat/anoncache/` (port of `lib/middleware/anonymous_cache.rb`), `store/settings/snapshot.go` (cached settings snapshot)
- Modify: the request settings and layout loaders, `store/categories`, `compat/list/*` (hot spots in `.superpowers/sdd/2026-12-06-m1-anonymous-read-only/perf-findings-T9.md`), `compat/list` search (rate limit plus statement timeout)
- Test: `compat/anoncache/*_test.go`, `tests/feature/perf_test.go`, `oracle/corpus/list/*` (cache headers)

**Interfaces:**
- **Settings snapshot:** loaded once per process and refreshed only when the `site_settings` DB fingerprint changes (one cheap query, as in `store/site/version.go`). A request reads the shared immutable snapshot, never a full reload. Every caller uses it, including `layout.Load`.
- **Anonymous cache:** port `Middleware::AnonymousCache` with its keying (path, query, `Accept`, mobile, locale, theme, and the cookie/header bypasses), store threshold, TTL, `X-Discourse-Cached` header values and Redis storage format. Only anonymous GET requests use it, and logged-in or session-bearing requests bypass it exactly as in the reference. Add corpus cases for `X-Discourse-Cached` (first request versus a repeat).
- **Hot spots:** fix every item in the findings file: duplicate settings loads, uncached `categories.ForLists`, per-row map rebuilds and linear scans, `/top` period counts, and `uniqueIDs`.
- **Search:** port `rate_limit_search!` (anonymous rate limit keyed by IP, with the same limits, 429 body and headers) and the keyword-search statement timeout.
- **Proof:** `make bench-quick` with `/latest.json`, `/c/<slug>/<id>/l/latest.json`, `/top.json`, `/latest` and `/site.json` must show **≥ 2×** p95 against the reference. Record the numbers in the task report. If any endpoint stays under 2×, stop and report it with a profile.

- [ ] **Step 1: Write failing tests** (settings snapshot reload on fingerprint change; anonymous cache hit and miss headers and bypass rules; search rate limit returns 429; no duplicate settings load per request, counted with a query counter in the `disgotest` build)
- [ ] **Step 2: Run them to verify they fail**
- [ ] **Step 3: Implement the snapshot, the anonymous cache, the hot-spot fixes and the search limits**
- [ ] **Step 4: Run `go test ./...` (both tags), lint, `make ci-oracle` and `make bench-quick`.** Expected: all pass, and every listed endpoint is at least 2× faster than the reference.
- [ ] **Step 5: Commit**

---

### Task 10: Categories page

**Files:**
- Create: `domain/categorylist/list.go`, `store/categories/featured.go`, `compat/categories/{controller,list_serializer,detailed_serializer}.go`
- Test: `tests/feature/categories_test.go`, `oracle/corpus/categories/*.yaml`

**Interfaces** (research §2.2):
- `CategoryList` with featured topics (`category_featured_topics` joined with secured topics, trimmed to `num_featured_topics`), subcategories and stats (`topics_day/week/month/year`; `topics_all_time` computed).
- Routes:
  - `/categories(.json)`; the HTML preloads `categories_list`, and the title is `Categories - <title>` when the homepage is not categories;
  - `/categories_and_latest`, `/categories_and_top`;
  - `/c/*path/subcategories`.

- [ ] **Step 1: Write the failing tests** (feature tests with markers for `action:categories#index`, `action:categories#categories_and_latest`, `action:categories#categories_and_top`, `serializer:category_list_serializer`, `serializer:category_detailed_serializer`). Corpus:
  - `vol_small`: `categories-json`, `categories-html-preload`, `categories-and-latest`;
  - `anon`: `categories-hides-restricted`, `categories-with-subcategories`, `categories-boxes-with-topics` (setting overlay).
- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./tests/feature/ -run Categories -v`. Expected: FAIL.
- [ ] **Step 3: Implement**
- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS.
- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: anonymous categories page with featured topics and subcategories"`

---

### Task 11: Topic view

**Files:**
- Create: `domain/topicview/{view,chunk,stream,timeline,suggested}.go`, `store/posts/stream.go`, `store/topics/view.go`, `compat/topics/{controller,view_serializer,details_serializer,posts_serializer}.go`, `compat/posts/{serializer,basic}.go`
- Test: `domain/topicview/*_test.go`, `tests/feature/topic_view_test.go`, `oracle/corpus/topic/*.yaml`

**Interfaces** (research §2.3):
- `TopicView`:
  - `CHUNK_SIZE = 20`;
  - anonymous post types: regular, moderator_action, small_action;
  - deleted and hidden posts filtered by Guardian;
  - `stream` holds all visible post ids;
  - `timeline_lookup`;
  - `post_number` and `page` handling;
  - `print` (1000 posts);
  - suggested topics, disabled when a next page exists.
- **`PostSerializer` anonymous branch:** enumerate all 46 `include_?` conditions in `app/serializers/post_serializer.rb` against `scope.anonymous?` and record the table in `compat/posts/README.md` as part of this task (research §2.3 TODO). A hidden post's `cooked` is replaced as in the reference. Cooked HTML is read from the database as is.
- Routes:
  - `/t/:slug/:id(.json)`, `/t/:id`, `/t/:slug/:id/:post_number`, `/t/:topic_id/:post_number`;
  - redirects: no slug, wrong slug, and a page past the end (301);
  - 404 with the `extras` body;
  - `/t/:id/posts.json` (`post_ids[]`, `post_number`+`asc`, `include_suggested`);
  - `/t/:id/post_ids.json`.
- `message_bus_last_id` comes from `store/messagebus.LastID("/topic/<id>")`.
- HTML preload key `topic_<id>`.
- **Side effect:** an HTML topic view with a referer or `?u=` creates an `incoming_links` row, as the reference does (`defer_add_incoming_link`).

- [ ] **Step 1: Write the failing tests**

- **Domain tests:** chunk math, stream filtering, timeline lookup, suggested selection.
  - **Ruling on suggested topics:** the reference mixes random topics. If the random part is not reproducible from the database state, compare suggested topics as a set with a documented harness rule, and record it in the ledger.
- **Feature tests** with markers for `action:topics#show`, `action:topics#posts`, `action:topics#post_ids` and the serializers.
- **Corpus, `vol_small`:**
  - `t-json`, `t-page-2`, `t-post-number-40`;
  - `t-posts-by-ids`, `t-posts-include-suggested`, `t-post-ids`;
  - `t-short-with-suggested`;
  - `t-no-slug-redirect`, `t-wrong-slug-redirect`, `t-page-past-end-301`;
  - `t-missing-404`;
  - `html-topic-preload`.
- **Corpus, `anon`:**
  - `t-unlisted-direct-ok`, `t-deleted-404`, `t-in-restricted-404`, `t-pm-404`;
  - `t-whisper-hidden`, `t-deleted-post-gap`, `t-hidden-post-cooked`, `t-small-action`;
  - `t-posts-ids-restricted-leak` (asking for `post_ids[]` of a restricted topic's posts must return what the reference returns);
  - `t-incoming-link` (`compare.db: true`, with a `Referer` header).

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./domain/topicview/ ./tests/feature/ -run 'TopicView|Topic|Posts|Stream|Timeline|Suggested' -v`. Expected: FAIL.
- [ ] **Step 3: Implement**
- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS.
- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: anonymous topic view with post stream, timeline, suggested topics and redirects"`

---

### Task 12: Public user profiles

**Files:**
- Create: `domain/users/{profile,visibility}.go`, `store/users/{users,summary,actions,profile_views}.go`, `compat/users/{show,card,summary,user_actions,serializers,hidden,inactive}.go`
- Test: `tests/feature/users_test.go`, `oracle/corpus/users/*.yaml`

**Interfaces** (research §2.4):
- Routes:
  - `/u/:username(.json)`, with HTML preload `user_<username>`;
  - `/u/:username/card.json`;
  - `/u/:username/summary(.json)`, with a 1-hour cache keyed like `summary_cache_key`;
  - `/u/:username/activity` (HTML);
  - `/user_actions.json` (`offset`, `username`, `filter`, `limit` with default 30 and maximum 100).
- **Visibility:** `HiddenProfileSerializer` and `InactiveUserSerializer` branches; `hide_user_profiles_from_public`, `hide_new_user_profiles`, `hide_profile` and `hide_user_activity_tab`.
- **Side effect:** a profile view records a `user_profile_views` row (`UserProfileView.add`, deferred in the reference). The harness compares DB effects after drain, so Disgo writes synchronously before the response or within drain.

- [ ] **Step 1: Write the failing tests** (markers for `action:users#show`, `action:users#show_card`, `action:users#summary`, `action:user_actions#index` and the serializers). Corpus:
  - `vol_small`: `u-json`, `u-card`, `u-summary`, `user-actions-4-5`, `user-actions-offset-30`, `html-u-preload`, `u-profile-view` (`compare.db: true`);
  - `anon`:
    - `u-hidden-profile`, `u-tl0-noposts-hidden`, `u-inactive-404`, `u-nobody-404`;
    - `u-hide-profiles-from-public`, `user-actions-hide-activity-tab` (both setting overlays);
    - `user-actions-excludes-restricted-category`;
    - `u-escaping` (non-ASCII and HTML-special username or name).
- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./tests/feature/ -run 'User|Profile|Summary|Actions' -v`. Expected: FAIL.
- [ ] **Step 3: Implement**
- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS.
- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: anonymous public user profiles, cards, summaries and activity"`

---

### Task 13: Crawler HTML views

**Files:**
- Create: `domain/crawler/detect.go`, `compat/layout/crawler.go`, `compat/layout/templates/crawler/*.html` (list, categories, topic, topic print, user and about, ported from the ERB templates in research §6, with derived notices)
- Modify: `compat/layout/noscript.go` (the same templates inside the Ember `<noscript>`)
- Test: `domain/crawler/detect_test.go`, `tests/feature/crawler_test.go`, `oracle/corpus/crawler/*.yaml`

**Interfaces:**
- `func IsCrawlerRequest(ua, via string, query url.Values, accept string, s *settings.Settings) bool` follows research §6. Plain curl counts as a crawler.
- Crawler responses set `X-Discourse-Crawler-View: true`, `X-Robots-Tag` on user pages and `Last-Modified` on topics.

- [ ] **Step 1: Write the failing tests** (detection table tests, feature tests). Corpus (`body: html`, `User-Agent: Googlebot/2.1`, `vol_small` and `anon`):
  - `crawl-home`, `crawl-categories`, `crawl-c-general`, `crawl-top`;
  - `crawl-topic`, `crawl-topic-page-2`, `crawl-topic-print`;
  - `crawl-user`, `crawl-escaped-fragment`;
  - `crawl-curl-ua`, `crawl-chrome-ua-not-crawler`;
  - `crawl-restricted-topic-404`.
- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./domain/crawler/ ./tests/feature/ -run Crawl -v`. Expected: FAIL.
- [ ] **Step 3: Implement**
- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS.
- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: crawler HTML views and noscript content"`

---

### Task 14: About page and detailed error pages

**Files:**
- Create: `compat/about/{controller,serializer}.go`, `store/stats/about.go`, `compat/exceptions/detailed.go`
- Modify: `oracle/corpus/about/about-json-negative.yaml` becomes a match case, `about-json.yaml` (units `route:GET /about`, `action:about#index`)
- Test: `tests/feature/about_test.go`

**Interfaces:**
- `AboutSerializer` (research §2.5): stats are relative to now. Fixture timestamps are fixed in the past, so the windowed counts are deterministic.
- **Ruling:** M1 needs no freeze-time endpoint. If a case still drifts, add the endpoint to the oracle plugin and a matching clock override in the Disgo test build.
- `detailed_404` on: a deleted topic returns 410, and a restricted resource returns 403 as `InvalidAccess`.

- [ ] **Step 1: Write the failing tests** (markers `action:about#index`, `serializer:about_serializer`). Corpus:
  - `about-json` (the former negative control, now `expect: match`);
  - `about-html` (`html+preload`);
  - `detailed-404-deleted-topic-410` (`anon` plus a setting overlay).
- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./tests/feature/ -run 'About|Detailed' -v`. Expected: FAIL.
- [ ] **Step 3: Implement**
- [ ] **Step 4: Run** `go test -count=1 ./... && make ci-oracle`. Expected: PASS. No negative control remains for `/about.json`. Add a new negative control (`expect: mismatch`) on a still-unported route, for example `GET /search.json`, so the harness self-check stays alive.
- [ ] **Step 5: Commit** `git add -A && git commit -s -m "feat: about page and detailed 404/410 pages; move negative control to an unported route"`

---

### Task 15: End-to-end proof, benchmarks, ported request specs, CI and M1 gate preparation

**Files:**
- Create: `e2e/specs/browse-parity.spec.ts`, `tests/ported/` (Go ports of the anonymous cases from `spec/requests/list_controller_spec.rb`, `topics_controller_spec.rb`, `users_controller_spec.rb` (show and summary), `categories_controller_spec.rb` (index), `site_controller_spec.rb` and `extra_locales_controller_spec.rb`, each with `// parity:spec:<path>` markers)
- Modify: `bench/endpoints.yaml`, `.github/workflows/ci.yml`, `Makefile`, `parity/gates/M1.md` (spec §9 definition-of-done checklist, `Signed-off-by:` blank), `docs/superpowers/plans/README.md`, `README.md`

**Interfaces:**
- **Playwright `browse-parity`**, projects `ref` and `disgo`, both at `http://localhost:<port>`, fixture `vol_small`:
  - the flow is home → category → topic (scroll to the end) → profile → activity → back;
  - each side's XHR URL set (method plus path, with digests normalized) must equal the reference's list in research §1b;
  - there must be no console errors;
  - a full-page screenshot per step goes into the report artifacts, with no visual diff gate in M1.
- **`bench/endpoints.yaml`** (fixture `vol_small`, in-network):
  - JSON: `/latest.json`, `/t/<id>.json`, `/site.json`, `/categories.json`, `/u/<user>.json`;
  - HTML: `/` and `/t/<slug>/<id>`;
  - each endpoint below 10× gets a `profile:` line written from a real profile. Capture DB time with Laravel Go's `QueryListener` in the `disgotest` build and expose it as an `X-Disgo-DB-Time` header that `cmd/bench` averages.
- **Ported specs:** each ported example asserts the same status and fields as the Ruby example. An example that needs a logged-in user is skipped with a `t.Skip("logged-in: M2")` line. Count those in the report; they don't count as ported.

- [ ] **Step 1: Write the Playwright parity spec, the ported specs and the benchmark entries; run locally**

Run: `make ci-oracle && make ci-e2e && make bench && make ci`
Expected:
- every target exits 0;
- every benchmark endpoint passes the 2× floor;
- every endpoint below 10× carries a `profile:`.

If an endpoint fails the 2× floor, **stop and report**. Don't loosen the rule; profile the endpoint and fix the code within this task.

- [ ] **Step 2: Prove the gate refuses while work is unfinished**

Run: `go run ./cmd/parity gate M1 -test-json test.json -oracle-json oracle-results.json -bench-json bench-results.json`
Expected: a refusal listing the unticked boxes, the unsigned `parity/gates/M1.md`, and any M1 unit not proven.

- [ ] **Step 3: Refactor pass, coverage and ticking**

1. Run the spec §9 definition of done.
2. Generate `docs/parity/coverage-M1.txt` with `make cover`; coverage must not fall below the M0b baseline in shared packages.
3. Tick every box in this plan and every satisfied item in `parity/gates/M1.md`. Leave `Signed-off-by:` blank.
4. Run the gate again. Expected: it refuses only for the missing sign-off and writes nothing. Every M1 unit is `proven`, `deferred` or `wontport` (each deferral carries a reason and an ADR).

- [ ] **Step 4: Commit**

```bash
git add -A && git commit -s -m "chore: M1 end-to-end proof, benchmarks, ported specs, CI and gate preparation"
```

#### Maintainer follow-up (after sign-off)

1. Sign `parity/gates/M1.md`.
2. Run `go run ./cmd/parity gate M1 -test-json test.json -oracle-json oracle-results.json -bench-json bench-results.json`.
3. Commit, then run `git tag -a v0.3 -m "M1"`.
