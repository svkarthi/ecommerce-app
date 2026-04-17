package handler

import (
	"product-service/internal/inventory/postgres"
	"product-service/internal/inventory/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func RegisterInventoryRoutes(r *gin.RouterGroup, logger *zap.Logger, db *pgxpool.Pool) {
	repo := postgres.NewRepository(db)
	svc := service.NewService(db, repo)
	h := NewHandler(svc, logger)

	inventoryV1 := r.Group("/v1/inventory")
	{
		inventoryV1.GET("/:product_id", h.GetByProductID)
		inventoryV1.POST("/reserve", h.Reserve)
		inventoryV1.PUT("/:product_id", h.Update)
	}

}
