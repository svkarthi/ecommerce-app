package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"payment-service/internal/common"
	"payment-service/internal/payment/repository"
	"payment-service/internal/payment/service"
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
		payments := v1.Group("/payments")
		{
			payments.POST("", handler.Process)
			payments.GET("/:id", handler.GetByID)
			payments.GET("/order/:order_id", handler.GetByOrderID)
		}
	}

	return r
}

func RegisterPaymentRoutes(r *gin.RouterGroup, logger *zap.Logger, db *pgxpool.Pool) {
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	h := NewHandler(svc, logger)

	payments := r.Group("/payments")
	{
		payments.POST("", h.Process)
		payments.GET("/:id", h.GetByID)
		payments.GET("/order/:order_id", h.GetByOrderID)
	}
}
