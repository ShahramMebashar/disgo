# Disgo

An open-source forum: a full port of Discourse to Go on Laravel Go.

Derived from Discourse (© Civilized Discourse Construction Kit, Inc.); not affiliated with or endorsed by it.

## Status

Pre-alpha. Work is at milestone M0a. See [PROGRESS.md](PROGRESS.md) for what is ported, in progress or remaining.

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

Requires Go 1.27+, PostgreSQL and Docker (for the oracle). Redis is not required for tests in M0a.

```bash
cp .env.example .env   # then set DATABASE_URL
createdb laravel
make test              # go test ./...
make lint              # golangci-lint
make ci                # vet, lint, race tests, parity check (needs oracle-results.json)
make cover             # per-package coverage, including tests/feature
```

Oracle (reference Discourse in Docker, test-only):

```bash
make oracle-up         # build and start the reference Discourse
make oracle-snapshot   # snapshot its migrated database as template disgo_snapshot
make ci-oracle         # run the diff suite; writes oracle-results.json
```

`PROGRESS.md` needs local oracle results to regenerate:

```bash
go run ./cmd/parity report -test-json test.json -oracle-json oracle-results.json -write
```

See CONTRIBUTING.md for the workflow.

## License

GPLv2. See `LICENSE`, `NOTICE.md` and `COPYRIGHT.md`.
