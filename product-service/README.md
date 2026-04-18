# Product Service

Manages the product catalog and inventory for the ecommerce platform.

## Responsibilities

- CRUD operations for the product catalog
- Inventory tracking per product (available and reserved stock)
- Event-driven stock reservation via Kafka

## Tech Stack

- **Language:** Go 1.26
- **HTTP:** Gin
- **Database:** PostgreSQL 16 (pgx/v5)
- **Messaging:** Kafka (segmentio/kafka-go)
- **Config:** Viper (`configs/<APP_ENV>.yaml`)
- **Logging:** Zap
- **Tracing:** OpenTelemetry → Grafana Tempo
- **Docs:** Swaggo (`/swagger/index.html`)

## Architecture

Clean Architecture adapted for Go idioms.

- **Domain** (`domain/`) — pure structs and `EventType` constants. Zero external imports.
- **Common** (`common/`) — shared sentinel errors (`ErrProductNotFound`, `ErrInsufficientStock`, `ErrInvalidPrice`) and middleware.
- **Service** (`service/`) — business logic and outbound port interfaces (`Repository`). Owns the contracts for what it needs.
- **Adapters** — depend on the core, never the reverse:
  - `handler/` — HTTP adapter.
  - `repository/` — implements `service.Repository` via pgx.
  - `consumer/` — Kafka event handlers (application layer orchestration).
  - `messaging/` — pure infrastructure. Owns `EventPublisher` interface and `Consumer` routing.

## Directory Structure

```
product-service/
├── cmd/main.go                         # Entry point — wiring only, no logic
├── configs/
│   ├── local.yaml                      # gitignored
│   └── production.yaml
├── db/migrations/                      # SQL migration files
├── docs/                               # Auto-generated Swagger
├── internal/
│   ├── common/
│   │   ├── errors.go                   # Sentinel errors shared across packages
│   │   └── middleware.go               # StructuredLogger + Recovery middleware
│   ├── config/config.go                # Viper config loader
│   ├── messaging/                      # Kafka producer + consumer infrastructure (shared)
│   ├── product/
│   │   ├── domain/                     # Product entity, EventType constants
│   │   ├── service/                    # Service struct, Repository interface, DTOs
│   │   ├── repository/                 # pgx implementation of service.Repository
│   │   └── handler/                    # Gin handlers + RegisterProductRoutes
│   └── inventory/
│       ├── domain/
│       ├── service/                    # Service struct, Repository interface, DTOs
│       ├── repository/                 # pgx implementation of service.Repository
│       ├── handler/                    # Gin handlers + RegisterInventoryRoutes
│       └── consumer/                   # Kafka event handlers (inventory reservation)
└── go.mod
```

## Database Schema

```sql
CREATE TABLE products (
    id    UUID    PRIMARY KEY,
    name  TEXT    NOT NULL,
    price NUMERIC NOT NULL
);

CREATE TABLE inventory (
    product_id      UUID PRIMARY KEY REFERENCES products(id),
    available_stock INT NOT NULL DEFAULT 0,
    reserved_stock  INT NOT NULL DEFAULT 0
);
```

> A product and its inventory row are inserted together in a single transaction.

## API Endpoints

Base path: `/api/v1`

### Products

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/products` | Create a product |
| `GET` | `/products` | List products (`min_price`, `max_price`, `page`, `page_size`) |
| `GET` | `/products/:id` | Get product by UUID |
| `PUT` | `/products/:id` | Update name and/or price |
| `DELETE` | `/products/:id` | Delete product |

**Create request:**
```json
{ "name": "Laptop", "price": 999.99, "initial_stock": 50 }
```

### Inventory

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/inventory/reserve` | Reserve stock for an order |
| `PUT` | `/inventory/:product_id` | Update available stock (restock) |

**Reserve request:**
```json
{
  "order_id": "uuid",
  "items": [{ "product_id": "uuid", "quantity": 2 }]
}
```

**Restock request:**
```json
{ "available_stock": 100 }
```

### Other

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/swagger/*` | Swagger UI |

## Kafka Events

| Event | Direction | Description |
|-------|-----------|-------------|
| `inventory.reserve` | Consumed | Reserve stock for an order |
| `inventory.reserved` | Produced | Reservation succeeded |
| `inventory.failed` | Produced | Reservation failed (insufficient stock) |

**Wire format:**
```json
{ "type": "inventory.reserved", "payload": { ... } }
```

The `internal/messaging` package handles serialisation. Events are `domain.Event` structs; the message key is the event type string and the consumer routes by `domain.EventType`.

### Inventory Flow

1. **Reserve** — `available_stock - reserved_stock >= qty` → increment `reserved_stock` → emit `inventory.reserved`
2. **Confirm** (order success) — decrement both `available_stock` and `reserved_stock`
3. **Release** (order cancelled) — decrement `reserved_stock` → emit `inventory.failed`

## Tracing

Distributed tracing is implemented using OpenTelemetry and exports to Grafana Tempo via OTLP gRPC.

### What is instrumented

| Layer | Spans |
|-------|-------|
| HTTP | Every request via `otelgin` middleware (all product + inventory endpoints) |
| Product service | `service.Create`, `service.GetByID`, `service.List`, `service.Update`, `service.Delete` |
| Product repository | `repository.Create`, `repository.GetByID`, `repository.List`, `repository.Update`, `repository.Delete` |
| Inventory service | `service.GetByProductID`, `service.Reserve`, `service.Confirm`, `service.Release`, `service.Update` |
| Inventory repository | `repository.GetByProductID`, `repository.Reserve`, `repository.Confirm`, `repository.Release`, `repository.Update` |
| Kafka producer | Trace context injected into message headers on publish |
| Kafka consumer | Trace context extracted from headers; span created for `inventory.reserve` event |

### Span attributes

- `product.id`, `order.id`
- `db.system = postgresql`, `db.operation`
- `messaging.system = kafka`, `messaging.destination`

### Viewing traces

Open Grafana at `http://localhost:3003` → Explore → Tempo.

**Search by service:** Query type: Search → Service Name: `product-service`

**Useful TraceQL:**
```
{ resource.service.name = "product-service" && status = error }
{ resource.service.name = "product-service" && duration > 500ms }
```

### Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `TRACING_ENDPOINT` | `localhost:4317` | OTLP gRPC collector endpoint |

Tracing is non-fatal — if the collector is unreachable the service starts normally with a warning log.

## Running Locally

### Prerequisites

- Go 1.26+
- Docker + Docker Compose

On startup the service logs the bound address and Swagger URL. Gin runs in debug mode, so registered routes are also printed automatically.

### With Docker Compose

```bash
docker-compose up -d
```

Starts PostgreSQL and the product service. Migrations run automatically on first start.

### Without Docker

```bash
# Start postgres only
docker-compose up -d postgres

# Run the service
APP_ENV=local go run ./cmd
```

### Generate Swagger Docs

```bash
go generate ./cmd
```

### Environment Variables

All values in `configs/local.yaml` can be overridden via environment variables using `_` as the separator:

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | `local` | Config file to load |
| `POSTGRES_HOST` | `localhost` | Postgres host |
| `POSTGRES_PASSWORD` | — | Postgres password (**required**) |
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated broker list |
| `TRACING_ENDPOINT` | `localhost:4317` | OTLP gRPC collector endpoint |

## Docker

```bash
# Build
docker build -t product-service .

# Run
docker run -p 8080:8080 --env-file .env product-service
```

Two-stage build: `golang:1.26-alpine` → `distroless/static-debian12`.
