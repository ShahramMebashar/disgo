# M0b follow-ups (deferred during review)

Carried into the M1 plan (or later, as marked). Source: M0b task reviews and the
final whole-branch review.

## Fix before M1 work depends on it

- Task 4: the non-sync drain counts failed jobs as drained (`Processed.Err` discarded) and the non-sync path is untested. Surface failures and test it before M1 uses the queue. Target: M1.
- Task 8: the bench checks status only, so a 200 error page passes; Redis DB 2 (bench reference) is not flushed between endpoints. Target: M1, with the first real bench endpoints.
- Task 9: the Disgo pool-reset feature test does not prove the pool was recycled; a checked-out connection during the DB drop is not covered (plan in e2e/README). Target: M1.
- Task 3: an empty `cfg.Migrations` skips the template staleness check silently; a missing template (SQLSTATE 3D000) error has no rebuild hint. Target: M1.
- Cook corpus: spec cases whose opts carry `user_id`/`topic_id` (7) are skipped; spec §8 asks for "all cases". Record them against fixture-mapped ids. Target: M3.
- ADR 0005: v8go memory (247 MiB steady at recycle 1000) was measured on darwin/arm64 only; re-verify on linux/amd64. Target: M3.
- ADR 0005: the v8go memory soak predates the non-ASCII re-record of generated.jsonl (the corpus comparison was re-run: v8go 100%); re-run the soak. Target: M3.
- Coverage: the migrations package coverage flakes between runs (53.8% / 80.8%). Make it deterministic. Target: M1.

## Minor

- Task 1: no tests for nested or failing subtests, or for a tooling milestone failing on plan/sign-off. Target: M1.
- Task 2: opts symbol values cannot be expressed; non-UTF-8 helper results give a 500; plugin-added helpers bypass the recorder; category parent ignored by the seeder; the seeder bypasses UserCreator. Target: M1.
- Task 3: `oracle/bin/fixture` accepts long names; no `tojson` type test. Target: M1.
- Task 4: `/__test` lacks a "never expose" doc comment. Target: M1.
- Task 5 (htmlnorm): positional child diff cascades after an insertion; malformed table doc comment; known false fails: spaces collapsing across inline boundaries, an inline space before `<br>`, `<noscript>` text collapsed. A missing doctype also cascades into a second positional difference. Target: M1.
- Task 6: generator gaps remain (details/spoiler/poll/footnotes/math/uploads/onebox/@group); `cookcorpus record` cannot resume. Target: M3.
- Task 7: a failed engine re-init leaves a nil isolate (spike code only). Target: M3.
- Task 8: a Note with newlines breaks the markdown table; a failed endpoint keeps partial RSS; port check uses 127.0.0.1 vs localhost; deferred wait hangs if the child ignores SIGTERM; reference and Disgo measured from different network positions (see bench report). Target: M1.
- Task 9: e2e trap installed late (tmp dir leaks on early failure); `e2e/nested/test-results` not gitignored. Target: M1.
- Task 11: CI runs snapshot/fixture redundantly and installs npm/Playwright twice. Target: M1.
- Volume generator: post bodies come from a pool of `--raw-pool` distinct raws (bounded cooking cost); CookedPostProcessor (oneboxes, image sizes) is not run. Target: revisit in M1 if an endpoint depends on post-processed HTML.

## Open → M1

- N1: volume cooking lacks the `Post#cook` options (`omit_nofollow` for TL3, onebox).
- N2: `git describe --dirty` misses untracked `.go` files.
- N3: `--no-renames` is missing in `parity/benchfresh.go`.
- N4: htmlnorm document detection edge cases.
- N5: the volume name has no length cap (63-character identifier limit).

## Resolved in the M0b final fix

- Task 6: generator has no non-ASCII branch: `cookcorpus generate` emits ZWJ emoji, CJK and RTL text.
- Task 8: bench commit recorded pre-commit HEAD: now `git describe --always --dirty --abbrev=40`, and `parity gate` refuses stale or dirty bench evidence.
- Task 11: dead `git diff` step in cook-corpus-check removed; spec and probes now verified in full.
- Final review: bulk volume generator (`oracle/bin/volume`), bench request timeout, CI bench job, htmlnorm full documents, derived notices, README/CONTRIBUTING.
