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

### Precompiled assets (M0b)

The image runs `SKIP_DB_AND_REDIS=1 bin/rake assets:precompile` (with `RAILS_ENV=production`). This is required for two reasons:

- In production, `PrettyText.core_bundle_source` raises unless the PrettyText core bundle (`tmp/pretty-text-processor/pretty-text-*.js`) is precompiled. Anything that cooks markdown, including `PostCreator` during fixture seeding and `/disgo-oracle/cook`, fails without it.
- The Ember assets make the HTML UI work, so browser (Playwright) parity tests can drive it.

`assemble_ember_build` downloads Discourse's official prebuilt Ember build for this exact commit (`get.discourse.org/discourse-assets/2026.12.0-latest-b69b9c02/production.tar.gz`). The asset-processor and PrettyText bundles and the plugin JS are built locally. Without DB and Redis at build time, CSS is not precompiled. Stylesheets compile on first request instead. The precompile layer comes before the plugin `COPY`, so plugin edits do not rebuild it. The plugin ships no frontend assets.

The precompile step took 44 s on 2026-12-05, of which 33 s was the prebuilt download. A full image build from cached bundle/pnpm layers took 53 s. A cold build also pays for `bundle install` and `pnpm install`.

### One worker and the helper endpoints

Compose sets `UNICORN_WORKERS=1`. `POST /disgo-oracle/reset` flushes Redis, which also wipes MessageBus state. It then drops the pooled DB connections and runs `SiteSetting.refresh!`. That refresh reloads only the calling process and does not notify others. With the default 3 Pitchfork workers, the other workers would keep stale site settings and connections to a swapped-out database, so cook and seed results would vary with whichever worker served the request. A later benchmark profile keeps the official worker count separately.

`POST /disgo-oracle/seed` wraps users, categories and topics in one `ActiveRecord::Base.transaction`. Site settings are applied before the transaction, and their Redis and MessageBus effects cannot be rolled back. So a failed seed, which returns 422 with `"hint": "reset the database from its template before retrying"`, needs a reset from the template before retrying.

Nothing serves `public/` in front of Pitchfork, so compose sets `DISCOURSE_SERVE_STATIC_ASSETS=true` (GlobalSetting `serve_static_assets`). Rails then serves `/assets/*` itself.

The template database `disgo_snapshot`, copied from the migrated `disgo_ref`, has 408 public base tables. This matches the baseline schema, so there is nothing to explain.

### Bulk volume data (M0b)

Spec §8 volume data is built with the reference's own bulk importer (`script/bulk_import/base.rb`) by
`oracle/bin/volume`, followed by `rake import:ensure_consistency`, into template `disgo_vol_<name>`.
The image adds a layer after the asset precompile that enables the `generic_import` gem group
(`redcarpet`, `sqlite3`, from the pinned `Gemfile.lock`), and copies `oracle/discourse/bulk/` to
`/disgo/bulk/`. Posts are cooked with `PrettyText.cook`, not base.rb's Redcarpet pre-cook. Design,
determinism check and timings: `docs/parity/volume.md`.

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
