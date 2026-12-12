.PHONY: db-up db-down db-logs migrate api test test-unit harness harness-fast harness-e2e contracts generate

# Local configuration lives in .env (copy from .env.example; never commit it). Loaded by the shell, so inline comments are safe.
LOAD_ENV = set -a && . ../../.env && set +a

# Integration tests create and drop their own databases on this server.
TEST_DATABASE_URL ?= postgres://postgres:gg_dev_only@localhost:55432/postgres?sslmode=disable
export TEST_DATABASE_URL

db-up:
	docker compose up -d --wait db

db-down:
	docker compose down

db-logs:
	docker compose logs -f db

# Applies goose migrations (00001 schema, 00002 seed) to DATABASE_URL.
migrate:
	cd services/api && $(LOAD_ENV) && go run ./cmd/api migrate

api:
	cd services/api && $(LOAD_ENV) && go run ./cmd/api serve

test:
	cd services/api && go vet ./... && go test ./... -count=1

test-unit:
	cd services/api && go test ./... -count=1 -short

harness:
	node scripts/harness.mjs --full

harness-fast:
	node scripts/harness.mjs --fast

harness-e2e:
	node scripts/harness.mjs --e2e

# Bundles the split OpenAPI contract into dist/, then regenerates the Go models and chi server interface.
contracts:
	npx --yes @redocly/cli@latest bundle packages/contracts/openapi/openapi.yaml -o packages/contracts/dist/openapi.bundled.yaml

generate: contracts
	cd services/api && go tool oapi-codegen -config oapi-codegen.yaml ../../packages/contracts/dist/openapi.bundled.yaml
	pnpm --filter @groomygaadi/contracts run types
