# Contributing

## Sign-off (DCO)

Every commit needs a Developer Certificate of Origin sign-off:

```bash
git commit -s
```

There is no CLA.

## Workflow

- Only one milestone is open at a time. Work on units of the open milestone only.
- Parity workflow:
  1. Pick a unit from the parity tracker.
  2. Mark it `in_progress` with a ticket link.
  3. Port it.
  4. Tag its Go tests with `// parity:<id>`.
  5. Add oracle corpus cases for it.
- `tested` and `proven` are computed from CI evidence, not claimed.
- Keep Discourse's copyright notices in derived files and note changes in them.
- Every non-test `.go` file under `compat/` (except `doc.go`) starts with this header (GPLv2 section 2(a)); `tests/arch` enforces it:

  ```go
  // Derived from Discourse <upstream path> (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified <YYYY-MM-DD>.
  ```

- Other files copied or ported from Discourse (the oracle plugin, spike code, recorded corpora) carry the same header in
  their comment syntax, or a `NOTICE` file in their directory.
- Playwright specs import `test` from `e2e/fixtures` and declare `test.use({ fixture: '<name>' })`; `tests/arch` enforces the import.

## Checks

Prerequisites: Go 1.27+, Docker, PostgreSQL; for `make ci-e2e`, Node.js 22+ and `cd e2e && npm ci && npx playwright install chromium`.

```bash
cp .env.example .env   # set DATABASE_URL
make test
make lint              # default build and -tags disgotest
make ci                # vet/lint both builds, race tests, -tags disgotest tests, parity check; needs oracle-results.json
make oracle-up         # reference Discourse (Docker)
make oracle-snapshot   # template disgo_snapshot
oracle/bin/fixture basic   # template disgo_fx_basic (fixtures/basic.yaml)
oracle/bin/fixture anon    # template disgo_fx_anon (guardian edge cases for anonymous reads)
make ci-oracle         # diff suite; writes oracle-results.json
make ci-e2e            # Playwright, reference and Disgo (make e2e is an alias)
make bench             # Spec §9 performance gate; writes bench-results.json, docs/parity/bench-M0b.md
make cover
```

Test data templates (`oracle/harness.TemplateFor`): `snapshot` → `disgo_snapshot`, `<name>` → `disgo_fx_<name>`
(`oracle/bin/fixture <name>`), `vol_<name>` → `disgo_vol_<name>` (`oracle/bin/volume <name> --seed S --users U --topics T --posts P`;
see `docs/parity/volume.md`). Every fixture is merged over `fixtures/_baseline.yaml` (bundled plugins off,
`has_login_hint` off), which `oracle/bin/volume` also applies; both builders then call
`POST /disgo-oracle/refresh-derived` (top topics, featured topics, category stats) before snapshotting. Cooking corpus: `go run ./cmd/cookcorpus` (`cook/corpus/README.md`); JS-runtime spike:
`make spike-cook` (ADR 0005).

Milestone rules (`parity/milestones.yaml`) are `kind` + glob on unit ids; `parity check` fails on a rule that
matches no unit. The glob cannot select by `client: true`, so M1 lists the client site settings (core and bundled plugins) explicitly;
regenerate them after a catch-up with `go run ./cmd/parity client-settings` (paste over M1's `site_setting` rules,
then `go run ./cmd/parity inventory`). A parity test fails while they are out of date.

`parity gate` needs `-bench-json` from `make bench` run at HEAD on a clean tree (a later commit may touch only
`docs/parity/bench-*.md`), and refuses otherwise.

Regenerate `PROGRESS.md` (needs local oracle results and `test.json` from `go test -json ./... > test.json`):

```bash
go run ./cmd/parity report -test-json test.json -oracle-json oracle-results.json -write
```
