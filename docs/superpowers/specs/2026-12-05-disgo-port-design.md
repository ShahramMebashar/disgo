# Disgo: an open-source Go port of Discourse (Laravel Go): Design

- Date: 2026-12-05 (rev. 2, after critique)
- Reference upstream: `github.com/discourse/discourse` @ `b69b9c02` (2026-12-04), cloned at `_reference/discourse`
- Target framework: Laravel Go (`go.laravel.com`), beta, Go 1.27+

## 1. Intent

Disgo is a new **open-source forum project**: a full port of Discourse (core plus bundled plugins) to Go on Laravel Go, released under its own name. It's for anyone who would otherwise run Discourse.

Why it exists:
1. **Faster:** **at least 10× faster** than Discourse is the goal, with lower latency and higher throughput than Ruby/Rails (the blocking floor is 2×; see §9 and ADR 0006).
2. **Cheaper to host:** one Go binary plus a short list of dependencies (§4), instead of Pitchfork, Sidekiq and V8. It should run comfortably on a small VPS.
3. **Its own product:** an independent codebase that can go beyond Discourse, including a new frontend in the end.

**Reasons to adopt Disgo before it has its own UI (M13):**
- **Easy install:** one command on a small VPS.
- **Published benchmarks:** from M1 on, every release publishes benchmark numbers against Discourse.
- **API guarantee:** the Discourse HTTP API and DiscourseConnect keep working, so existing bots, integrations and SSO setups carry over.
- **Migration path:** an existing Discourse database within the supported version window runs on Disgo without conversion (§12).

Every step is built, tested, proven against real Discourse, refactored, and only then built upon. Each milestone has to be finished before the next one starts.

## 2. Scale (measured on the reference commit)

| Area | Size |
|---|---|
| Core Ruby (`app/`, `lib/`) | ~260k LOC: 315 models, 173 controllers, 246 serializers, 274 services, 250 jobs, 1,114 lib files |
| Routes | `config/routes.rb`, 2,147 lines |
| Schema | 408 tables (`db/structure.sql`), 1,801 migrations plus 41 post-migrations |
| Site settings | `config/site_settings.yml`, 5,147 lines |
| Frontend (Ember, `frontend/`) | ~392k LOC |
| Bundled plugins | 47 plugins, ~292k Ruby LOC plus ~239k JS LOC |
| Tests | 2,122 spec files; 134 request-spec files; 269 system specs |

The project is over a million lines, so the plan has to let many contributors work in parallel. §14 covers how.

## 3. Goals, non-goals, anti-goals

**Goals**
- Full functional parity with Discourse core **plus its default-enabled plugins** by 1.0. The remaining bundled plugins follow after 1.0.
- **Discourse-database compatibility** within a published version window (§12).
- **Public API compatibility:** Discourse's HTTP API (API keys, user API keys, webhooks) and DiscourseConnect SSO, both treated as guaranteed contracts.
- Wire compatibility with the Discourse Ember frontend (rebranded) until that frontend is replaced.
- At least 2× faster than Discourse on every endpoint (blocking floor), with 10× as the goal and published headline targets (§9, ADR 0006).
- Each milestone is usable on a staging or demo install, and tagged as a release.
- A healthy open-source project (§14).

**Non-goals**
- Running Discourse's Ruby plugins or Ruby themes' server code. Plugins are ported, not loaded.
- Byte-identical HTML anywhere. The match is on normalized HTML (§9).
- Multisite (several forums per process). Disgo is one forum per install.
- Running alongside a live Discourse on a shared database.

**Anti-goals** (failure even if the code "works")
- Silent behavior drift from Discourse that no test or diff catches.
- A big-bang release, or long stretches with nothing runnable.
- Ending up slower or heavier than Discourse.
- Business logic shaped by Rails serializers or tangled into Laravel Go internals.
- Presenting Disgo as Discourse, or as affiliated with it.
- Shipping known security gaps, or treating security as a single milestone.

## 4. Constraints

**License and naming**
- Discourse is GPLv2, and Disgo is a derivative work, so Disgo is **GPLv2**.
- Keep Discourse's copyright notices in derived files.
- **GPLv2 §2(a):** files that are modified carry prominent notices of the change. This covers the vendored Ember code, and `NOTICE.md` summarizes the changes.
- `README` and `COPYRIGHT.md` say: "Derived from Discourse (© Civilized Discourse Construction Kit, Inc.); not affiliated with or endorsed by it."
- **Rebranding:** no user-facing Discourse name, logos or default copy ship anywhere. Identifiers the wire protocol needs (`Discourse` JS globals, `X-Discourse-*` headers, `/session/sso*` DiscourseConnect routes) stay, and each is listed in `docs/branding-exceptions.md`.

**Framework**
- Laravel Go is pre-1.0. Pin an exact version and keep framework usage behind thin adapters.
- The builder **may bypass Laravel Go** with plain `net/http`, direct SQL or direct Redis where the framework can't meet a requirement or fails the performance gate. Each bypass is recorded in an ADR.
- **At every milestone gate, review the count and size of bypasses.** If bypasses dominate, re-decide whether to keep Laravel Go.

**Runtime dependencies** (honest list)
- Required: PostgreSQL and Redis.
- Required external tools:
  - **libvips**, for image processing. Discourse uses ImageMagick by default (libvips is optional, through `enable_vips_image_processing`). Disgo picks libvips for its lower memory use, so optimized images are compared by dimensions, format and a size tolerance, never by bytes (§9);
  - **dart-sass**, for theme SCSS.
- An embedded JS runtime inside the binary, chosen in M0b, for markdown cooking, theme JS compilation and theme settings migrations.
- A permanent Node sidecar is allowed only if both embedded candidates fail the spike.

**Requirements from the Ember frontend**
- **MessageBus long-polling protocol:** `/message-bus/:client_id/poll`, which Reverb can't replace while Ember is in use.
- **Preloaded JSON:** the bootstrap HTML carries a `<script id="data-preloaded">` block.
- **Session handling:** the `_t` auth cookie backed by `user_auth_tokens` (rotation included), CSRF via `/session/csrf` and `X-CSRF-Token`.
- **Serializer JSON shapes**, per endpoint.
- **Translations:** the client loads server-provided translation bundles (`/extra-locales/*`, the locale JS), so i18n is needed for the UI to start at all.
- **Cookie and Redis formats** only need to match within Disgo.

## 5. Approaches considered

1. **API-compatible Go backend, keep the Ember frontend.** Fastest route to parity, and Discourse itself serves as the test oracle. The UI stays Discourse's.
2. **Full rewrite: Go plus an Inertia/React frontend.** Total ownership, but nothing usable or verifiable for a very long time.
3. **Approach 1 first, then replace the frontend screen by screen with Inertia** ← **chosen by the owner.**

## 6. Architecture

```
          Ember app (vendored, rebranded) ──┐        later: Inertia/React screens
                                            │                    │
 HTTP ──► Disgo (Go binary on Laravel Go)   ▼                    ▼
           ├─ compat/   Discourse wire contract: routes, serializers (presenters), preload,
           │            MessageBus, CSRF/_t, public API, DiscourseConnect
           ├─ domain/   Disgo's own model and business logic (guardian, topics, posts, trust…)
           ├─ store/    data access over the Discourse schema
           ├─ jobs/     queued + scheduled jobs (Laravel Go queues on Redis + scheduler)
           ├─ cook/     markdown cooking (JS pipeline in embedded runtime) + Go sanitizer/post-processor
           ├─ i18n/     server + client locale bundles (from Discourse YAML)
           ├─ storage/  uploads: local + S3-compatible, CDN URL rewriting
           ├─ mail/     outbound providers + inbound (reply by email)
           └─ plugins/  compiled-in Go plugin modules using a hook/event registry
          PostgreSQL (Discourse schema)        Redis (MessageBus, rate limits, cache, queues)
```

**Decided**
- **Domain is independent of Rails shapes.**
  - `domain/` models what Disgo is, not what Discourse's serializers return.
  - `compat/` presenters translate domain objects into Discourse JSON.
  - The Inertia frontend (M13) gets its own presenters on the same domain.
  - `domain/` imports neither Laravel Go nor `compat/`. This is lint-enforced.
- **Schema:** `db/structure.sql` from the reference commit is the baseline migration. Later upstream migrations are ported during catch-ups (§12).
- **Guardian:** the permission system is one pure-Go package in `domain/`.
- **Site settings:** Go code is generated from `config/site_settings.yml`.
- **i18n:** server and client strings come from Discourse's locale YAML, rebranded, with a generator that keeps them in sync at each catch-up.
- **MessageBus:** native Go server protocol on Redis pub/sub plus a backlog.
- **Backups:** the format is compatible with Discourse's (SQL dump plus uploads archive), so a Discourse backup restores into Disgo. This is the main migration path.
- **Plugins:** Go packages compiled in, registering through a hook registry. Plugins enabled by default ship enabled by default.
- **Single site:** no multisite abstraction.

## 7. Security (applies to every milestone)

Every milestone's gate includes these checks for the area it touches:
- **Sanitization:** cooked HTML goes through a Go allowlist sanitizer that ports Discourse's allowlist. XSS test cases come from Discourse's specs, plus a fuzz corpus.
- **SSRF:** onebox, link previews, remote images and webhooks use an outbound HTTP client that blocks private, loopback and link-local ranges and handles DNS-rebinding. This ports `FinalDestination` and `SsrfDetector`.
- **Uploads:** checks on content type and magic bytes, size limits, image-bomb limits and SVG sanitization.
- **AuthN/AuthZ:** every endpoint goes through Guardian. A route-level test fails CI if a route has no permission check.
- **Rate limits:** per Discourse's `RateLimiter` rules.
- **Secrets:** tokens are stored hashed, as in Discourse, and comparisons are constant-time.
- **Process:** `SECURITY.md` with a private disclosure channel, dependency scanning in CI, and an advisory for every fixed issue. An external security review happens before 1.0 (M11).

## 8. Test data

No production dump is needed.

- **Fixture data, small:**
  - Seeded through the *reference Discourse's* own APIs and fabricators, so it's valid by Discourse's rules.
  - Used for correctness diffs and end-to-end tests.
- **Volume data, large:**
  - Built with **bulk SQL**, using Discourse's bulk-import tooling (`script/bulk_import/base.rb`), deterministic and seedable.
  - Used for benchmarks, for example 1M posts.
  - After the import, the reference Discourse runs `rake import:ensure_consistency` (stats, counters, search data) so both apps start from a valid state.
- **Cooking corpus:** all cases from `spec/lib/pretty_text_spec.rb` and related specs, plus at least 10k generated posts.

## 9. Verification: how "proven" is defined

**1. Ported tests.** Discourse's request, model and service specs for the area are rewritten as Go tests, covering the same cases with the same assertions.

**2. Differential oracle.** Reference Discourse (docker, pinned commit) and Disgo run against copies of the same snapshot. A recorded request corpus is replayed against both:
- **Queue draining:** after each mutating request, both systems run their job queues until empty before anything is compared. Discourse's side through the **oracle helper plugin** (below); Disgo's side through a test-mode drain endpoint.
- **Id matching:** ids generated during the run are matched by creation order per table and rewritten to symbolic ids, for example `post#3`, before diffing JSON and database rows.
- **Normalization:** timestamps go to buckets or symbols, key order is ignored, and volatile columns (`updated_at`, `last_seen_at` and the like) are listed in a per-table allowlist in the repo.
- **JSON responses and table-by-table database side effects** are diffed after normalization.
- **Uploads:** optimized images are compared by dimensions, format and a ±10% size tolerance. Original files are compared by SHA1.
- **Oracle helper plugin:** a small Ruby plugin installed only in the reference image, never shipped. It is the one Ruby artifact Disgo maintains, and it exposes test-only endpoints to:
  - drain Sidekiq queues synchronously;
  - seed fixtures through Discourse's fabricators;
  - freeze time;
  - reset the database to the snapshot.
- **Plugin settings during the run:** a stock Discourse has its default-on plugins (§16) enabled. Those plugins add keys to serializers and preload data, and add MessageBus channels and cooking rules.
  - Until a plugin's milestone, the oracle **disables it through its site setting**. Disgo's generated site-setting defaults are overridden the same way.
  - At the plugin's milestone, the override is removed on both sides.
  - Disgo 1.0 matches a stock Discourse with no overrides.

**3. End-to-end UI tests.** Discourse's system specs for each area are ported to **Playwright** against the real (rebranded) Ember UI on Disgo. Data is seeded into named template databases through the reference's helper plugin; both backends reset from the same template. A Go test-build API (`/__test/*`) provides drain and cache reset. Ruby is needed only inside the reference-Discourse image.

**Cooking parity**
- Disgo's output is compared with the pinned reference's `PrettyText.cook` plus `CookedPostProcessor` output.
- M0b records and compares `PrettyText.cook`; `CookedPostProcessor` parity is added in M3, where posts exist.
- The comparison is on **normalized HTML**: both sides are parsed into a DOM, attributes sorted, entities and whitespace canonicalized and void elements unified, then compared as trees.
- Text content and structure must match exactly.
- Onebox uses recorded HTTP fixtures.
- The check runs in CI permanently.

**Performance gate**
- **Baseline:** reference Discourse in its official docker configuration (Pitchfork web server + Sidekiq, as the reference commit ships), on the same machine and volume dataset.
- **Per endpoint:** Disgo p95 × 2 ≤ Discourse p95 (±3%), blocking; 10× is the target; endpoints below 10× must carry a profile (DB-time share and the dominant cost) in `bench/endpoints.yaml`. Each endpoint is run 5 times and the median is taken; the ±3% noise band applies to the 2× floor.
- **Measurement:** both sides are measured through the Docker network (ADR 0006): the containerized Disgo and the reference sit behind the same port-forward, against the same Postgres. The old native Disgo mode is biased (it flatters Disgo) and never backs a gate.
- **Headline targets, published with each release:**
  - 10× throughput on read endpoints (topic view, lists, `site.json`);
  - ≤ 10% of Discourse's total RSS under the same load (Pitchfork + Sidekiq vs Disgo).
- **Missing a headline target doesn't block a release.** It is reported publicly and tracked as an issue. Failing the per-endpoint rule does block.

**Refactor: definition of done**
- Lint and complexity limits met (cyclomatic ≤ 15 per function, file length limits in the linter config).
- No new `TODO` without a linked issue.
- Duplicate code above the threshold is removed.
- Public package APIs documented.
- ADRs updated for any decision made during the milestone.
- Coverage for the area's packages is no lower than at the end of the Test step.

## 10. Delivery: milestones and gates

Every milestone runs the same loop:
1. **Build:** port the area, including **the area's background jobs** and its security items (§7).
2. **Test:** ported specs green.
3. **Prove:** differential diff clean, end-to-end tests green, cooking parity green, security checks green, performance gate passed.
4. **Refactor:** meets the §9 definition of done.
5. **Tag:** a release tag (`v0.N`) plus a public parity report covering endpoints done, known gaps and benchmarks.

The next milestone starts only after the gate passes.

| # | Milestone | Usable outcome |
|---|---|---|
| M0a | **Skeleton and oracle:** repo, license/NOTICE/branding/SECURITY/CONTRIBUTING files, Laravel Go skeleton, lint-enforced layering, baseline schema, CI, reference Discourse docker + oracle helper plugin, **parity tracker (§17)**, differential harness (queue drain, id matching, normalization) | `/srv/status` proven identical to Discourse; `/about.json` reported by the harness as a detected, unported gap (negative control); parity tracker live |
| M0b | **Data, browser and runtime:** fixture seeding, bulk volume generator, Playwright harness, benchmark harness, JS-runtime spike and ADR, HTML normalizer | All proof tooling ready; runtime chosen |
| M1 | **Anonymous read-only forum:** bootstrap HTML with preload, rebranded Ember build, **i18n (server + client bundles)**, `site.json`, generated site settings, categories, latest/top/new lists, topic view, public profiles, crawler HTML | Browse a seeded forum in the UI; first public benchmarks |
| M2 | **Accounts and sessions:** signup, login, logout, `_t` rotation, CSRF, email verification, password reset, rate limits, 2FA, social login, **DiscourseConnect (provider + consumer)** | Real accounts, SSO |
| M3 | **Posting:** topics and replies, edit, revisions, deletion and recovery, cooking + sanitizer, **uploads (local + S3, CDN, libvips)**, drafts, mentions, quotes, likes, onebox (SSRF-safe) | Participating users |
| M4 | **Real-time and notifications:** MessageBus, tracking state, notifications, **presence**, outbound email (providers), notification emails, digests | Live forum |
| M5 | **Trust and moderation:** groups, category permissions, trust levels, flags/reviewables, silence/suspend, staff logs, watched words, spam | Safe to run publicly |
| M6 | **Discovery and social:** search (PostgreSQL FTS), tags, bookmarks, PMs, badges, invites, user directory | Feature-complete community |
| M7 | **Admin:** dashboard and reports, site settings UI, users admin, email templates and logs, **API keys, user API keys, webhooks (public API contract suite)**, setup wizard, **backups and restore (Discourse-compatible format)** | Self-administered; Discourse backups restore |
| M8 | **Themes:** themes and components, SCSS via dart-sass, theme JS compilation, theme settings and migrations, remote theme install | Customizable look |
| M9 | **Default-on plugins I:** poll, reactions, solved, details, local-dates, footnote, spoiler-alert, checklist, lazy-videos, templates, topic-voting, narrative-bot; reply by email (inbound mail) | Parity with a default Discourse, minus chat |
| M10 | **Chat** (default-on in Discourse; large) | Full default parity |
| M11 | **Disgo 1.0:** remaining maintenance jobs, hardening, external security review, observability, one-command installer, deployment docs, migrate-from-Discourse guide, load test | Public 1.0 release |
| M12 | **Remaining bundled plugins**, one at a time, each with its own gate, in order of community demand | Plugin parity |
| M13 | **Own frontend:** screen-by-screen Inertia/React on new presenters. **Gets its own design doc** before starting | Disgo's own UI |

The order of M12 and M13 can be changed after 1.0.

## 11. Public API contract

- The Discourse API surface (`/admin/api`, user API keys, webhook payloads, DiscourseConnect) gets its own **contract suite**:
  - recorded requests and responses from the reference Discourse;
  - run by the differential harness on every CI build;
  - made a release blocker once its area's milestone has shipped.
- Discourse's swagger docs (`spec/requests/api/`) are used as the source list of endpoints.
- Disgo publishes its own API docs, marking every endpoint as **compatible** or **not yet supported**.

## 12. Upstream catch-up and the migration window

- **Rhythm:** every **3 months**, on a fixed calendar, separate from milestones. A catch-up:
  1. Diff upstream since the last pin.
  2. Port schema migrations, behavior changes and i18n updates.
  3. Re-run the full proof suite.
  4. Move the pin.
- If a catch-up runs into an unfinished milestone, the milestone pauses until the catch-up is merged.
- **Migration window:** Disgo publishes the range of Discourse versions it can migrate from. The target is the current and previous catch-up pins, about 6 months.
  - A newer Discourse database is refused with a clear message.
  - An older one is told to upgrade Discourse first.
- **Tooling:** the catch-up diff is semi-automated. A script lists changed files per area (models, serializers, routes, migrations, locales) and maps each to the Disgo package that owns it.

## 13. Data and storage decisions

- **Uploads:** local disk and S3-compatible storage behind one interface. CDN URL rewriting matches Discourse's rules.
- **Email:**
  - Outbound through SMTP plus provider adapters.
  - Inbound through a webhook or POP3 polling, as in Discourse.
- **Backups:** Discourse-compatible archive format, in both directions where possible.

## 14. Open-source project

- **Contributions:** DCO sign-off on every commit; no CLA, to keep contributing easy under GPLv2.
- **Governance:** maintainer-led at first. `GOVERNANCE.md` states how decisions and ADRs are made and how new maintainers are added.
- **Parallel contribution:**
  - Each milestone is split into **area tickets**, for example "port `TopicsController#show` + serializer + specs".
  - Each ticket names its reference files and its proof (specs plus the corpus slice).
  - Contributors pick tickets independently, and the harness tells them when they're done.
  - A public parity dashboard (endpoints and jobs: ported or proven) shows progress.
- **Release cadence:** a `v0.N` tag per milestone; after 1.0, semver with a monthly patch cadence.
- **Required files from M0a:** `LICENSE` (GPLv2), `NOTICE.md`, `COPYRIGHT.md`, `SECURITY.md`, `CONTRIBUTING.md`, `GOVERNANCE.md`, `CODE_OF_CONDUCT.md`, `docs/branding-exceptions.md`, `docs/adr/`.
- **Staffing assumption:** none is fixed. The plan must work for a small core team plus outside contributors, which is why work is split into area tickets with automated proof.

## 15. Left to the builder

- Go module path, layout below the top-level layers, and naming.
- How the differential corpus is recorded.
- How spec ports are organized, and test helpers.
- The CI provider.
- The volatile-column allowlist and normalization details, documented in-repo.
- Generator volumes and distributions.
- Inbound email transport details.
- Splitting milestones into plan-sized chunks and tickets. Each milestone gets its own implementation plan when it starts.

## 16. Calls made by me (owner to check)

- Default-on plugins (poll, reactions, solved, details, local-dates, footnote, spoiler-alert, checklist, lazy-videos, templates, topic-voting, narrative-bot, presence, chat; verified from each plugin's `config/settings.yml` at the pin) land before 1.0. All other plugins come after 1.0.
- One embedded JS runtime; libvips and dart-sass are required external tools; a Node sidecar only as a fallback.
- Cooking parity is checked on normalized HTML against the pinned `PrettyText.cook` + `CookedPostProcessor`.
- Volume data is built with bulk SQL; fixture data through Discourse's own APIs.
- Performance: per-endpoint Disgo p95 × 2 ≤ Discourse p95 (blocking; endpoints below 10× carry a profile); 10× read throughput and ≤ 10% RSS are published targets (not blocking).
- Upstream catch-up every 3 months; migration window of about 6 months (two pins).
- DCO, not CLA; maintainer-led governance.
- Domain model independent of Discourse JSON; `compat/` presenters translate.
- Backups compatible with Discourse's format, as the main migration path.
- The builder may bypass Laravel Go per ADR, and bypasses are reviewed at each gate.

## 17. Progress tracking and sequencing (parity tracker)

The repo is the single source of truth for what is ported, in progress, or remaining. Nobody's word counts as progress. Evidence does.

**Inventory** (`parity/units/*.yaml`, generated by `go run ./cmd/parity inventory`)
- Every unit to port is extracted from the pinned reference, one record per unit with a stable id:
  - routes (from the Rails router, dumped through the oracle container);
  - controller actions, serializers, models, jobs, scheduled jobs;
  - site settings (from `config/site_settings.yml`);
  - migrations, request/model specs, plugins.
- Each record holds:
  - `id`, `kind`, `source` (file, plus SHA-256 at the pin);
  - `milestone`, assigned by rules in `parity/milestones.yaml`;
  - `status`, `ticket`, `disgo` (owning package).

**Statuses and who can set them**
| Status | Set by | Requires |
|---|---|---|
| `todo` | inventory | — |
| `in_progress` | contributor | a `ticket` link; the unit's milestone must be the open milestone |
| `ported` | contributor | code exists in the named `disgo` package |
| `tested` | **computed** | at least one Go test tagged `// parity:<id>` passes in CI |
| `proven` | **computed** | every oracle corpus case tagged with the unit passes in CI |
| `deferred` / `wontport` | maintainer | a reason plus an ADR link (for example, a plugin or platform feature out of scope) |

- `go run ./cmd/parity report` computes the effective status of each unit: the human claim, capped by the evidence. A unit claimed `ported` that has no test shows as `ported (untested)`.
- CI fails on contradictions.

**Sequencing is enforced, not promised**
- `parity/milestones.yaml` lists the milestones in order. Each has a state: `open`, `gated` (finished), or `future`. Exactly one milestone is `open`.
- A milestone marked `tooling: true` may have zero units; every other gate condition applies.
- `go run ./cmd/parity check` runs in CI and fails if:
  - a `future` milestone has a unit `in_progress` or `ported`;
  - the open milestone's plan is missing;
  - `PROGRESS.md` is out of date.
- `go run ./cmd/parity gate <M>` is the only way to close a milestone. It passes only when:
  - every unit in the milestone is `proven`, `deferred` or `wontport`;
  - every checkbox in the milestone's plan file is ticked;
  - the refactor checklist in `parity/gates/<M>.md` is signed off;
  - CI is green.

  It then marks the milestone `gated`, opens the next one, writes `docs/parity/<M>.md` (the parity report with benchmark numbers) and prints the release tag command.

**Visible progress**
- `PROGRESS.md` is generated by `parity report` and checked in. It shows, for each milestone and kind, total, todo, in progress, ported, tested and proven counts, plus the open milestone and its plan link.
- `docs/superpowers/plans/README.md` indexes the milestone plans and their states.
- The milestone's plan is updated as work happens. Ticked boxes are checked by the gate.

**Upstream catch-up**
- `parity inventory` runs against the new pin.
- Units whose source SHA changed become `changed_upstream`, new ones are `todo`, and removed ones are `removed_upstream`. All of them must be resolved before the catch-up merges.
