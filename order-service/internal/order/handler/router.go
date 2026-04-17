package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"order-service/internal/kafka"
	"order-service/internal/order/postgres"
	"order-service/internal/order/service"
)

func RegisterOrderRoutes(r *gin.RouterGroup, logger *zap.Logger, db *pgxpool.Pool, publisher kafka.EventPublisher) {
	repo := postgres.NewRepository(db)
	svc := service.NewService(repo)
	h := NewHandler(svc, publisher, logger)

	orders := r.Group("/orders")
	{
		orders.POST("", h.CreateOrder)
		orders.GET("/:id", h.GetOrder)
	}
}
