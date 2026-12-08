# 6. Performance gate: 2× floor, 10× target, in-network measurement

Date: 2026-12-06

## Status

Accepted. User decision of 2026-12-06. Supersedes the M0b rule "Disgo p95 ≤ Discourse p95".

## Context

Spec §1 gives "faster than Ruby/Rails" as the first reason Disgo exists. The M0b gate (Disgo p95 within 3% of, or below, the reference p95) was too weak to protect that goal: an endpoint 1.03× slower than Discourse passed. M0b also measured the two sides from different network positions. The reference ran behind Docker's port-forward (and a VM on macOS) while Disgo ran natively on loopback, which inflates reference latency and flatters Disgo.

## Decision

**Gate.** Per endpoint, from the median of 3 runs (5 until 2026-12-08; see "Gate parameters" below):

- **Floor (blocking):** Disgo p95 × 2 ≤ reference p95, with the ±3% noise band (`Passes`: `disgo*2*100 <= ref*103`).
- **Target:** at least 10× (`Speedup = ref p95 / disgo p95`). The goal is stated in spec §1.
- **Profile rule:** an endpoint below 10× must carry a `profile:` in `bench/endpoints.yaml` (the DB-time share and the dominant cost, for example "db 70%: topic list query"). `EndpointResult.Gate()` is true when the floor holds and either the speedup is at least 10× or a profile is present. A profile never rescues a miss of the floor.
- **Headline targets (published, not blocking):** 10× throughput on read endpoints, and at most 10% of the reference's RSS.

**Method.** Both sides are measured through the Docker network:

- Disgo runs as a container (`Dockerfile`, default build without the `disgotest` tag, CGO off, distroless runtime) in the same compose project as the reference (`disgo-bench`, bench profile, `127.0.0.1:8100:8000`). The reference is `discourse-bench` on `127.0.0.1:9393`.
- The container uses `DATABASE_URL=postgres://postgres:disgo@postgres:5432/disgo_app`, `REDIS_URL=redis://redis:6379/3` (its own Redis DB; the reference uses 2), `APP_ENV=production` and `APP_URL=http://localhost:8100`, so TrustHosts accepts `Host: localhost:8100`.
- `cmd/bench` resets both databases from the fixture template and restarts both containers per endpoint, unless nothing changed since the last reset (same template name and `pg_database` OID, and both target databases still the ones that reset created, by OID, in `oracle/out/bench-stamp.json`; containers up). An oracle or e2e run that recreates `disgo_app` therefore forces the next reset. The benchmarked endpoints are read-only.
- RSS is the whole container for both sides.
- `-disgo-native` keeps the old native mode. Its report is labelled "native (biased)", and `BenchFresh` refuses it.

**Quick mode.** `cmd/bench -quick` (`make bench-quick`) runs 3 runs of 8 s after a 5 s warm-up and writes `bench-quick.json`. The results carry `"quick": true`, and `BenchFresh` refuses them: a smoke run never backs a gate.

## Measurements

Test machine: macOS arm64 (Apple M3 Max), Docker Desktop, `/srv/status`, 16 clients, `snapshot` fixture.

| Run | Ref p95 | Disgo p95 | Speedup | Ref RSS | Disgo RSS |
|---|---|---|---|---|---|
| M0b, native Disgo (biased) | 13.65 ms | 0.45 ms | 30.2× | 1021.0 MiB | 41.4 MiB (process) |
| M1, in-network, full (5 × 20 s) | 15.80 ms | 1.44 ms | 11.0× | 1158.1 MiB | 25.7 MiB (container) |
| M1, in-network, quick (3 × 8 s) | 15.64 ms | 1.44 ms | 10.9× | 1130.5 MiB | 22.1 MiB (container) |

The in-network figure is the honest one. Disgo's p95 grows from 0.45 ms to 1.44 ms once its requests also cross Docker's port-forward, so the native speedup (30×) overstated the gain by almost 3×. `/srv/status` still passes the 2× floor and the 10× target. The full report is `docs/parity/bench-M1.md`. It was generated from a tree with uncommitted changes, so rerun `make bench` on a clean checkout before a gate.

`/srv/status` does no database work, so it says nothing yet about reconnection of the containerized Disgo's pool after a database reset. `cmd/bench` restarts the container after a reset, so the pool starts clean. The first DB-backed endpoint must prove the reset path.

**In-network load (amended 2026-12-07, Task 9b).**
- **Reason.** On Docker Desktop for macOS, the host-to-container port-forward caps throughput at about 270 MB/s. A static 62 KB asset served by Disgo tops out at 4,524 req/s ≈ 272 MB/s. Disgo's cache hits for `/latest.json` (48 KB) reached ≈ 224 MB/s, `/top.json` (82 KB) ≈ 255 MB/s, and `/latest` (248 KB) ≈ 269 MB/s, while a 2 KB list ran at 13,700 req/s. Any endpoint whose body is over a few tens of KB therefore measured the pipe, not the server.
- **Method.**
  - The `bench-runner` service (bench profile, `Dockerfile.bench-runner`, `cmd/benchload`) generates the load from inside the compose network.
  - `cmd/bench` still resets the databases, restarts and checks the containers, waits for readiness, warms up and reads RSS from the host. For each warm-up and run it starts `docker compose run --rm bench-runner` against `http://discourse-bench:3000` and `http://disgo-bench:8000`, and reads that run's p95 as JSON from stdout.
  - Each side gets the Host header its port-forwarded URL would send (`localhost:9393`, `localhost:8100`). TrustHosts, the reference's hostname and both anon-cache keys therefore see the same requests as before.
- **Diagnostics.** The old host-side load stays as `-via-port-forward` (results marked `port_forward`) and `-disgo-native`. `BenchFresh` refuses both.
- **Spread.** Every endpoint records the lowest and highest per-run p95 of each side next to the median (results `*_p95_min_ns`/`*_p95_max_ns`, and a spread column in the report), so run-to-run variance is visible.
- **Commit label.** `make bench` and `make bench-quick` export `DISGO_COMMIT` from `go run ./cmd/parity commit` (`git describe --long --always --abbrev=40`, `-dirty` for any change, untracked files included, outside the evidence-only paths), so the image label matches the commit the results record.

**Same page on both sides (amended 2026-12-07, Task 9b).** Every benchmarked request carries the same headers to both sides. An endpoint's `user_agent:` in `bench/endpoints.yaml` sets the `User-Agent`. When it is unset, HTML endpoints (no `.json` extension) are requested as a desktop Chrome browser, and `.json` endpoints keep Go's default user agent. Go's `Go-http-client/1.1` is a crawler to the reference, so before this rule `/latest` compared the reference's 76 KB crawler view with Disgo's 134 KB browser page. Crawler-view HTML is benched as separate endpoints with a crawler `user_agent:` once Task 13 ports the crawler views.

**Fingerprint checks (note, Task 9b).**
- The shared settings snapshot and the list categories are revalidated by one fingerprint query each per request. These queries hash the `site_settings` and `categories` rows, so their cost grows with those tables.
- The reference invalidates its in-process copies through MessageBus instead, with no per-request query.
- Revisit, for example with MessageBus invalidation or a bounded recheck interval, if profiles show the fingerprint queries mattering on larger sites.

**DB-time profiles and split runs (amended 2026-12-08, Task 15).**
- **Profiles from measurement.** The test build (`-tags disgotest`) installs a `QueryListener` that sums each request's query durations, and a first global middleware that sends them as `X-Disgo-DB-Time` (ns), with `X-Disgo-DB-Queries` and `X-Disgo-Server-Time` (ns, the first middleware to the built response). `cmd/bench -db-time` (`make bench-dbtime`) builds the bench image with `TAGS=disgotest` and averages the headers per endpoint over every response; its results carry `"db_time": true` and its report a DB-time table. `BenchFresh` refuses those results, and a gate run refuses an image whose `app.disgo.tags` label is not empty. Every `profile:` in `bench/endpoints.yaml` is written from such a run: the DB share is DB time over server time.
- **Split runs.** A full gate run (3 × 10 s per side after a 5 s warm-up, 18 endpoints) takes about 25 minutes; at the earlier 5 × 20 s it took about 70. `-only <units>` runs some endpoints and `-merge` merges them into the results file, refusing results of another commit or mode; the merged file keeps the order of `bench/endpoints.yaml`. A step's own report (`docs/parity/bench-*.md`) does not make the next step's commit dirty.
- **Reset stamp.** The stamp also records the OIDs of both target databases, so an oracle or e2e run that recreates `disgo_app` forces the next reset (before, the bench skipped it and Disgo answered 404 on `vol_small`).
- **Committed DB-time report.** The DB-time run's report is committed as `docs/parity/bench-dbtime-<milestone>.md` (test build, diagnostic only), and `parity check` refuses a `profile:` whose DB share differs from it by more than rounding (1 point) or that it lacks.
- **No hidden re-runs.** Each result records its run parameters (runs, duration, clients, warm-up), its fixture template and OID, when it was measured and its attempt count. `-merge` refuses other parameters or a rebuilt template, and re-measuring an endpoint the file holds needs `-replace`; the earlier result stays in the file and the report lists it. `BenchFresh` requires the gate parameters (`bench.GateParams`) on every endpoint, and treats the bench reports, the milestone plan and its gate checklist as evidence-only (ticking or signing them after the run keeps the results fresh, and `cmd/bench` does not count them as a dirty tree).
- **What the profiles show (M1).** Most cached endpoints spend 0.25–0.37 ms of their server time on one query, the settings fingerprint check (see "Fingerprint checks" above); the rest is the Redis read of the stored body and, for HTML, the placeholder swap. `/user_actions` spent 30 ms of server time outside the database: 14% of its CPU compiled `strings.Replacer`s per excerpt; building them once took its Disgo p95 from 41.5 ms to 13.5 ms in the DB-time runs (4.3x to 13.4x), and to 12.85 ms (13.9x against 178 ms) in the 5 × 20 s gate run at commit 415d9f7; `docs/parity/bench-M1.md` holds the current gate run.

**Gate parameters (maintainer's decision, 2026-12-08).** A gate run measures each endpoint 3 times for 10 s per side after a 5 s warm-up, with 16 clients (`bench.GateParams`), instead of 5 × 20 s after 10 s. The measured run-to-run spread is small (Disgo ±2%, reference ±8% around the median), and short runs agree with full ones: `/latest.json` measured 5.5x in a 3 × 8 s run and 6.2x in the 5 × 20 s run, and the other endpoints moved by similar margins. The 2x floor, the in-network mode, the profile rule, the `-replace` and attempt tracking and every freshness check are unchanged. Quick mode (3 × 8 s after 5 s, `-quick`) stays a distinct smoke run that `BenchFresh` refuses (`"quick": true`).

## Consequences

- Endpoints that stay near the floor (for example DB-bound lists) need a profile entry; the profile is review evidence, not an excuse to skip optimizing.
- The load generator shares the host with both sides, and Docker's port-forward adds a latency floor of about 1 ms, which caps the measurable speedup on very fast endpoints.
- Spec §1, §3 and §9 are updated to match.
