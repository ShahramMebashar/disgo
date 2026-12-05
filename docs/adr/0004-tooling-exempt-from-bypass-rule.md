# 4. Tooling is exempt from the Laravel Go bypass rule

Date: 2026-12-05

## Status

Accepted

## Context

ADR 0002 requires an ADR for each bypass of Laravel Go (plain `net/http`, direct SQL/Redis) in app code. Test and oracle tooling must talk to Postgres and HTTP endpoints directly to compare Disgo with the reference Discourse.

## Decision

Test and oracle tooling (`cmd/diffcheck`, `cmd/parity`, `cmd/bench`, `cmd/cookcorpus`, `cmd/fixture`, `oracle/` (harness, bench, htmlnorm), `parity/`, `spike/`, `tests/`) may use pgx, `net/http` and `os` directly. The bypass-ADR rule applies to every directory except the tooling ones listed above, including `compat/`, `domain/`, `store/`, `jobs/`, `routes/`, `services/`, `bootstrap/`, `commands/`, `listeners/` and `database/`.

## Consequences

Tooling stays simple and independent of the framework. App code keeps the one-ADR-per-bypass discipline.
