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

## Checks

```bash
cp .env.example .env   # set DATABASE_URL
make test
make lint
make ci                # needs oracle-results.json and test.json from make ci-oracle
make oracle-up         # reference Discourse (Docker)
make oracle-snapshot
make ci-oracle         # diff suite; writes oracle-results.json
make cover
```

Regenerate `PROGRESS.md` (needs local oracle results and `test.json` from `go test -json ./... > test.json`):

```bash
go run ./cmd/parity report -test-json test.json -oracle-json oracle-results.json -write
```
