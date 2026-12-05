# M0a follow-ups (deferred during review)

Carried into the M0b plan. Source: M0a execution reviews.

- Task 3: minor (deferred): no-op test asserts only no-error; assertSubset message for extras; non-transactional load partial failure; search_path set_config session-scoped on pooled conn.
- Task 3: complete (commits 4ce469d..057d78c, review clean). minor (deferred): refusal test deletes schema_migrations rows relying on per-test DB isolation.
- Task 4: minor (deferred): FROM moving tag (pin digest via ARG); snapshot lacks trap restart; curl no --max-time; db:create errors hidden.
- Task 4: complete (commits 057d78c..267cc7b, review clean). minor (deferred): primary's own requirements not recorded; 24 groups heuristic fallback; snapshot trap untested; / primary is finish_installation#index (state-dependent).
- Task 5: minor (deferred): date-only/epoch normalization; changed-row list-index noise; snapshot cost for GET-only cases.
- Task 5: complete (commits 267cc7b..0b85992, review clean). minor (deferred): numStr 1.0 vs 1 differ; Drain not wired in diffcheck (nil ok per ruling).
- Task 6: minor (deferred): removed_upstream reappearing resets to todo; deferred/wontport SHA refresh silent; fs.Parse error ignored; YAML anchors unresolved in setting hash.
- Task 6: complete (commits 0b85992..fe0ca56, review clean). minor (deferred): purge test asserts generically not by seeded id.
- Task 7: minor (deferred): subtests all-skipped count as pass; checkbox regex narrow/fenced code; empty tag print; PlansIndex cell churn; ported w/o disgo field.
- Task 7: complete (commits fe0ca56..de5a11a, review clean). minor (deferred): RED evidence prose-only in fix round.
- Task 8: complete (commits de5a11a..be2c578, review clean). minor (deferred): cluster[]=a and repeated cluster param differ from Rails; no success-path (matching cluster) test/corpus; ReadOnlyMixin not ported.
- Task 9: minor (deferred): duplicate-id error masked by other validation; CI image name for ORACLE_NO_BUILD unverified; golangci-lint version unpinned in action.
- Task 9: complete (commits be2c578..8c7d3f6, review clean). minor (deferred): make cover lacks pipefail; ADR 0004 app-code list omits commands/events/listeners/database/main.go; coverage baseline captured at fix time.
- Framework tables (sessions/cache/jobs) missing after harness snapshot reset — fix before first DB/session-backed endpoint.
- Disgo-side drain endpoint needed before first mutating corpus case (M1).
- Harness DB reset under running apps; Redis not flushed — add helper-plugin reset before DB-backed match cases.
- /srv/status: bare ?cluster (no =) and /srv/status.txt differ from Rails.
