# M1 DB-time profile (test build, never backs a gate)

Commit `v0.2-166-g6ad0026d32e765d3fd9d45b7d466e26d5b871305`, generated 2026-12-08T18:50:09Z.

Diagnostic evidence only: Disgo ran the test build (`-tags disgotest`), which reports each request's database time; its latencies are not the gate's. The DB shares below are the source of every `profile:` line in `bench/endpoints.yaml` (`parity check` compares them).

Mode: in-network (the bench-runner container loads both containerized sides by service name on the compose network).

Gate (spec §9, ADR 0006): Disgo p95 x 2 <= reference p95 (+3% band) is the blocking floor; 10x is the target, and an endpoint below 10x must carry a profile. Median of 3 runs, 16 clients, 8s per run, 5s warm-up per side.
Reference: official configuration (Sidekiq on, default workers, oracle plugin off).

| Unit | Ref p95 | Ref spread | Disgo p95 | Disgo spread | Speedup | Gate | Ref RSS | Disgo RSS | Body ref / disgo | Parameters | Fixture | Measured | Attempts | Profile | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 13.310334ms | 12.771292ms–13.48925ms | 503.541µs | 502.542µs–506.75µs | 26.4x | true | 1036.3 MiB | 28.0 MiB | 2 B / 2 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_snapshot (OID 63450) | 2026-12-08T18:33:00Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /latest.:format` | 7.879125ms | 7.729542ms–8.086792ms | 1.462083ms | 1.383958ms–1.554083ms | 5.4x | true | 1222.7 MiB | 58.7 MiB | 47991 B / 47991 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:34:22Z | 1 | db 49%: 1 query, 0.25 of 0.51 ms server time; anonymous-cache hit: the one query is the settings fingerprint, then the Redis read of the stored list (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /c/*category_slug_path_with_id/l/latest` | 7.514125ms | 7.399083ms–7.882708ms | 1.057334ms | 1.047584ms–1.075459ms | 7.1x | true | 1318.9 MiB | 49.9 MiB | 2236 B / 2236 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:35:43Z | 1 | db 58%: 1 query, 0.23 of 0.40 ms server time; anonymous-cache hit: the one query is the settings fingerprint, then the Redis read of the stored list (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /top.:format` | 8.245291ms | 7.760666ms–8.913542ms | 1.58125ms | 1.556042ms–1.683583ms | 5.2x | true | 1459.2 MiB | 72.0 MiB | 81558 B / 81558 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:36:50Z | 1 | db 45%: 1 query, 0.26 of 0.59 ms server time; anonymous-cache hit: the one query is the settings fingerprint, then the Redis read of the stored list (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /latest` | 15.514459ms | 15.276666ms–16.063125ms | 3.540708ms | 3.514041ms–3.62975ms | 4.4x | true | 1822.7 MiB | 95.4 MiB | 254687 B / 247722 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:38:28Z | 1 | db 18%: 1 query, 0.35 of 1.97 ms server time; anonymous-cache hit of the browser page: the one query is the settings fingerprint; the rest is the Redis read and the CSP-nonce/track-view placeholder swap over the body (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /` | 17.268625ms | 16.255708ms–17.453125ms | 3.536875ms | 3.522917ms–3.537458ms | 4.9x | true | 1833.0 MiB | 79.4 MiB | 254951 B / 247982 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:39:35Z | 1 | db 18%: 1 query, 0.35 of 1.96 ms server time; anonymous-cache hit of the homepage (the latest page): the one query is the settings fingerprint; the rest is the Redis read and the placeholder swap over the body (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /site` | 21.678042ms | 19.057541ms–22.486458ms | 2.746375ms | 2.660083ms–2.81725ms | 7.9x | true | 1671.2 MiB | 102.0 MiB | 60927 B / 69612 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:40:43Z | 1 | db 55%: 2 queries, 0.70 of 1.28 ms server time; the settings fingerprint and the store/site.DataVersion fingerprint, then the Redis read of the cached site_json (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /categories.:format` | 8.284125ms | 7.921042ms–8.396125ms | 1.26225ms | 1.241ms–1.275834ms | 6.6x | true | 1573.9 MiB | 93.4 MiB | 21216 B / 21216 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:41:50Z | 1 | db 54%: 1 query, 0.24 of 0.45 ms server time; anonymous-cache hit: the one query is the settings fingerprint, then the Redis read of the stored list (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `action:categories#index` | 12.933292ms | 11.9945ms–16.0035ms | 3.071834ms | 3.036ms–3.270916ms | 4.2x | true | 1876.0 MiB | 105.0 MiB | 156932 B / 164862 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:42:58Z | 1 | db 21%: 1 query, 0.31 of 1.48 ms server time; anonymous-cache hit of the browser page: the one query is the settings fingerprint; the rest is the Redis read and the placeholder swap over the body (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /t/:topic_id.:format` | 7.84375ms | 7.7495ms–7.917208ms | 1.399834ms | 1.390708ms–1.412208ms | 5.6x | true | 1648.6 MiB | 115.8 MiB | 56760 B / 56760 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:44:28Z | 1 | db 47%: 1 query, 0.25 of 0.54 ms server time; anonymous-cache hit: the one query is the settings fingerprint, then the Redis read of the stored topic view (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /t/:slug/:topic_id` | 13.632791ms | 13.141917ms–14.698584ms | 3.477625ms | 3.387583ms–3.5015ms | 3.9x | true | 1850.4 MiB | 116.7 MiB | 240372 B / 241083 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:45:36Z | 1 | db 18%: 1 query, 0.34 of 1.91 ms server time; anonymous-cache hit of the browser topic page: the one query is the settings fingerprint; the rest is the Redis read and the placeholder swap over the body (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /u/:username.json` | 65.050042ms | 56.673708ms–68.57425ms | 2.447083ms | 2.438708ms–2.5505ms | 26.6x | true | 1830.9 MiB | 104.0 MiB | 1142 B / 1142 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:46:43Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /u/:username/summary` | 27.844041ms | 27.169209ms–27.968792ms | 1.67375ms | 1.665084ms–1.687333ms | 16.6x | true | 1831.9 MiB | 107.0 MiB | 10023 B / 10023 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:47:50Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /user_actions` | 163.632709ms | 163.402959ms–168.410251ms | 14.489458ms | 14.465417ms–14.493834ms | 11.3x | true | 1755.1 MiB | 135.5 MiB | 40287 B / 40287 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:48:58Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /about` | 30.140583ms | 30.042583ms–30.275542ms | 2.018958ms | 1.930208ms–2.023583ms | 14.9x | true | 1760.3 MiB | 99.9 MiB | 820 B / 816 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:50:29Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `action:list#latest` | 8.667666ms | 8.657709ms–8.770625ms | 1.808209ms | 1.781709ms–1.827542ms | 4.8x | true | 1784.8 MiB | 127.5 MiB | 76370 B / 59874 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:51:36Z | 1 | db 38%: 1 query, 0.27 of 0.72 ms server time; anonymous-cache hit of the crawler view: the one query is the settings fingerprint, then the Redis read (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `action:topics#show` | 8.702375ms | 8.660167ms–8.747042ms | 1.717292ms | 1.70625ms–1.723792ms | 5.1x | true | 1785.9 MiB | 115.8 MiB | 51709 B / 43720 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:52:44Z | 1 | db 40%: 1 query, 0.26 of 0.65 ms server time; anonymous-cache hit of the crawler topic page: the one query is the settings fingerprint, then the Redis read (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |
| `route:GET /categories` | 8.188042ms | 8.183375ms–8.305708ms | 1.320542ms | 1.319167ms–1.321583ms | 6.2x | true | 1785.9 MiB | 115.8 MiB | 8567 B / 6979 B | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 63570) | 2026-12-08T18:53:52Z | 1 | db 48%: 1 query, 0.25 of 0.51 ms server time; anonymous-cache hit of the crawler categories page: the one query is the settings fingerprint, then the Redis read (bench-dbtime-M1.md) | median of 3 runs, 16 clients, 8s each |

Spread: the lowest and highest per-run p95 around the median. Attempts: how many times the endpoint was measured into this file (`-merge -replace`).

No result was replaced: every endpoint was measured once.

## DB time (X-Disgo-DB-Time)

Means over every Disgo response of the runs. Server time runs from Disgo's first middleware to the built response (it excludes writing the body); the DB share is DB time over server time.

| Unit | Disgo p95 | Server time | DB time | DB share | Queries | Responses |
|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 503.541µs | 8µs | 0s | 0% | 0.0 | 1749424 |
| `route:GET /latest.:format` | 1.462083ms | 541µs | 259µs | 48% | 1.0 | 488485 |
| `route:GET /c/*category_slug_path_with_id/l/latest` | 1.057334ms | 409µs | 233µs | 57% | 1.0 | 633934 |
| `route:GET /top.:format` | 1.58125ms | 616µs | 270µs | 44% | 1.0 | 435176 |
| `route:GET /latest` | 3.540708ms | 1.9ms | 337µs | 18% | 1.0 | 168798 |
| `route:GET /` | 3.536875ms | 1.894ms | 337µs | 18% | 1.0 | 169317 |
| `route:GET /site` | 2.746375ms | 1.56ms | 926µs | 59% | 2.0 | 211970 |
| `route:GET /categories.:format` | 1.26225ms | 473µs | 249µs | 53% | 1.0 | 546927 |
| `action:categories#index` | 3.071834ms | 1.439ms | 315µs | 22% | 1.0 | 215776 |
| `route:GET /t/:topic_id.:format` | 1.399834ms | 528µs | 251µs | 48% | 1.0 | 500321 |
| `route:GET /t/:slug/:topic_id` | 3.477625ms | 1.856ms | 329µs | 18% | 1.0 | 172978 |
| `route:GET /u/:username.json` | 2.447083ms | 1.557ms | 1.245ms | 80% | 6.0 | 223005 |
| `route:GET /u/:username/summary` | 1.67375ms | 834µs | 604µs | 72% | 2.0 | 369258 |
| `route:GET /user_actions` | 14.489458ms | 9.339ms | 3.514ms | 38% | 3.0 | 39306 |
| `route:GET /about` | 2.018958ms | 1.283ms | 1.11ms | 87% | 5.0 | 266886 |
| `action:list#latest` | 1.808209ms | 710µs | 260µs | 37% | 1.0 | 391333 |
| `action:topics#show` | 1.717292ms | 664µs | 256µs | 39% | 1.0 | 415550 |
| `route:GET /categories` | 1.320542ms | 506µs | 238µs | 47% | 1.0 | 523062 |

RSS: reference = whole container (pitchfork workers + sidekiq); Disgo = whole container.

## Measurement caveats

- Both sides are measured from the bench-runner container on the compose network, against the same Postgres; no traffic crosses Docker's port-forward.
- The load generator shares the machine (the Docker VM) with both sides.

## How this benchmark runs

The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. `make bench-quick` is a smoke run. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the gate run requires it.
