.PHONY: test lint oracle-up oracle-snapshot oracle-routes

test:
	go test ./...

lint:
	golangci-lint run

oracle-up:
	oracle/bin/up

oracle-snapshot:
	oracle/bin/snapshot

oracle-routes:
	oracle/bin/dump-routes
