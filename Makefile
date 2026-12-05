.PHONY: test lint cover ci ci-oracle oracle-up oracle-snapshot oracle-routes

test:
	go test ./...

lint:
	golangci-lint run

cover:
	bash -o pipefail -c 'go test -count=1 -coverpkg=./... -coverprofile=cover.out ./... | grep -v "no test files"'
	@awk 'NR>1 {if (!($$1 in st)) {st[$$1]=$$2; hit[$$1]=0} if ($$3>0) hit[$$1]=1} END {for (b in st) {f=b; sub(":.*","",f); sub("/[^/]*$$","",f); n[f]+=st[b]; N+=st[b]; if (hit[b]) {c[f]+=st[b]; C+=st[b]}} for (k in n) if (n[k]>0) printf "%-28s %5.1f%%\n", k, 100*c[k]/n[k]; printf "%-28s %5.1f%%\n", "total", 100*C/N}' cover.out | sort

ci:
	go vet ./...
	golangci-lint run
	bash -o pipefail -c 'go test -race -json ./... > test.json'
	go run ./cmd/parity check -test-json test.json -oracle-json oracle-results.json

ci-oracle:
	oracle/bin/ci

oracle-up:
	oracle/bin/up

oracle-snapshot:
	oracle/bin/snapshot

oracle-routes:
	oracle/bin/dump-routes
