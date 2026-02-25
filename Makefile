.PHONY: run test test-unit build proto lint migrate help

## help: print this help message
help:
	@echo "Usage:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## run: start the gRPC server (requires spanner emulator)
run:
	SPANNER_EMULATOR_HOST=localhost:9010 go run ./cmd/server/...

## build: compile the server binary to bin/server
build:
	go build -o bin/server ./cmd/server/...

## test: run E2E tests against the Spanner emulator
test:
	SPANNER_EMULATOR_HOST=localhost:9010 \
	go test ./tests/e2e/... -v -timeout 120s

## test-unit: run all unit tests (no emulator required)
test-unit:
	go test ./internal/... -v

## migrate: print reminder to use docker-compose
migrate:
	@echo "Start the emulator first with: docker-compose up -d"
	@echo "Migrations are applied automatically by the spanner-init container."
	@echo ""
	@echo "To apply manually:"
	@echo "  SPANNER_EMULATOR_HOST=localhost:9010 \\"
	@echo "  gcloud spanner databases ddl update product-catalog \\"
	@echo "    --instance=test-instance \\"
	@echo "    --ddl-file=migrations/001_initial_schema.sql"

## proto: regenerate Go code from the proto file (requires protoc + plugins)
proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/product/v1/product_service.proto

## lint: run golangci-lint
lint:
	golangci-lint run ./...
