# Payment Service

Processes payments for the ecommerce platform.

## Responsibilities

- Process payments triggered by HTTP or Kafka events
- Persist payment records with status tracking
- Emit payment outcome events consumed by downstream services

## Tech Stack

- **Language:** Go 1.26
- **HTTP:** Gin
- **Database:** PostgreSQL 16 (pgx/v5)
- **Messaging:** Kafka (segmentio/kafka-go)
- **Config:** Viper (`configs/<APP_ENV>.yaml`)
- **Logging:** Zap
- **Tracing:** OpenTelemetry → Grafana Tempo
- **Docs:** Swaggo (`/swagger/index.html`)
  swag init -g cmd/main.go --parseDependency --parseInternal

## Directory Structure

```
payment-service/
├── cmd/main.go                         # Entry point — wiring only, no logic
├── configs/
│   ├── local.yaml
│   └── production.yaml
├── internal/
│   ├── common/middleware.go            # Logger + recovery middleware
│   ├── config/config.go                # Viper config loader
│   └── payment/
│       ├── domain/                     # Structs, event types, sentinel errors
│       ├── service/                    # Business logic + Repository interface
│       ├── repository/                 # pgx repository implementation
│       ├── handler/                    # Gin handlers + route registration
│       ├── consumer/                   # Kafka event handlers (payment orchestration)
│       └── messaging/                  # Kafka producer + consumer infrastructure
└── go.mod
```

## Database Schema

```sql
CREATE TABLE payments (
    id         UUID      PRIMARY KEY,
    order_id   UUID      UNIQUE NOT NULL,
    amount     NUMERIC   NOT NULL,
    status     TEXT      NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

**Status values:** `pending` · `success` · `failed`

## API Endpoints

Base path: `/api/v1`

### Payments

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/payments` | Process a payment |
| `GET` | `/payments/:id` | Get payment by UUID |
| `GET` | `/payments/order/:order_id` | Get payment by order UUID |

**Process request:**
```json
{ "order_id": "uuid", "amount": 500.00 }
```

**Response:**
```json
{
  "id": "uuid",
  "order_id": "uuid",
  "amount": 500.00,
  "status": "success",
  "created_at": "2026-04-14T10:00:00Z"
}
```

**Error status codes:**

| Code | Reason |
|------|--------|
| `400` | Invalid request body |
| `409` | Payment already exists for this order |
| `422` | Invalid amount (must be > 0) |
| `500` | Internal error |

### Other

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/swagger/*` | Swagger UI |

## Kafka Events

| Event | Direction | Description |
|-------|-----------|-------------|
| `payment.process` | Consumed | Trigger payment processing for an order |
| `payment.success` | Produced | Payment processed successfully |
| `payment.failed` | Produced | Payment processing failed |

**Event format:**
```json
{
  "event_id": "uuid",
  "event_type": "payment.success",
  "timestamp": "2026-04-14T10:00:00Z",
  "payload": {
    "order_id": "uuid",
    "amount": 500.00
  }
}
```

**`payment.process` payload:**
```json
{ "order_id": "uuid", "amount": 500.00 }
```

**`payment.failed` payload:**
```json
{ "order_id": "uuid", "reason": "amount must be greater than zero" }
```

## Tracing

Distributed tracing is implemented using OpenTelemetry and exports to Grafana Tempo via OTLP gRPC.

### What is instrumented

| Layer | Spans |
|-------|-------|
| HTTP | Every request via `otelgin` middleware (`POST /payments`, `GET /payments/:id`, `GET /payments/order/:order_id`) |
| Service | `service.Process`, `service.GetByID`, `service.GetByOrderID` |
| Repository | `repository.Create`, `repository.GetByID`, `repository.GetByOrderID` |
| Kafka producer | Trace context injected into message headers on publish |
| Kafka consumer | Trace context extracted from headers; span created for `payment.process` event |

### Span attributes

- `payment.id`, `payment.order_id`, `payment.amount`
- `db.system = postgresql`, `db.operation`
- `messaging.system = kafka`, `messaging.destination`

### Viewing traces

Open Grafana at `http://localhost:3003` → Explore → Tempo.

**Search by service:** Query type: Search → Service Name: `payment-service`

**Useful TraceQL:**
```
{ resource.service.name = "payment-service" && status = error }
{ resource.service.name = "payment-service" && duration > 500ms }
```

### Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `TRACING_ENDPOINT` | `localhost:4317` | OTLP gRPC collector endpoint |

Tracing is non-fatal — if the collector is unreachable the service starts normally with a warning log.

## Running Locally

### Prerequisites

- Go 1.26+
- Docker + Docker Compose (for PostgreSQL)

### Start Dependencies

```bash
# Start postgres only
docker run -d \
  --name payment-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=ecommerce \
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

All config values in `configs/local.yaml` can be overridden via environment variables using `_` as separator:

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | `local` | Config file to load |
| `SERVER_PORT` | `8081` | HTTP port |
| `POSTGRES_HOST` | `localhost` | Postgres host |
| `POSTGRES_PASSWORD` | — | Postgres password (**required**) |
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated broker list |
| `KAFKA_TOPIC` | `payments` | Kafka topic |
| `KAFKA_CONSUMER_GROUP` | `payment-service` | Consumer group ID |
| `TRACING_ENDPOINT` | `localhost:4317` | OTLP gRPC collector endpoint |
