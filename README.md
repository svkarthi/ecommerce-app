# E-Commerce App

Microservices-based e-commerce platform with a Next.js storefront.

## Services

| Service | Port | Description |
|---------|------|-------------|
| `order-service` | `8080` | Saga orchestrator — creates orders, drives inventory + payment flow |
| `payment-service` | `8081` | Processes payments, emits success/failure events |
| `product-service` | `8082` | Product catalog and inventory management |
| `frontend` | `3000` | Next.js storefront |

## Makefile

All commands are run from this directory.

```bash
make <target>
```

### Build

```bash
make build              # Compile all three Go services into bin/
make build-order        # Build order-service only
make build-payment      # Build payment-service only
make build-product      # Build product-service only
```

### Run

```bash
make run                # Build + start all services and the frontend in the background
make stop               # Stop all background processes

make run-order          # Run order-service in the foreground   (go run)
make run-payment        # Run payment-service in the foreground (go run)
make run-product        # Run product-service in the foreground (go run)
make run-frontend       # Run the Next.js dev server in the foreground
```

`make run` starts four background processes and tracks their PIDs in `.pids/`:

```
.pids/
├── order.pid
├── payment.pid
├── product.pid
└── frontend.pid
```

### Dependencies

```bash
make install-frontend   # npm install for the frontend (run once after cloning)
make tidy               # go mod tidy for all three Go services
make tidy-order         # go mod tidy for order-service only
make tidy-payment       # go mod tidy for payment-service only
make tidy-product       # go mod tidy for product-service only
```

### Swagger

```bash
make swagger            # Regenerate Swagger docs for all Go services
make swagger-order      # Regenerate for order-service only
make swagger-payment    # Regenerate for payment-service only
make swagger-product    # Regenerate for product-service only
```

Swagger UI is available at `/swagger/index.html` on each service's port once running.

### Migrations

Requires [golang-migrate](https://github.com/golang-migrate/migrate) CLI.

```bash
make migrate-up         # Apply all pending migrations for every service
make migrate-down       # Roll back the latest migration for every service (reverse order)
```

Override the default DSNs if needed:

```bash
make migrate-up \
  DB_DSN_ORDER="postgres://user:pass@host:5432/db?sslmode=disable&search_path=order_db" \
  DB_DSN_PAYMENT="postgres://user:pass@host:5432/db?sslmode=disable&search_path=payment_db" \
  DB_DSN_PRODUCT="postgres://user:pass@host:5432/db?sslmode=disable&search_path=product_db"
```

Default DSNs all point to `localhost:5432` with user/password `postgres`.

### Clean

```bash
make clean              # Stop background processes and remove bin/ and .pids/
```

## Quick Start

```bash
# 1. Install frontend dependencies (once)
make install-frontend

# 2. Apply database migrations
make migrate-up

# 3. Start everything
make run
```

Then open [http://localhost:3000](http://localhost:3000).

## Repository Structure

```
ecommerce-app/
├── order-service/       # Go — saga orchestrator
├── payment-service/     # Go — payment processor
├── product-service/     # Go — product catalog + inventory
├── frontend/            # Next.js storefront
├── Makefile
└── README.md
```
