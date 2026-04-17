//go:generate swag init -g cmd/main.go --parseDependency --parseInternal

// @title           Order Service API
// @version         1.0
// @description     REST API for managing orders in the e-commerce platform.
// @host            localhost:8080
// @BasePath        /api/v1
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	_ "order-service/docs"
	"order-service/internal/common"
	"order-service/internal/config"
	"order-service/internal/kafka"
	"order-service/internal/order/domain"
	orderHandler "order-service/internal/order/handler"
	"order-service/internal/order/postgres"
	"order-service/internal/order/service"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	// Postgres
	pool, err := pgxpool.New(context.Background(), cfg.Postgres.DSN())
	if err != nil {
		logger.Fatal("failed to connect to postgres", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatal("postgres ping failed", zap.Error(err))
	}
	logger.Info("connected to postgres")

	// Kafka producers
	ordersProducer := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.OrdersTopic)
	paymentsProducer := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.PaymentsTopic)

	// Kafka consumers
	inventoryConsumer := kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.InventoryTopic, cfg.Kafka.ConsumerGroup, logger)
	paymentsConsumer := kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.PaymentsTopic, cfg.Kafka.ConsumerGroup, logger)
	defer inventoryConsumer.Close()
	defer paymentsConsumer.Close()

	// Service
	repo := postgres.NewRepository(pool)
	svc := service.NewService(repo)

	// Saga: inventory.reserved → publish payment.process
	inventoryConsumer.Register(domain.EventInventoryReserved, func(ctx context.Context, event domain.Event) error {
		b, _ := json.Marshal(event.Payload)
		var payload struct {
			OrderID uuid.UUID `json:"order_id"`
		}
		if err := json.Unmarshal(b, &payload); err != nil {
			return fmt.Errorf("inventory.reserved: unmarshal: %w", err)
		}

		order, err := svc.GetByID(ctx, payload.OrderID)
		if err != nil {
			return fmt.Errorf("inventory.reserved: get order: %w", err)
		}

		return paymentsProducer.Publish(ctx, domain.NewEvent(domain.EventPaymentProcess, map[string]any{
			"order_id": order.ID,
			"amount":   order.TotalAmount,
		}))
	})

	// Saga: payment.success → status = CONFIRMED
	paymentsConsumer.Register(domain.EventPaymentSuccess, func(ctx context.Context, event domain.Event) error {
		b, _ := json.Marshal(event.Payload)
		var payload struct {
			OrderID uuid.UUID `json:"order_id"`
		}
		if err := json.Unmarshal(b, &payload); err != nil {
			return fmt.Errorf("payment.success: unmarshal: %w", err)
		}
		return svc.UpdateStatus(ctx, payload.OrderID, domain.StatusConfirmed)
	})

	// Saga: payment.failed → status = FAILED
	paymentsConsumer.Register(domain.EventPaymentFailed, func(ctx context.Context, event domain.Event) error {
		b, _ := json.Marshal(event.Payload)
		var payload struct {
			OrderID uuid.UUID `json:"order_id"`
		}
		if err := json.Unmarshal(b, &payload); err != nil {
			return fmt.Errorf("payment.failed: unmarshal: %w", err)
		}
		return svc.UpdateStatus(ctx, payload.OrderID, domain.StatusFailed)
	})

	// Router
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(common.Recovery(logger))
	r.Use(common.StructuredLogger(logger))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	orderHandler.RegisterOrderRoutes(api, logger, pool, ordersProducer)

	// HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := inventoryConsumer.Run(ctx); err != nil {
			logger.Error("inventory consumer stopped", zap.Error(err))
		}
	}()

	go func() {
		if err := paymentsConsumer.Run(ctx); err != nil {
			logger.Error("payments consumer stopped", zap.Error(err))
		}
	}()

	go func() {
		logger.Info("server started", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	logger.Info("server stopped")
}
