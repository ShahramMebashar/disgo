# M0b benchmark

Gate: Disgo p95 <= reference p95 (+3% band), median of 5 runs, 16 clients, 20s per run.
Reference: official configuration (Sidekiq on, default workers, oracle plugin off).

| Unit | Ref p95 | Disgo p95 | Pass |
|---|---|---|---|
| `route:GET /srv/status` | 13.136459ms | 444.958µs | true |

RSS: reference 1091.6 MiB (container: pitchfork workers + sidekiq), Disgo 41.2 MiB (server process).
