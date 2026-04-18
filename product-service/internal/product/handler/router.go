package handler

import (
	"net/http"

	"product-service/internal/common"
	"product-service/internal/product/repository"
	"product-service/internal/product/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func NewRouter(handler *Handler, logger *zap.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(common.Recovery(logger))
	r.Use(common.StructuredLogger(logger))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		products := v1.Group("/products")
		{
			products.POST("", handler.Create)
			products.GET("", handler.List)
			products.GET("/:id", handler.GetByID)
			products.PUT("/:id", handler.Update)
			products.DELETE("/:id", handler.Delete)
		}
	}

	return r
}

func RegisterProductRoutes(r *gin.RouterGroup, logger *zap.Logger, db *pgxpool.Pool) {
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	h := NewHandler(svc, logger)

	products := r.Group("/products")
	{
		products.POST("", h.Create)
		products.GET("", h.List)
		products.GET("/:id", h.GetByID)
		products.PUT("/:id", h.Update)
		products.DELETE("/:id", h.Delete)
	}
}
