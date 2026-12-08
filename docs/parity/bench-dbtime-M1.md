# M1 DB-time profile (test build, never backs a gate)

Commit `v0.2-131-g22053685e0d633c0e3e396d008187210d80c4784`, generated 2026-12-08T08:11:12Z.

Diagnostic evidence only: Disgo ran the test build (`-tags disgotest`), which reports each request's database time; its latencies are not the gate's. The DB shares below are the source of every `profile:` line in `bench/endpoints.yaml` (`parity check` compares them).

Mode: in-network (the bench-runner container loads both containerized sides by service name on the compose network).

Gate (spec §9, ADR 0006): Disgo p95 x 2 <= reference p95 (+3% band) is the blocking floor; 10x is the target, and an endpoint below 10x must carry a profile. Median of 3 runs, 16 clients, 8s per run, 5s warm-up per side.
Reference: official configuration (Sidekiq on, default workers, oracle plugin off).

| Unit | Ref p95 | Ref spread | Disgo p95 | Disgo spread | Speedup | Gate | Ref RSS | Disgo RSS | Parameters | Fixture | Measured | Attempts | Profile | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 12.4455ms | 12.436ms–12.671959ms | 502.333µs | 499.542µs–505.958µs | 24.8x | true | 1057.8 MiB | 25.2 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_snapshot (OID 33577) | 2026-12-08T07:54:24Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /latest.:format` | 7.792042ms | 7.644292ms–7.799416ms | 1.374333ms | 1.368375ms–1.382958ms | 5.7x | true | 1221.6 MiB | 46.1 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T07:55:45Z | 1 | db 48%: anonymous-cache hit: one query, the settings fingerprint (0.25 of 0.53 ms server time), then the Redis read of the 48 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /c/*category_slug_path_with_id/l/latest` | 7.356875ms | 7.3445ms–7.411292ms | 1.0305ms | 1.015833ms–1.045542ms | 7.1x | true | 1319.9 MiB | 68.3 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T07:57:06Z | 1 | db 48%: anonymous-cache hit: one query, the settings fingerprint (0.25 of 0.53 ms server time), then the Redis read of the 48 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /top.:format` | 7.837084ms | 7.779125ms–7.948416ms | 1.508916ms | 1.502291ms–1.541583ms | 5.2x | true | 1453.1 MiB | 96.6 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T07:58:13Z | 1 | db 44%: anonymous-cache hit: one query, the settings fingerprint (0.26 of 0.59 ms server time), then the Redis read of the 82 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /latest` | 15.927667ms | 15.790958ms–16.399167ms | 3.610583ms | 3.608083ms–3.642625ms | 4.4x | true | 1916.9 MiB | 94.8 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T07:59:21Z | 1 | db 19%: anonymous-cache hit of the 248 KB browser page: one query, the settings fingerprint (0.37 of 1.99 ms server time); the rest is the Redis read and the CSP-nonce/track-view placeholder swap over the body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /` | 17.613167ms | 16.420167ms–17.636375ms | 3.611458ms | 3.580083ms–3.63275ms | 4.9x | true | 1918.0 MiB | 97.2 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:00:47Z | 1 | db 18%: anonymous-cache hit of the homepage (the latest list page): one query, the settings fingerprint (0.36 of 1.96 ms server time); the rest is the Redis read and the placeholder swap over the 248 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /site` | 18.994666ms | 18.936167ms–19.107083ms | 2.250208ms | 2.230416ms–2.256708ms | 8.4x | true | 1703.9 MiB | 91.6 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:01:55Z | 1 | db 54%: two queries, the settings fingerprint and the store/site.DataVersion fingerprint (0.71 of 1.31 ms server time), then the Redis read of the 70 KB site_json; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /categories.:format` | 7.602583ms | 7.484375ms–7.998125ms | 1.195542ms | 1.1815ms–1.214ms | 6.4x | true | 1708.0 MiB | 89.7 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:03:02Z | 1 | db 53%: anonymous-cache hit: one query, the settings fingerprint (0.25 of 0.47 ms server time), then the Redis read of the 12 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `action:categories#index` | 14.421625ms | 13.780958ms–14.710459ms | 3.139584ms | 3.128458ms–3.2005ms | 4.6x | true | 1878.0 MiB | 91.1 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:04:09Z | 1 | db 21%: anonymous-cache hit of the browser page: one query, the settings fingerprint (0.32 of 1.53 ms server time); the rest is the Redis read and the placeholder swap over the body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /t/:topic_id.:format` | 8.466875ms | 7.842084ms–9.47925ms | 1.42875ms | 1.414458ms–1.450458ms | 5.9x | true | 1736.7 MiB | 91.8 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:05:16Z | 1 | db 48%: anonymous-cache hit: one query, the settings fingerprint (0.28 of 0.57 ms server time), then the Redis read of the 62 KB topic view; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /t/:slug/:topic_id` | 14.90375ms | 13.671083ms–16.325084ms | 3.528875ms | 3.500041ms–3.578292ms | 4.2x | true | 1902.6 MiB | 99.4 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:06:43Z | 1 | db 18%: anonymous-cache hit of the browser topic page: one query, the settings fingerprint (0.36 of 1.97 ms server time); the rest is the Redis read and the placeholder swap over the body; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /u/:username.json` | 63.030125ms | 61.415416ms–65.524542ms | 2.409ms | 2.39ms–2.489708ms | 26.2x | true | 1833.0 MiB | 85.4 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:07:50Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /u/:username/summary` | 34.032833ms | 30.745375ms–34.314792ms | 1.658917ms | 1.635417ms–1.694333ms | 20.5x | true | 1834.0 MiB | 67.7 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:08:57Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /user_actions` | 168.467041ms | 163.593792ms–169.56375ms | 12.987584ms | 12.979292ms–13.563166ms | 13.0x | true | 1838.1 MiB | 100.0 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:10:05Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `route:GET /about` | 32.740042ms | 32.615583ms–33.455542ms | 1.953292ms | 1.888667ms–2.068709ms | 16.8x | true | 1845.2 MiB | 74.5 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:11:30Z | 1 |  | median of 3 runs, 16 clients, 8s each |
| `action:list#latest` | 9.869125ms | 9.057125ms–10.280042ms | 1.829083ms | 1.782041ms–1.854334ms | 5.4x | true | 1894.4 MiB | 103.6 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:12:37Z | 1 | db 37%: anonymous-cache hit of the crawler view: one query, the settings fingerprint (0.28 of 0.77 ms server time), then the Redis read; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `action:topics#show` | 8.810417ms | 8.775209ms–8.908416ms | 1.663042ms | 1.662417ms–1.683542ms | 5.3x | true | 1895.4 MiB | 95.0 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:13:44Z | 1 | db 39%: anonymous-cache hit of the crawler topic page: one query, the settings fingerprint (0.27 of 0.69 ms server time), then the Redis read; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |
| `route:GET /categories` | 9.201083ms | 8.277708ms–9.468792ms | 1.32575ms | 1.289833ms–1.359417ms | 6.9x | true | 1895.4 MiB | 88.0 MiB | 3 runs x 8s, 16 clients, 5s warm-up | disgo_vol_small (OID 34639) | 2026-12-08T08:14:51Z | 1 | db 47%: anonymous-cache hit of the crawler categories page: one query, the settings fingerprint (0.25 of 0.52 ms server time), then the Redis read; X-Disgo-DB-Time, make bench-dbtime | median of 3 runs, 16 clients, 8s each |

Spread: the lowest and highest per-run p95 around the median. Attempts: how many times the endpoint was measured into this file (`-merge -replace`).

No result was replaced: every endpoint was measured once.

## DB time (X-Disgo-DB-Time)

Means over every Disgo response of the runs. Server time runs from Disgo's first middleware to the built response (it excludes writing the body); the DB share is DB time over server time.

| Unit | Disgo p95 | Server time | DB time | DB share | Queries | Responses |
|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 502.333µs | 8µs | 0s | 0% | 0.0 | 1765281 |
| `route:GET /latest.:format` | 1.374333ms | 511µs | 250µs | 49% | 1.0 | 515516 |
| `route:GET /c/*category_slug_path_with_id/l/latest` | 1.0305ms | 402µs | 233µs | 58% | 1.0 | 646900 |
| `route:GET /top.:format` | 1.508916ms | 592µs | 264µs | 45% | 1.0 | 455345 |
| `route:GET /latest` | 3.610583ms | 1.972ms | 350µs | 18% | 1.0 | 162796 |
| `route:GET /` | 3.611458ms | 1.956ms | 348µs | 18% | 1.0 | 163975 |
| `route:GET /site` | 2.250208ms | 1.276ms | 703µs | 55% | 2.0 | 255535 |
| `route:GET /categories.:format` | 1.195542ms | 454µs | 244µs | 54% | 1.0 | 567404 |
| `action:categories#index` | 3.139584ms | 1.48ms | 305µs | 21% | 1.0 | 211747 |
| `route:GET /t/:topic_id.:format` | 1.42875ms | 537µs | 255µs | 47% | 1.0 | 494562 |
| `route:GET /t/:slug/:topic_id` | 3.528875ms | 1.909ms | 336µs | 18% | 1.0 | 168430 |
| `route:GET /u/:username.json` | 2.409ms | 1.497ms | 1.19ms | 79% | 6.0 | 230698 |
| `route:GET /u/:username/summary` | 1.658917ms | 798µs | 570µs | 71% | 2.0 | 380705 |
| `route:GET /user_actions` | 12.987584ms | 8.313ms | 2.992ms | 36% | 3.0 | 43857 |
| `route:GET /about` | 1.953292ms | 1.262ms | 1.092ms | 87% | 5.0 | 270570 |
| `action:list#latest` | 1.829083ms | 719µs | 270µs | 38% | 1.0 | 386417 |
| `action:topics#show` | 1.663042ms | 654µs | 262µs | 40% | 1.0 | 418853 |
| `route:GET /categories` | 1.32575ms | 512µs | 246µs | 48% | 1.0 | 513903 |

RSS: reference = whole container (pitchfork workers + sidekiq); Disgo = whole container.

## Measurement caveats

- Both sides are measured from the bench-runner container on the compose network, against the same Postgres; no traffic crosses Docker's port-forward.
- The load generator shares the machine (the Docker VM) with both sides.

## How this benchmark runs

The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. `make bench-quick` is a smoke run. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the gate run requires it.
