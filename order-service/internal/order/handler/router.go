package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"order-service/internal/config"
	"order-service/internal/order/messaging"
	"order-service/internal/order/repository"
	"order-service/internal/order/service"
)

func RegisterOrderRoutes(r *gin.RouterGroup, logger *zap.Logger, db *pgxpool.Pool, kafkaCfg config.KafkaConfig) {
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	publisher := messaging.NewProducer(kafkaCfg.Brokers, kafkaCfg.InventoryTopic)
	h := NewHandler(svc, publisher, logger)

	orders := r.Group("/orders")
	{
		orders.POST("", h.CreateOrder)
		orders.GET("/:id", h.GetOrder)
	}
}
