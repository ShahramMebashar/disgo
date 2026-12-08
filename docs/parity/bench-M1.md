# M1 benchmark

Commit `v0.2-125-g415d9f7721ebb5dd1a5c5f503148d9120617e8fa`, generated 2026-12-08T07:33:01Z.

Mode: in-network (the bench-runner container loads both containerized sides by service name on the compose network).

Gate (spec §9, ADR 0006): Disgo p95 x 2 <= reference p95 (+3% band) is the blocking floor; 10x is the target, and an endpoint below 10x must carry a profile. Median of 5 runs, 16 clients, 20s per run, 10s warm-up per side.
Reference: official configuration (Sidekiq on, default workers, oracle plugin off).

| Unit | Ref p95 | Ref spread | Disgo p95 | Disgo spread | Speedup | Gate | Ref RSS | Disgo RSS | Profile | Note |
|---|---|---|---|---|---|---|---|---|---|---|
| `route:GET /srv/status` | 13.706542ms | 13.475542ms–15.41325ms | 495.125µs | 492.333µs–516.917µs | 27.7x | true | 1175.6 MiB | 41.2 MiB |  | median of 5 runs, 16 clients, 20s each |
| `route:GET /latest.:format` | 8.893041ms | 8.445416ms–9.500542ms | 1.426917ms | 1.403708ms–1.639083ms | 6.2x | true | 1298.4 MiB | 83.7 MiB | db 48%: anonymous-cache hit: one query, the settings fingerprint (0.25 of 0.53 ms server time), then the Redis read of the 48 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /c/*category_slug_path_with_id/l/latest` | 8.23425ms | 8.006583ms–8.698042ms | 1.044959ms | 1.009792ms–1.056709ms | 7.9x | true | 1332.2 MiB | 75.5 MiB | db 48%: anonymous-cache hit: one query, the settings fingerprint (0.25 of 0.53 ms server time), then the Redis read of the 48 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /top.:format` | 9.222042ms | 8.601625ms–9.375875ms | 1.557041ms | 1.516ms–1.580917ms | 5.9x | true | 1479.7 MiB | 90.3 MiB | db 44%: anonymous-cache hit: one query, the settings fingerprint (0.26 of 0.59 ms server time), then the Redis read of the 82 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /latest` | 16.987667ms | 15.560833ms–19.361ms | 3.733166ms | 3.594834ms–3.787958ms | 4.6x | true | 1933.3 MiB | 109.1 MiB | db 19%: anonymous-cache hit of the 248 KB browser page: one query, the settings fingerprint (0.37 of 1.99 ms server time); the rest is the Redis read and the CSP-nonce/track-view placeholder swap over the body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /` | 16.499083ms | 14.340666ms–18.260125ms | 3.701416ms | 3.599125ms–3.893125ms | 4.5x | true | 1941.5 MiB | 108.6 MiB | db 18%: anonymous-cache hit of the homepage (the latest list page): one query, the settings fingerprint (0.36 of 1.96 ms server time); the rest is the Redis read and the placeholder swap over the 248 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /site` | 22.09475ms | 20.766458ms–22.8525ms | 2.426458ms | 2.237125ms–2.449291ms | 9.1x | true | 1736.7 MiB | 100.1 MiB | db 54%: two queries, the settings fingerprint and the store/site.DataVersion fingerprint (0.71 of 1.31 ms server time), then the Redis read of the 70 KB site_json; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /categories.:format` | 8.523209ms | 8.483ms–8.944542ms | 1.195583ms | 1.187583ms–1.296125ms | 7.1x | true | 1739.8 MiB | 107.0 MiB | db 53%: anonymous-cache hit: one query, the settings fingerprint (0.25 of 0.47 ms server time), then the Redis read of the 12 KB body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `action:categories#index` | 12.981541ms | 12.37125ms–14.226541ms | 3.186708ms | 3.158458ms–3.256125ms | 4.1x | true | 1918.0 MiB | 103.3 MiB | db 21%: anonymous-cache hit of the browser page: one query, the settings fingerprint (0.32 of 1.53 ms server time); the rest is the Redis read and the placeholder swap over the body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /t/:topic_id.:format` | 8.593667ms | 8.382042ms–9.031833ms | 1.4105ms | 1.393167ms–1.457916ms | 6.1x | true | 1847.3 MiB | 97.0 MiB | db 48%: anonymous-cache hit: one query, the settings fingerprint (0.28 of 0.57 ms server time), then the Redis read of the 62 KB topic view; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /t/:slug/:topic_id` | 15.411875ms | 13.840583ms–17.620459ms | 3.4805ms | 3.455625ms–3.506792ms | 4.4x | true | 1949.7 MiB | 112.4 MiB | db 18%: anonymous-cache hit of the browser topic page: one query, the settings fingerprint (0.36 of 1.97 ms server time); the rest is the Redis read and the placeholder swap over the body; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /u/:username.json` | 62.22175ms | 59.698583ms–65.699667ms | 2.364792ms | 2.352167ms–2.673625ms | 26.3x | true | 1983.5 MiB | 93.1 MiB |  | median of 5 runs, 16 clients, 20s each |
| `route:GET /u/:username/summary` | 29.77675ms | 29.178291ms–33.244ms | 1.606625ms | 1.59575ms–1.6185ms | 18.5x | true | 1984.5 MiB | 94.9 MiB |  | median of 5 runs, 16 clients, 20s each |
| `route:GET /user_actions` | 178.257125ms | 166.869125ms–184.772876ms | 12.854042ms | 12.707167ms–12.931375ms | 13.9x | true | 1988.6 MiB | 129.8 MiB |  | median of 5 runs, 16 clients, 20s each |
| `route:GET /about` | 32.25275ms | 31.082333ms–35.203125ms | 1.888875ms | 1.873958ms–1.966583ms | 17.1x | true | 1996.8 MiB | 78.0 MiB |  | median of 5 runs, 16 clients, 20s each |
| `action:list#latest` | 9.383ms | 9.163417ms–9.559917ms | 1.761792ms | 1.75075ms–1.7655ms | 5.3x | true | 1998.8 MiB | 111.3 MiB | db 37%: anonymous-cache hit of the crawler view: one query, the settings fingerprint (0.28 of 0.77 ms server time), then the Redis read; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `action:topics#show` | 9.482334ms | 9.378292ms–9.535125ms | 1.62875ms | 1.622458ms–1.640958ms | 5.8x | true | 1999.9 MiB | 114.6 MiB | db 39%: anonymous-cache hit of the crawler topic page: one query, the settings fingerprint (0.27 of 0.69 ms server time), then the Redis read; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |
| `route:GET /categories` | 8.948667ms | 8.872417ms–8.982542ms | 1.286459ms | 1.277584ms–1.301166ms | 7.0x | true | 2000.9 MiB | 112.7 MiB | db 47%: anonymous-cache hit of the crawler categories page: one query, the settings fingerprint (0.25 of 0.52 ms server time), then the Redis read; X-Disgo-DB-Time, make bench-dbtime | median of 5 runs, 16 clients, 20s each |

Spread: the lowest and highest per-run p95 around the median.

RSS: reference = whole container (pitchfork workers + sidekiq); Disgo = whole container.

## Measurement caveats

- Both sides are measured from the bench-runner container on the compose network, against the same Postgres; no traffic crosses Docker's port-forward.
- The load generator shares the machine (the Docker VM) with both sides.

## How this benchmark runs

The benchmark is manual: `make bench`, or the `workflow_dispatch` trigger of the CI workflow. It is not a blocking CI job, because shared CI runners make timing too noisy to gate on. `make bench-quick` is a smoke run. CI's `parity` job passes `-bench-json bench-results.json` only when that file is present; the gate run requires it.
