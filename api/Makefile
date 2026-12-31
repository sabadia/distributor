.PHONY: run openapi verify db db-stop

DB_NAME = distributor-test-db
DOCKER ?= $(shell command -v docker || command -v podman)
DB_PORT = 55432
export TEST_DATABASE_URL ?= postgres://postgres:postgres@127.0.0.1:$(DB_PORT)/postgres?sslmode=disable

run:
	go run ./cmd/server

openapi:
	go run ./cmd/server openapi > openapi.json

# Throwaway PostgreSQL for tests, kept in memory.
db:
	@$(DOCKER) inspect $(DB_NAME) >/dev/null 2>&1 || $(DOCKER) run -d --rm --name $(DB_NAME) \
		-e POSTGRES_PASSWORD=postgres -p 127.0.0.1:$(DB_PORT):5432 \
		--tmpfs /var/lib/postgresql mirror.gcr.io/library/postgres:18 >/dev/null
	@until $(DOCKER) exec $(DB_NAME) pg_isready -q -h 127.0.0.1; do sleep 1; done

db-stop:
	-$(DOCKER) stop $(DB_NAME)

verify: db
	test -z "$$(golangci-lint fmt --diff)"
	golangci-lint run
	go test -race ./...
