.PHONY: test lint ci ci-oracle oracle-up oracle-snapshot oracle-routes

test:
	go test ./...

lint:
	golangci-lint run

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
