# 3. Discourse reference pin

Date: 2026-12-05

## Status

Accepted

## Context

Parity needs a fixed target. Upstream Discourse moves daily.

## Decision

Pin the reference to `github.com/discourse/discourse` commit `b69b9c02` (2026-12-04), cloned read-only at `_reference/discourse`. Catch up to a newer upstream commit every 3 months, as its own ticketed effort.

## Consequences

Parity claims are reproducible. Upstream changes are absorbed in batches.
