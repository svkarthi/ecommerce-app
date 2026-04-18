//go:generate swag init -g cmd/main.go --parseDependency --parseInternal

// @title           Payment Service API
// @version         1.0
// @description     REST API for managing payments in the e-commerce platform.
// @host            localhost:8081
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

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	_ "payment-service/docs"
	"payment-service/internal/common"
	"payment-service/internal/config"
	"payment-service/internal/kafka"
	"payment-service/internal/payment/domain"
	paymentHandler "payment-service/internal/payment/handler"
	"payment-service/internal/payment/postgres"
	"payment-service/internal/payment/service"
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

	// Kafka
	publisher := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic)
	consumer := kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.ConsumerGroup, logger)
	defer consumer.Close()

	// Router
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(common.Recovery(logger))
	r.Use(common.StructuredLogger(logger))
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	paymentHandler.RegisterPaymentRoutes(api, logger, pool)

	// Kafka: payment.process → process payment, emit payment.success or payment.failed
	repo := postgres.NewRepository(pool)
	svc := service.NewService(repo)

	consumer.Register(domain.EventPaymentProcess, func(ctx context.Context, event domain.Event) error {
		b, _ := json.Marshal(event.Payload)
		var req service.ProcessRequest
		if err := json.Unmarshal(b, &req); err != nil {
			return fmt.Errorf("payment.process: unmarshal payload: %w", err)
		}

		payment, err := svc.Process(ctx, req)
		if err != nil {
			_ = publisher.Publish(ctx, domain.NewEvent(domain.EventPaymentFailed, map[string]any{
				"order_id": req.OrderID,
				"reason":   err.Error(),
			}))
			return nil
		}

		return publisher.Publish(ctx, domain.NewEvent(domain.EventPaymentSuccess, map[string]any{
			"order_id": payment.OrderID,
			"amount":   payment.Amount,
		}))
	})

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
		if err := consumer.Run(ctx); err != nil {
			logger.Error("kafka consumer stopped", zap.Error(err))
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
