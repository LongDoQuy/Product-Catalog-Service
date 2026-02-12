# Product Catalog Service

Product Catalog Service implemented with DDD + Clean Architecture, CQRS, gRPC, Cloud Spanner, and transactional outbox.

## Tech Stack

- Go 1.21+
- gRPC + Protocol Buffers
- Google Cloud Spanner (emulator for local)
- Transaction management via `github.com/Vektor-AI/commitplan`
- `math/big` (`*big.Rat`) for money and discount precision
- Testify for assertions

## Project Structure

```text
cmd/
  migrate/main.go
  server/main.go
internal/
  app/product/
    domain/
    usecases/
    queries/
    contracts/
    repo/
  models/
  pkg/clock
  pkg/committer
  transport/grpc/product
proto/product/v1/
  product_service.proto
migrations/
  001_initial_schema.sql
tests/e2e/
  product_test.go
```

## How To Run Locally

### 1) Start Spanner emulator

```bash
docker-compose up -d
```

### 2) Run migrations

```bash
make migrate
```

### 3) Run tests

```bash
make test
```

### 4) Start gRPC server

```bash
make run
```

### Regenerate protobuf code

```bash
make proto
```

Server defaults:

- `GRPC_ADDRESS=:8080`
- `SPANNER_EMULATOR_HOST=localhost:9010`
- `SPANNER_DATABASE=projects/local-project/instances/product-catalog-instance/databases/product_catalog`

## Architecture Notes

### Domain Purity

`internal/app/product/domain`:

- contains no `context.Context`, DB drivers, proto imports, or transport concerns
- keeps aggregate fields private and mutates only via methods
- uses sentinel errors (`ErrProductNotActive`, `ErrInvalidDiscountPeriod`, etc.)
- uses change tracking (`ChangeTracker`) for targeted updates
- captures domain events as intents (simple event structs)

### CQRS

- **Commands**: usecases load/create aggregate, execute business logic, build mutation plan, add outbox events, apply transaction
- **Queries**: use read model directly for optimized reads and DTO projection

### Golden Mutation Pattern

Every write flow follows:

1. Load/create aggregate
2. Call domain method(s)
3. Build commit plan from repository mutations
4. Add outbox event mutations
5. Apply plan in usecase

### Transactional Outbox

- Outbox events are inserted into `outbox_events` in the same commit as product mutation
- Event payload is JSON envelope with event metadata + event data
- Outbox status starts as `pending`

## gRPC API

Defined in `proto/product/v1/product_service.proto`:

- Commands:
  - `CreateProduct`
  - `UpdateProduct`
  - `ActivateProduct`
  - `DeactivateProduct`
  - `ArchiveProduct`
  - `ApplyDiscount`
  - `RemoveDiscount`
- Queries:
  - `GetProduct`
  - `ListProducts`

Money/discount are represented as fractions (`numerator`, `denominator`) to preserve exact arithmetic.

## Spanner Schema

DDL is in `migrations/001_initial_schema.sql`:

- `products`
- `outbox_events`
- indexes:
  - `idx_outbox_status`
  - `idx_products_category`

## Testing

### E2E tests (required)

`tests/e2e/product_test.go` covers:

- product creation flow
- product update flow
- discount application and effective price validation
- activation/deactivation transitions
- archive flow
- concurrent updates flow
- business rule validation (cannot discount inactive product)
- outbox event creation assertions

### Unit tests (recommended)

`internal/app/product/domain/product_test.go` covers:

- money precision with `*big.Rat`
- discount validation period
- state transitions
- core business rule checks

## Trade-offs / Assumptions

- Optimistic locking is not enforced in this version; concurrent writes are last-write-wins.
- Product creation defaults to `inactive`; explicit activation is required before applying discount.
- Outbox processor/publisher is intentionally not implemented (outbox storage only), matching the task scope.
