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

The Dockerfile clones upstream and checks out `b69b9c02` (build arg `DISCOURSE_REF`). The Dockerfile pins `FROM` to this digest (build arg `BASE_IMAGE`), and `DISCOURSE_REF` is the full 40-character commit `b69b9c02e63f78d44c1598919081d0e6406abf4f`.

Production boot does not need precompiled assets for JSON endpoints or `/srv/status`, so the oracle skips `assets:precompile`. HTML pages return 200 but reference unbuilt JS/CSS.

The template database `disgo_snapshot`, copied from the migrated `disgo_ref`, has 408 public base tables. This matches the baseline schema, so there is nothing to explain.

## routes.json format

`make oracle-routes` writes `parity/sources/routes.json`: a JSON array sorted by `path`, then `verb`, with exactly one entry per verb+path:

```json
{"verb":"GET","path":"/srv/status","controller":"forums","action":"status","engine":"","alternatives":[]}
```

- `verb`: an upper-case HTTP verb. A route declared for several verbs, such as `GET|POST`, gets one entry per verb. Verb-less routes, which are Rack mounts and `match via: :all`, use `ANY`.
- `path`:
  - Includes the engine mount prefix. `(.:format)` is stripped.
  - Other optional groups keep their parentheses, for example `/workflows/waiting/:execution_id/webhook(/*suffix)`.
  - Literal non-optional `.:format` segments stay, for example `/categories.:format`. They are distinct routes in `config/routes.rb`.
- `controller` and `action` are empty for redirects and catch-all redirects (`to: redirect(...)`), and for Rack mounts with no controller (`/logs`, `/sidekiq`). At b69b9c02 there are 59 such entries.
- `engine`: `""` for the main app (including plugin routes appended to it). Otherwise the mounted engine's `engine_name`.
- `alternatives`: every other route that shares this verb+path, as `{"controller","action","requirements"}`, sorted. It is an empty array when the verb+path has only one route.
  - `requirements` is a string map built from the route's segment and format requirements: a regexp's source, `a|b` for a list of values, or the literal value.
  - A request constraint goes under `constraint`: `proc` for lambdas, otherwise the constraint's class name.
  - Each alternative is a real controller action and needs its own parity unit.
- Primary choice: when several routes share a verb+path, the primary `controller`/`action` is the route Rails dispatches to. The dumper asks `recognize_path` for a concrete sample of each member's path: params are filled from requirements and optional groups are dropped. If that fails, the fallback is the first route without request constraints, then the first served by a core controller, then the first in precedence order.
  - Recognition evaluates constraints against the oracle's current state. For example, `/` resolves to `finish_installation#index` because the fresh oracle has no admin yet, and the `list#*` home-page routes appear as alternatives.
- At b69b9c02 the file has 2199 entries covering 2252 routes, with 53 alternatives.
