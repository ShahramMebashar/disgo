# M1 benchmark

Commit `v0.2-2-g95d576259513ca62263b2021ab12d27d832cec16-dirty`, generated 2026-12-06T09:44:00Z.

Mode: in-network (containerized Disgo and the reference behind the same Docker port-forward).

Gate (spec §9, ADR 0006): Disgo p95 x 2 <= reference p95 (+3% band) is the blocking floor; 10x is the target, and an endpoint below 10x must carry a profile. Median of 5 runs, 16 clients, 20s per run, 10s warm-up per side.
Reference: official configuration (Sidekiq on, default workers, oracle plugin off).

| Unit | Ref p95 | Disgo p95 | Speedup | Gate | Ref RSS | Disgo RSS | Profile | Note |
|---|---|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 15.800042ms | 1.436417ms | 11.0x | true | 1158.1 MiB | 25.7 MiB |  | median of 5 runs, 16 clients, 20s each |

RSS: reference = whole container (pitchfork workers + sidekiq); Disgo = whole container.

## Measurement caveats

- Both sides are measured from the host through Docker's port-forward, in the same compose network and against the same Postgres.
- The load generator shares the host with both sides.

## How this benchmark runs

The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. `make bench-quick` is a smoke run. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the gate run requires it.
