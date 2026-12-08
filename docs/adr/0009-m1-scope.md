# 9. M1 scope: deferred units and ported-spec skips

Date: 2026-12-08

## Status

Proposed for the M1 gate; accepted when the maintainer signs `parity/gates/M1.md`.

## Context

The M1 milestone rules (`parity/milestones.yaml`) select the routes, actions, serializers and client site settings an anonymous Ember session and the crawler views reach (research §1–§2, §6). The gate requires every M1 unit to be `proven`, `deferred` or `wontport`, and each deferral needs a reason and an ADR (spec §17).

The parity inventory names routes without their constraints. Config/routes.rb defines `GET t/:topic_id` only inside the Markdown-endpoint scope (format `md`, or a `text/markdown` Accept): a browser's or the Ember app's `/t/<id>` is the `t/:id` route, which M1 ports and proves.

The ported request specs (`tests/ported`) cover the anonymous examples of the M1 controllers. Some examples need subsystems that belong to later milestones.

## Decision

- **Deferred unit:** `route:GET /t/:topic_id`, the Markdown endpoint route. Markdown endpoints (`/t/…/<id>.md`, `/latest.md`, `/categories.md`) are listed in `docs/parity/M1-followups.md` and arrive with them.
- **Ported-spec skips:** an example that needs a signed-in user is skipped with `logged-in: M2`. Any other skip names the subsystem and the milestone or follow-up that ports it: tags (M6), content localization, translation overrides (M7), subfolder or CDN installs (M11), plugin modifiers and plugin translations (M9+), Markdown endpoints and RSS feeds, API keys (M7), uploads (M3), `filter=summary`, permalinks, nested replies, lazy-loaded categories, and per-request SQL query counting (tracked by the bench's `X-Disgo-DB-Queries` instead). A skip is never counted as a ported example.

## Consequences

- The M1 gate can pass with this one route deferred.
- Each later milestone that ports a listed subsystem un-skips the matching ported examples.
