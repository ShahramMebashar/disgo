# M0a follow-ups (deferred during review)

Carried into the M0b plan. Source: M0a execution reviews.

## Resolved in M0a final fix

- [x] Ported units without a disgo path rejected: 0494bb8.
- [x] `make cover` pipefail: 6aff4bd.
- [x] FROM moving tag (base image and Discourse commit pinned): 4a056db.

## Resolved in M0b

- [x] Framework tables (sessions/cache/jobs) missing after snapshot reset: e15818a (Task 3).
- [x] Disgo-side drain endpoint: 7af4eca (Task 4, disgotest-only drain/reset).
- [x] Harness DB reset under running apps and Redis flush: 39a3cbd, 97e3691, 7af4eca (Tasks 2/4, helper reset).
- [x] Date-only normalization; /srv/status bare `?cluster`, repeated and `cluster[]` params: 7ea3e16 (Task 10). `/srv/status.txt` is a 404 on the reference, so Disgo keeps no `.txt` route.
- [x] golangci-lint version unpinned in action: 5713bfa (Task 1).
- [x] ADR 0004 app-code list omits commands/listeners/database: 5713bfa (Task 1).
- [x] Subtests all-skipped counted as pass: 5713bfa (Task 1).
- [x] Drain not wired in diffcheck: 7af4eca (Task 4, diffcheck probes and calls the disgotest drain endpoint).
- [x] CI image name for ORACLE_NO_BUILD: verified; the composite action tags `disgo-oracle-discourse:latest`, the image name in oracle/docker-compose.yml.

## Still open

- Task 3: minor: no-op test asserts only no-error; assertSubset message for extras; non-transactional load partial failure; search_path set_config session-scoped on pooled conn; refusal test deletes schema_migrations rows relying on per-test DB isolation. Target: M1.
- Task 4: minor: snapshot lacks trap restart; curl no --max-time; db:create errors hidden; primary requirements not recorded; 24 groups heuristic fallback; snapshot trap untested; `/` primary is finish_installation#index (state-dependent). Target: M1.
- Task 5: minor: epoch normalization; changed-row list-index noise; snapshot cost for GET-only cases; numStr 1.0 vs 1 differ. Target: M1.
- Task 6: minor: removed_upstream reappearing resets to todo; deferred/wontport SHA refresh silent; fs.Parse error ignored; YAML anchors unresolved in setting hash; purge test asserts generically. Target: M2.
- Task 7: minor: checkbox regex narrow/fenced code; empty tag print; PlansIndex cell churn; RED evidence prose-only in fix round. Target: M2.
- Task 8: minor: no success-path (matching cluster) corpus case (needs a cluster-configured reference); ReadOnlyMixin not ported. Target: M1 (ReadOnlyMixin with first mixin-using controller).
- Task 9: minor: duplicate-id error masked by other validation; coverage baseline captured at fix time. Target: M1.
- /srv/status: `cluster=a&cluster[]=b` returns 400 on the reference (Rack ParameterTypeError) but Disgo treats it as present; a malformed percent-escape (`%zz`) is skipped by Disgo while Rails likely returns 400. Target: M1.
