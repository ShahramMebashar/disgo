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

## Oracle image (Task 4)

The runnable reference ("oracle", `oracle/`) builds `FROM discourse/base:release`, resolved on 2026-12-05 to:

`discourse/base@sha256:6c843e95f2ac6c97a48dc9683b36663b1d0c1a7eed382c0302cc40999fe2c39a`

The Dockerfile clones upstream and checks out `b69b9c02` (build arg `DISCOURSE_REF`). Pin `FROM` to this digest if a later `release` tag breaks the build.

Production boot does not need precompiled assets for JSON endpoints or `/srv/status`, so the oracle skips `assets:precompile`. HTML pages return 200 but reference unbuilt JS/CSS.

The template database `disgo_snapshot`, copied from the migrated `disgo_ref`, has 408 public base tables. This matches the baseline schema, so there is nothing to explain.
