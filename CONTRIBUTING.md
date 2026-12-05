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

## Checks

```bash
make test
make lint
```
