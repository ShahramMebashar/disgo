.PHONY: test lint cover ci ci-oracle ci-e2e oracle-up oracle-snapshot oracle-routes oracle-volume-small spike-cook e2e bench bench-quick bench-dbtime

test:
	go test ./...

lint:
	golangci-lint run
	golangci-lint run --build-tags disgotest

# -p 4: each database test package drops and recreates every table in one
# transaction; more packages at once exhaust PostgreSQL's default lock table
# (max_locks_per_transaction 64), as on a 4-core CI runner they do not.
cover:
	bash -o pipefail -c 'go test -p 4 -count=1 -coverpkg=./... -coverprofile=cover.out ./... | grep -v "no test files"'
	@awk 'NR>1 {if (!($$1 in st)) {st[$$1]=$$2; hit[$$1]=0} if ($$3>0) hit[$$1]=1} END {for (b in st) {f=b; sub(":.*","",f); sub("/[^/]*$$","",f); n[f]+=st[b]; N+=st[b]; if (hit[b]) {c[f]+=st[b]; C+=st[b]}} for (k in n) if (n[k]>0) printf "%-28s %5.1f%%\n", k, 100*c[k]/n[k]; printf "%-28s %5.1f%%\n", "total", 100*C/N}' cover.out | sort

# Needs _reference/discourse (oracle/bin/fetch-reference makes a sparse one)
# and the oracle container (vendorassets -check reads the pinned image).
ci:
	go vet ./...
	go vet -tags disgotest ./...
	go run ./cmd/gensettings -check
	go run ./cmd/vendorassets -check
	golangci-lint run
	golangci-lint run --build-tags disgotest
	bash -o pipefail -c 'go test -p 4 -race -json ./... > test.json'
	go test -p 4 -tags disgotest ./...
	go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json $$([ -f bench-results.json ] && echo -bench-json bench-results.json)

ci-oracle:
	oracle/bin/ci

oracle-up:
	oracle/bin/up

oracle-snapshot:
	oracle/bin/snapshot

oracle-routes:
	oracle/bin/dump-routes

# Bulk volume template disgo_vol_small (fixture vol_small); see docs/parity/volume.md.
oracle-volume-small:
	oracle/bin/volume small --seed 1 --users 200 --topics 1000 --posts 10000

# JS-runtime spike (ADR 0005); v8go needs cgo and -tags v8go. Needs the oracle up.
spike-cook:
	go build -tags v8go -o /tmp/cookspike ./spike/cook/cmd/cookspike
	/tmp/cookspike -engines goja,v8go,node -corpus cook/corpus/spec.jsonl,cook/corpus/generated.jsonl,cook/corpus/probes.jsonl -sample 1000 -sample-engines goja -seed 1 -recycle 1000 -out spike/cook/results.json
	/tmp/cookspike -no-reset -engines v8go -recycle 1000 -soak 100000 -corpus cook/corpus/generated.jsonl -out spike/cook/soak-v8go-recycle1000.json
	/tmp/cookspike -no-reset -engines v8go -recycle 250 -soak 100000 -corpus cook/corpus/generated.jsonl -out spike/cook/soak-v8go-recycle250.json

# Playwright end-to-end (reference + Disgo); needs Docker.
e2e: ci-e2e

ci-e2e:
	oracle/bin/e2e

# Spec §9 per-endpoint gate (2x floor, 10x target; manual: CI runners are too
# noisy to block on). Starts the bench reference and the containerized Disgo
# (compose profile "bench") and loads them from the in-network bench-runner; writes bench-results.json and
# docs/parity/bench-M1.md. Needs Docker.
# DISGO_COMMIT labels the image; cmd/bench refuses an image whose label is
# not the commit it records.
bench: export DISGO_COMMIT = $(shell git describe --always --dirty --abbrev=40)
bench: export DISGO_TAGS =
bench:
	cd oracle && docker compose --profile bench up -d --build disgo-bench discourse-bench
	cd oracle && docker compose --profile bench build bench-runner
	go run ./cmd/bench

# Smoke run (3 runs, 8s, 5s warm-up): writes bench-quick.json and
# bench-quick.md, which never back a gate.
bench-quick: export DISGO_COMMIT = $(shell git describe --always --dirty --abbrev=40)
bench-quick: export DISGO_TAGS =
bench-quick:
	cd oracle && docker compose --profile bench up -d --build disgo-bench discourse-bench
	cd oracle && docker compose --profile bench build bench-runner
	go run ./cmd/bench -quick

# Profiling run behind the profile: lines of bench/endpoints.yaml: the test
# build (-tags disgotest) reports X-Disgo-DB-Time per response and cmd/bench
# averages it. Writes bench-dbtime.json and docs/parity/bench-dbtime-M1.md (commit the report: parity check compares the profile: lines with it); neither backs a gate.
bench-dbtime: export DISGO_COMMIT = $(shell git describe --always --dirty --abbrev=40)
bench-dbtime:
	cd oracle && DISGO_TAGS=disgotest docker compose --profile bench up -d --build disgo-bench discourse-bench
	cd oracle && docker compose --profile bench build bench-runner
	go run ./cmd/bench -db-time -quick
