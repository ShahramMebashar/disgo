# Disgo

An open-source forum: a full port of Discourse to Go on Laravel Go.

Derived from Discourse (© Civilized Discourse Construction Kit, Inc.); not affiliated with or endorsed by it.

## Status

Pre-alpha. Milestone M1 (anonymous read-only forum) is built and awaits its gate sign-off (`parity/gates/M1.md`): an anonymous visitor browses a seeded forum in the rebranded Discourse Ember UI served by Disgo. See [PROGRESS.md](PROGRESS.md) for what is ported, in progress or remaining, and `docs/parity/bench-M1.md` for the first public benchmarks.

## Reference pin

Parity is measured against Discourse `github.com/discourse/discourse` at commit `b69b9c02` (2026-12-04). Catch-up happens every 3 months (ADR 0003).

## Roadmap

| # | Milestone |
|---|---|
| M0a | Skeleton and oracle |
| M0b | Data, browser and runtime |
| M1 | Anonymous read-only forum |
| M2 | Accounts and sessions |
| M3 | Posting |
| M4 | Real-time and notifications |
| M5 | Trust and moderation |
| M6 | Discovery and social |
| M7 | Admin |
| M8 | Themes |
| M9 | Default-on plugins I |
| M10 | Chat |
| M11 | Disgo 1.0 |
| M12 | Remaining bundled plugins |
| M13 | Own frontend |

M0a to M13 are 14 milestones. Each finishes (gate passed, tagged) before the next starts. Details: `docs/superpowers/specs/2026-12-05-disgo-port-design.md` section 10.

## Development

Requires Go 1.27+, PostgreSQL and Docker (for the oracle). Redis is not required for tests. The browser suite also needs
Node.js 22+ and Playwright's Chromium (`cd e2e && npm ci && npx playwright install chromium`).

```bash
cp .env.example .env   # then set DATABASE_URL
createdb laravel
make test              # go test ./...
make lint              # golangci-lint, default build and -tags disgotest
make ci                # vet + generated-file checks + lint (both builds), race tests (test.json), -tags disgotest tests, parity check
make cover             # per-package coverage, including tests/feature
```

Behind a reverse proxy, `TRUSTED_PROXIES` (comma-separated IPs or CIDRs, `*`, or `none`) lists the proxies whose `X-Forwarded-*` headers are believed for the client IP and scheme. It defaults to the loopback and private ranges, as Rails does; see `.env.example`. It is read from the process environment and the `.env` file in the working directory.

> **Warning:** `TRUSTED_PROXIES=*` trusts every caller, so any client can spoof its IP (and scheme) with `X-Forwarded-*` headers. Use it only when Disgo is reachable solely through a single trusted proxy.

Disgo has no public project page yet. Links to it use the placeholder `https://example.invalid/disgo`. Set the real project URL in `project_url` of `oracle/rebrand.yaml` and in `buildinfo.ProjectURL`, then revendor; see `docs/branding-exceptions.md`.

`make ci` needs `oracle-results.json` from `make ci-oracle`, `_reference/discourse` (`oracle/bin/fetch-reference` makes a sparse one at the pinned commit) and the oracle container (for `vendorassets -check`); it passes `bench-results.json` to the parity check when present.

Oracle (reference Discourse in Docker, test-only):

```bash
make oracle-up         # build and start the reference Discourse
make oracle-snapshot   # snapshot its migrated database as template disgo_snapshot
oracle/bin/fixture basic   # template disgo_fx_basic from fixtures/basic.yaml
make ci-oracle         # run the diff suite; writes oracle-results.json
make ci-e2e            # Playwright against reference and Disgo (alias: make e2e)
make bench             # Spec §9 p95 gate (ADR 0006); writes bench-results.json and docs/parity/bench-M1.md
make bench-dbtime      # test build: averages X-Disgo-DB-Time per endpoint, the evidence behind profile: lines
```

Bulk volume data (Spec §8; `docs/parity/volume.md`), selected as fixture `vol_<name>`:

```bash
oracle/bin/volume small --seed 1 --users 200 --topics 1000 --posts 10000   # template disgo_vol_small
oracle/bin/volume --verify small --seed 1 --users 200 --topics 1000 --posts 10000   # also prove determinism
```

Cooking corpus and JS-runtime spike (`cook/corpus/README.md`, ADR 0005):

```bash
go run ./cmd/cookcorpus extract|generate|probes|record   # record/verify against the oracle
make spike-cook        # goja/v8go/node comparison; needs cgo for -tags v8go
```

`PROGRESS.md` needs local oracle results to regenerate:

```bash
go run ./cmd/parity report -test-json test.json -oracle-json oracle-results.json -write
```

See CONTRIBUTING.md for the workflow.

## License

GPLv2. See `LICENSE`, `NOTICE.md` and `COPYRIGHT.md`.
