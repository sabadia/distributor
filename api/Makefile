.PHONY: run openapi verify

run:
	go run ./cmd/server

openapi:
	go run ./cmd/server openapi > openapi.json

verify:
	test -z "$$(golangci-lint fmt --diff)"
	golangci-lint run
	go test -race ./...
