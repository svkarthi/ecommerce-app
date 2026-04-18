package handler

import (
	"product-service/internal/inventory/repository"
	"product-service/internal/inventory/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func RegisterInventoryRoutes(r *gin.RouterGroup, logger *zap.Logger, db *pgxpool.Pool) {
	repo := repository.NewRepository(db)
	svc := service.NewService(db, repo)
	h := NewHandler(svc, logger)

	inventoryV1 := r.Group("/inventory")
	{
		inventoryV1.GET("/:product_id", h.GetByProductID)
		inventoryV1.POST("/reserve", h.Reserve)
		inventoryV1.PUT("/:product_id", h.Update)
	}

}
