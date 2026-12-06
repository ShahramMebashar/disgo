# M0b refactor gate (spec §9: refactor definition of done)

- [x] Lint clean; cyclomatic <= 15 (gocyclo) and file length <= 500 lines (tests/arch): `make ci` runs golangci-lint; `tests/arch/filelength_test.go` enforces the length limit
- [x] No new TODO without a linked issue: `grep -rE 'TODO|FIXME'` over Go, TS, shell, YAML and Makefile sources finds none
- [x] Duplicate code above the threshold is removed: the `dupl` linter runs in `make ci`
- [x] Public package APIs documented: every exported identifier in non-test Go code has a doc comment (checked with a go/ast scan in the M0b refactor pass)
- [x] ADRs updated for any decision made during the milestone: ADR 0003 (reference pin), ADR 0004 (tooling exemption, now listing the M0b tooling directories) and ADR 0005 (JS runtime)
- [x] Coverage >= baseline in docs/parity/coverage-M0a.txt: docs/parity/coverage-M0b.txt compares package by package with the M0a baseline

Signed-off-by: Shahram
