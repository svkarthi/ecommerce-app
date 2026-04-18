# Order Service

Saga orchestrator for the ecommerce platform. Creates orders and coordinates inventory reservation and payment processing via Kafka events.

## Responsibilities

- Create orders and persist them with line items
- Publish `order.created` to trigger downstream saga steps
- Orchestrate inventory reservation → payment processing flow
- Update order status based on `payment.success` / `payment.failed` outcomes

## Tech Stack

- **Language:** Go 1.26
- **HTTP:** Gin
- **Database:** PostgreSQL 16 (pgx/v5)
- **Messaging:** Kafka (segmentio/kafka-go)
- **Config:** Viper (`configs/<APP_ENV>.yaml`)
- **Logging:** Zap
- **Tracing:** OpenTelemetry → Grafana Tempo
- **Docs:** Swaggo (`/swagger/index.html`)
  ```bash
  swag init -g cmd/main.go --parseDependency --parseInternal
  ```

## Directory Structure

```
order-service/
├── cmd/main.go                         # Entry point + wiring
├── configs/
│   └── local.yaml
├── db/
│   └── migrations/
│       ├── 000001_create_orders_tables.up.sql
│       └── 000001_create_orders_tables.down.sql
├── docs/                               # Generated swagger files
├── internal/
│   ├── common/middleware.go            # Logger + recovery middleware
│   ├── config/config.go                # Viper config loader
│   └── order/
│       ├── domain/                     # Entities, event types, sentinel errors
│       ├── service/                    # Business logic + Repository interface
│       ├── repository/                 # pgx repository implementation
│       ├── handler/                    # Gin handlers + route registration
│       ├── consumer/                   # Kafka event handlers (saga orchestration)
│       └── messaging/                  # Kafka producer + consumer infrastructure
└── go.mod
```

## Database Schema

```sql
CREATE TABLE orders (
    id               UUID           PRIMARY KEY,
    user_id          UUID           NOT NULL,
    total_amount     NUMERIC(12, 2) NOT NULL,
    status           TEXT           NOT NULL DEFAULT 'created',
    shipping_address JSONB          NOT NULL DEFAULT '{}',
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE order_items (
    id         UUID           PRIMARY KEY,
    order_id   UUID           NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID           NOT NULL,
    name       TEXT           NOT NULL,
    price      NUMERIC(12, 2) NOT NULL,
    quantity   INT            NOT NULL,
    subtotal   NUMERIC(12, 2) NOT NULL
);
```

**Order status values:** `created` · `confirmed` · `failed` · `shipped` · `completed` · `cancelled`

### Migrations

```bash
migrate -path db/migrations \
  -database "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable&search_path=order_db" \
  up
```

## API Endpoints

Base path: `/api/v1`

### Orders

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/orders` | Create a new order |
| `GET` | `/orders/:id` | Get order by UUID |

**Create order request:**
```json
{
  "customer_id": "uuid",
  "items": [
    {
      "product_id": "uuid",
      "name": "Widget",
      "price": 29.99,
      "quantity": 2
    }
  ],
  "shipping_address": {
    "street": "123 Main St",
    "city": "Springfield",
    "state": "IL",
    "country": "US",
    "zip": "62701"
  }
}
```

**Response:**
```json
{
  "id": "uuid",
  "customer_id": "uuid",
  "status": "created",
  "total_amount": 59.98,
  "items": [...],
  "shipping_address": {...},
  "created_at": "2026-04-16T10:00:00Z",
  "updated_at": "2026-04-16T10:00:00Z"
}
```

**Error status codes:**

| Code | Reason |
|------|--------|
| `400` | Invalid request body |
| `404` | Order not found |
| `422` | Empty items list |
| `500` | Internal error |

### Other

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/swagger/*` | Swagger UI |

## Kafka Events

| Event | Direction | Topic | Description |
|-------|-----------|-------|-------------|
| `order.created` | Produced | `orders` | Order placed; triggers inventory reservation |
| `inventory.reserved` | Consumed | `inventory` | Inventory confirmed; triggers payment |
| `payment.process` | Produced | `payments` | Request payment for the order |
| `payment.success` | Consumed | `payments` | Payment succeeded → status = `confirmed` |
| `payment.failed` | Consumed | `payments` | Payment failed → status = `failed` |

**Saga flow:**

```
POST /orders
  └─► DB: status = created
  └─► publish order.created
          │
          ▼ (inventory-service)
    inventory.reserved
          │
          └─► publish payment.process
                    │
                    ▼ (payment-service)
              payment.success ──► status = confirmed
              payment.failed  ──► status = failed
```

**Event format:**
```json
{
  "event_id": "uuid",
  "event_type": "order.created",
  "timestamp": "2026-04-16T10:00:00Z",
  "payload": { ... }
}
```

**`order.created` payload:**
```json
{
  "order_id": "uuid",
  "customer_id": "uuid",
  "total_amount": 59.98,
  "items": [{ "product_id": "uuid", "quantity": 2, ... }]
}
```

**`payment.process` payload:**
```json
{ "order_id": "uuid", "amount": 59.98 }
```

## Tracing

Distributed tracing is implemented using OpenTelemetry and exports to Grafana Tempo via OTLP gRPC.

### What is instrumented

| Layer | Spans |
|-------|-------|
| HTTP | Every request via `otelgin` middleware (`POST /orders`, `GET /orders/:id`) |
| Service | `service.CreateOrder`, `service.GetByID`, `service.UpdateStatus` |
| Repository | `repository.Create`, `repository.GetByID`, `repository.UpdateStatus` |
| Kafka producer | Trace context injected into message headers on publish |
| Kafka consumer | Trace context extracted from headers; span created per event (`inventory.reserved`, `payment.success`, `payment.failed`) |

Trace context propagates through Kafka headers (W3C TraceContext format), so a single `POST /orders` produces a linked trace chain across order-service → product-service → payment-service.

### Span attributes

- `order.id`, `order.customer_id`, `order.total_amount`, `order.status`
- `db.system = postgresql`, `db.operation`
- `messaging.system = kafka`, `messaging.destination`

### Viewing traces

Start the observability stack:
```bash
cd /path/to/docker-composes/observability
docker compose up -d
```

Open Grafana at `http://localhost:3003` → Explore → Tempo.

**Search by service:**
- Query type: Search → Service Name: `order-service`

**Filter by span attributes:**
- Tags: `order.id = <uuid>`

**Useful TraceQL:**
```
# All errors in this service
{ resource.service.name = "order-service" && status = error }

# Slow spans
{ resource.service.name = "order-service" && duration > 500ms }
```

### Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `TRACING_ENDPOINT` | `localhost:4317` | OTLP gRPC collector endpoint |

Tracing is non-fatal — if the collector is unreachable the service starts normally with a warning log.

## Running Locally

### Prerequisites

- Go 1.26+
- Docker (for PostgreSQL + Kafka)

### Start Dependencies

```bash
docker run -d \
  --name order-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -p 5432:5432 \
  postgres:16-alpine
```

### Run the Service

```bash
APP_ENV=local go run ./cmd
```

### Generate Swagger Docs

```bash
go generate ./cmd
```

### Environment Variables

All values in `configs/local.yaml` can be overridden via environment variables using `_` as separator:

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | `local` | Config file to load |
| `SERVER_PORT` | `8080` | HTTP port |
| `POSTGRES_HOST` | `localhost` | Postgres host |
| `POSTGRES_PASSWORD` | — | Postgres password (**required**) |
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated broker list |
| `KAFKA_ORDERS_TOPIC` | `orders` | Topic for order events |
| `KAFKA_PAYMENTS_TOPIC` | `payments` | Topic for payment events |
| `KAFKA_INVENTORY_TOPIC` | `inventory` | Topic for inventory events |
| `KAFKA_CONSUMER_GROUP` | `order-service` | Consumer group ID |
| `TRACING_ENDPOINT` | `localhost:4317` | OTLP gRPC collector endpoint |
