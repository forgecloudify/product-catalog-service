# Product Catalog Service

A production-grade product catalog microservice built with Go, Google Cloud Spanner, and gRPC.  It demonstrates Domain-Driven Design (DDD), Clean Architecture, CQRS, the Golden Mutation Pattern, and the Transactional Outbox pattern.

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│  gRPC Transport  (internal/transport/grpc/product/)             │
│  Thin handlers: validate → map → delegate → map back           │
└──────────────────────────┬──────────────────────────────────────┘
                           │
          ┌────────────────┴───────────────────┐
          │                                    │
┌─────────▼──────────┐            ┌────────────▼────────────┐
│   Commands         │            │   Queries               │
│   (Use Cases)      │            │   (Read Model)          │
│   usecases/*/      │            │   queries/*/            │
└─────────┬──────────┘            └────────────┬────────────┘
          │                                    │
┌─────────▼──────────────────────────────────────────────────────┐
│  Domain Layer  (internal/app/product/domain/)                  │
│  Pure Go: aggregates, value objects, events, domain services   │
│  NO external imports                                           │
└─────────┬──────────────────────────────────────────────────────┘
          │
┌─────────▼──────────────────────────────────────────────────────┐
│  Infrastructure  (internal/app/product/repo/)                  │
│  Spanner implementation of contracts; returns mutations only   │
└─────────┬──────────────────────────────────────────────────────┘
          │
┌─────────▼──────────────────────────────────────────────────────┐
│  CommitPlan + Spanner Driver  (internal/pkg/commitplan/)       │
│  Aggregates mutations; applies atomically via client.Apply()   │
└────────────────────────────────────────────────────────────────┘
```

### Key Patterns

**Golden Mutation Pattern** — every write use case follows the same four steps:
1. Load or create domain aggregate
2. Call domain method (business rules enforced here)
3. Build a `commitplan.Plan` from repository mutations + outbox mutations
4. Apply the plan atomically via the committer

**CommitPlan** — a database-agnostic list of `Mutation` values that the Spanner driver translates into `[]*spanner.Mutation` and applies in a single `client.Apply()` call. This keeps use cases free of any Spanner-specific code.

**Transactional Outbox** — domain events are stored in the `outbox_events` table in the same Spanner transaction as the aggregate write. This guarantees at-least-once delivery once a separate processor reads and publishes them.

**CQRS** — commands go through domain aggregates and the mutation pipeline; queries bypass the domain and hit Spanner directly through the read model interface, returning pre-shaped DTOs.

**Change Tracking** — the `ChangeTracker` on each aggregate records which fields were modified. `UpdateMut` uses this to build a targeted `UPDATE` instead of overwriting every column.

---

## Tech Stack

| Concern | Technology |
|---|---|
| Language | Go 1.21 |
| Database | Google Cloud Spanner (emulator for local dev) |
| Transport | gRPC |
| Decimal arithmetic | `math/big.Rat` |
| Transaction management | `commitplan` (custom, in-repo) |
| Testing | `testify` + Spanner emulator |

---

## Project Structure

```
product-catalog-service/
├── cmd/server/main.go              # Service entry point
├── internal/
│   ├── app/product/
│   │   ├── domain/                 # Pure domain layer
│   │   ├── usecases/               # Write-side use cases
│   │   ├── queries/                # Read-side query handlers + DTOs
│   │   ├── contracts/              # Port interfaces
│   │   └── repo/                   # Spanner implementation
│   ├── models/
│   │   ├── m_product/              # Spanner row model for products
│   │   └── m_outbox/               # Spanner row model for outbox events
│   ├── transport/grpc/product/     # gRPC server handlers
│   ├── services/options.go         # DI container / wiring
│   └── pkg/
│       ├── commitplan/             # CommitPlan + Spanner driver
│       ├── committer/              # Committer interface
│       └── clock/                  # Time abstraction
├── proto/product/v1/               # Protobuf service definition
├── gen/product/v1/                 # Hand-written generated Go types
├── migrations/                     # Spanner DDL
├── tests/e2e/                      # End-to-end tests
├── docker-compose.yml
└── Makefile
```

---

## Setup & Running

### Prerequisites

- Go 1.21+
- Docker + Docker Compose
- `gcloud` CLI (optional, for manual migration)

### 1. Start the Spanner emulator

```bash
docker-compose up -d
```

This starts the emulator, creates the `test-instance` Spanner instance, creates the `product-catalog` database, and applies the DDL schema automatically via the `spanner-init` container.

### 2. Run migrations (manual, if needed)

```bash
make migrate
```

### 3. Run tests

```bash
# E2E tests (requires emulator on localhost:9010)
make test

# Unit tests (no emulator needed)
make test-unit
```

### 4. Start the gRPC server

```bash
make run
# Server listens on :50051
```

Environment variables:

| Variable | Default | Description |
|---|---|---|
| `SPANNER_PROJECT` | `test-project` | GCP project ID |
| `SPANNER_INSTANCE` | `test-instance` | Spanner instance ID |
| `SPANNER_DATABASE` | `product-catalog` | Spanner database ID |
| `SPANNER_EMULATOR_HOST` | — | Set to `localhost:9010` for emulator |
| `GRPC_PORT` | `50051` | Port the gRPC server listens on |

---

## Design Decisions & Trade-offs

### `math/big.Rat` for money

Money is stored as a numerator/denominator pair of `INT64` columns in Spanner and represented as `*big.Rat` in Go. This avoids floating-point rounding entirely. The `FloatString(2)` helper is used only when serialising to strings for API responses.

### CommitPlan lives in-repo

Rather than importing an external library, `commitplan` is implemented directly under `internal/pkg/commitplan/`. This keeps the codebase self-contained and makes the pattern easy to understand and extend (e.g. to support database transactions rather than blind-write mutations).

### Hand-written generated code

The `gen/` directory contains hand-crafted Go types that match the proto definition. This removes the `protoc` toolchain as a hard build dependency, making the service easier to set up. Running `make proto` will overwrite these files with genuinely generated code when the full toolchain is available.

### Separate `ProductRepo` and `OutboxRepo`

Go does not support method overloading. Both `ProductRepository` and `OutboxRepository` interfaces define an `InsertMut` method with different signatures, so they must be implemented by different concrete types.

### No background outbox processor

The outbox processor (reading `outbox_events` and publishing to Pub/Sub) is explicitly out of scope per the task requirements. Events are written to the table and remain there; a separate worker process would pick them up in production.

### Simplified page tokens

The `ListProducts` pagination uses the last item's ID as an opaque page token. In production this would be a cursor encoding sort key + ID to support stable pagination.
