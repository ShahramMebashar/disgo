# M0b benchmark

Commit `v0.1-39-g867c0f6ebb9ac8685b0008a7b15933c867d4f06c`, generated 2026-12-05T20:55:25Z.

Gate: Disgo p95 <= reference p95 (+3% band), median of 5 runs, 16 clients, 20s per run, 10s warm-up per side.
Reference: official configuration (Sidekiq on, default workers, oracle plugin off).

| Unit | Ref p95 | Disgo p95 | Pass | Ref RSS | Disgo RSS | Note |
|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 13.649542ms | 451.791µs | true | 1021.0 MiB | 41.4 MiB | median of 5 runs, 16 clients, 20s each |

RSS: reference = whole container (pitchfork workers + sidekiq); Disgo = server process.

## Measurement caveats

- The reference runs behind Docker's port-forward (and a VM on macOS) while Disgo runs natively on loopback. This inflates reference latency and so flatters Disgo.
- The load generator shares the host with both sides.
- Running Disgo inside the same Docker network is planned for M1.

## How this benchmark runs

The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the M0b gate run requires it.
