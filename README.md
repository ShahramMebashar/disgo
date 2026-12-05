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

```bash
createdb laravel
make test
make lint
```

Requires Go 1.27+, PostgreSQL with pgvector, and Redis.

## License

GPLv2. See `LICENSE`, `NOTICE.md` and `COPYRIGHT.md`.
