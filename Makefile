## ─────────────────────────────────────────────────────────────────────────────
##  E-Commerce App – top-level Makefile
##  Usage: make <target>
## ─────────────────────────────────────────────────────────────────────────────

SHELL  := /bin/bash
BINDIR := bin
PIDDIR := .pids

# Database DSNs (override via env vars)
DB_DSN_ORDER   ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable&search_path=order_db
DB_DSN_PAYMENT ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable&search_path=payment_db
DB_DSN_PRODUCT ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable&search_path=product_db

.PHONY: help \
        build build-order build-payment build-product \
        run run-order run-payment run-product run-frontend stop \
        tidy tidy-order tidy-payment tidy-product \
        swagger swagger-order swagger-payment swagger-product \
        migrate-up migrate-down \
        install-frontend \
        clean

# ── Help ───────────────────────────────────────────────────────────────────────

help:
	@echo ""
	@echo "  build              Build all three Go services"
	@echo "  build-<svc>        Build a single service  (order | payment | product)"
	@echo ""
	@echo "  run                Build + start all services and the frontend"
	@echo "  run-<svc>          Run a single Go service in the foreground"
	@echo "  run-frontend       Start the Next.js dev server in the foreground"
	@echo "  stop               Stop all background processes"
	@echo ""
	@echo "  install-frontend   npm install for the frontend"
	@echo ""
	@echo "  tidy               go mod tidy for all services"
	@echo "  tidy-<svc>         go mod tidy for a single service"
	@echo ""
	@echo "  swagger            Regenerate Swagger docs for all services"
	@echo "  swagger-<svc>      Regenerate Swagger docs for a single service"
	@echo ""
	@echo "  migrate-up         Run pending migrations for all services"
	@echo "  migrate-down       Roll back the last migration for all services"
	@echo ""
	@echo "  clean              Stop processes and remove binaries / PID files"
	@echo ""

# ── Build ──────────────────────────────────────────────────────────────────────

build: build-order build-payment build-product

build-order:
	@echo "→ building order-service"
	@cd order-service   && go build -o ../$(BINDIR)/order-service   ./cmd

build-payment:
	@echo "→ building payment-service"
	@cd payment-service && go build -o ../$(BINDIR)/payment-service ./cmd

build-product:
	@echo "→ building product-service"
	@cd product-service && go build -o ../$(BINDIR)/product-service ./cmd

# ── Install ────────────────────────────────────────────────────────────────────

install-frontend:
	@echo "→ npm install (frontend)"
	@cd frontend && npm install

# ── Run (foreground – one at a time) ──────────────────────────────────────────

run-order:
	cd order-service   && APP_ENV=local go run ./cmd

run-payment:
	cd payment-service && APP_ENV=local go run ./cmd

run-product:
	cd product-service && APP_ENV=local go run ./cmd

run-frontend:
	cd frontend && npm run dev

# ── Run all (background) ───────────────────────────────────────────────────────

run: build
	@mkdir -p $(PIDDIR)
	@(cd order-service   && APP_ENV=local ../$(BINDIR)/order-service)   & echo $$! > $(PIDDIR)/order.pid;   echo "  ✓ order-service   (PID $$(cat $(PIDDIR)/order.pid),   port 8080)"
	@(cd payment-service && APP_ENV=local ../$(BINDIR)/payment-service) & echo $$! > $(PIDDIR)/payment.pid; echo "  ✓ payment-service (PID $$(cat $(PIDDIR)/payment.pid), port 8081)"
	@(cd product-service && APP_ENV=local ../$(BINDIR)/product-service) & echo $$! > $(PIDDIR)/product.pid; echo "  ✓ product-service (PID $$(cat $(PIDDIR)/product.pid), port 8082)"
	@(cd frontend && npm run dev) & echo $$! > $(PIDDIR)/frontend.pid; echo "  ✓ frontend        (PID $$(cat $(PIDDIR)/frontend.pid), port 3000)"
	@echo ""
	@echo "  All services running. Use 'make stop' to shut them down."

stop:
	@echo "Stopping services..."
	@for f in $(PIDDIR)/order.pid $(PIDDIR)/payment.pid $(PIDDIR)/product.pid $(PIDDIR)/frontend.pid; do \
		[ -f "$$f" ] || continue; \
		pid=$$(cat $$f); \
		if kill $$pid 2>/dev/null; then \
			echo "  ✓ stopped PID $$pid ($$f)"; \
		else \
			echo "  – PID $$pid already gone ($$f)"; \
		fi; \
		rm -f $$f; \
	done

# ── Tidy ───────────────────────────────────────────────────────────────────────

tidy: tidy-order tidy-payment tidy-product

tidy-order:
	@echo "→ tidy order-service"
	@cd order-service   && go mod tidy

tidy-payment:
	@echo "→ tidy payment-service"
	@cd payment-service && go mod tidy

tidy-product:
	@echo "→ tidy product-service"
	@cd product-service && go mod tidy

# ── Swagger ────────────────────────────────────────────────────────────────────

swagger: swagger-order swagger-payment swagger-product

swagger-order:
	@echo "→ swagger order-service"
	@cd order-service   && swag init -g cmd/main.go --parseDependency --parseInternal -q

swagger-payment:
	@echo "→ swagger payment-service"
	@cd payment-service && swag init -g cmd/main.go --parseDependency --parseInternal -q

swagger-product:
	@echo "→ swagger product-service"
	@cd product-service && swag init -g cmd/main.go --parseDependency --parseInternal -q

# ── Migrate ────────────────────────────────────────────────────────────────────

migrate-up:
	@echo "→ migrate order-service"
	migrate -path order-service/db/migrations   -database "$(DB_DSN_ORDER)"   up
	@echo "→ migrate payment-service"
	migrate -path payment-service/migrations     -database "$(DB_DSN_PAYMENT)" up
	@echo "→ migrate product-service"
	migrate -path product-service/db/migrations  -database "$(DB_DSN_PRODUCT)" up

migrate-down:
	@echo "↓ rollback product-service"
	migrate -path product-service/db/migrations  -database "$(DB_DSN_PRODUCT)" down 1
	@echo "↓ rollback payment-service"
	migrate -path payment-service/migrations      -database "$(DB_DSN_PAYMENT)" down 1
	@echo "↓ rollback order-service"
	migrate -path order-service/db/migrations    -database "$(DB_DSN_ORDER)"   down 1

# ── Clean ──────────────────────────────────────────────────────────────────────

clean: stop
	@rm -rf $(BINDIR) $(PIDDIR)
	@echo "Cleaned."
