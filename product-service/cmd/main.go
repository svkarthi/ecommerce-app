//go:generate swag init -g ../cmd/main.go --parseDependency --parseInternal --output ../docs

// @title           Product Service API
// @version         1.0
// @description     REST API for managing products in the e-commerce platform.
// @host            localhost:8082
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

	_ "product-service/docs"
	"product-service/internal/common"
	"product-service/internal/config"
	invHandler "product-service/internal/inventory/handler"
	invPostgres "product-service/internal/inventory/postgres"
	invService "product-service/internal/inventory/service"
	"product-service/internal/kafka"
	"product-service/internal/product/domain"
	prodHandler "product-service/internal/product/handler"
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
	prodHandler.RegisterProductRoutes(api, logger, pool)
	invHandler.RegisterInventoryRoutes(api, logger, pool)

	// Kafka: inventory.reserve → reserve stock, emit inventory.reserved or inventory.failed
	invRepo := invPostgres.NewRepository(pool)
	invSvc := invService.NewService(pool, invRepo)

	consumer.Register(domain.EventInventoryReserve, func(ctx context.Context, event domain.Event) error {
		b, _ := json.Marshal(event.Payload)
		var req invService.ReserveRequest
		if err := json.Unmarshal(b, &req); err != nil {
			return fmt.Errorf("inventory.reserve: unmarshal payload: %w", err)
		}

		if err := invSvc.Reserve(req); err != nil {
			_ = publisher.Publish(ctx, domain.Event{Type: domain.EventInventoryFailed, Payload: map[string]string{
				"order_id": req.OrderID,
				"reason":   err.Error(),
			}})
			return nil
		}

		return publisher.Publish(ctx, domain.Event{Type: domain.EventInventoryReserved, Payload: req})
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
		logger.Info("server started",
			zap.String("addr", srv.Addr),
			zap.String("swagger", fmt.Sprintf("http://localhost:%s/swagger/index.html", cfg.Server.Port)),
		)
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
