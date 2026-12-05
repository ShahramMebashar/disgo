# 2. Pin Laravel Go

Date: 2026-12-05

## Status

Accepted

## Context

Laravel Go (`go.laravel.com`) is pre-1.0 and its API can change between releases.

## Decision

- Pin the exact version `go.laravel.com v0.2.0` in `go.mod`. Upgrades are deliberate and made in their own commit.
- Keep framework usage behind thin adapters.
- Bypass rule: where the framework can't meet a requirement or fails the performance gate, the builder may use plain `net/http`, direct SQL or direct Redis. Each bypass is recorded in an ADR.
- At every milestone gate, review the count and size of bypasses. If bypasses dominate, re-decide whether to keep Laravel Go.

## Consequences

Builds are reproducible. Framework upgrades cost explicit effort.
