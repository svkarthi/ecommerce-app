package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"product-service/internal/common"
	"product-service/internal/inventory/domain"
	"product-service/internal/inventory/service"
)

type InventoryService interface {
	GetByProductID(ctx context.Context, productID string) (*domain.Inventory, error)
	Reserve(ctx context.Context, req service.ReserveRequest) error
	Update(ctx context.Context, productID string, req service.UpdateRequest) error
}

type Handler struct {
	svc    InventoryService
	logger *zap.Logger
}

func NewHandler(svc InventoryService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// GetByProductID godoc
// @Summary     Get inventory for a product
// @Tags        inventory
// @Produce     json
// @Param       product_id path     string true "Product ID"
// @Success     200        {object} domain.Inventory
// @Failure     404        {object} map[string]string
// @Failure     500        {object} map[string]string
// @Router      /v1/inventory/{product_id} [get]
func (h *Handler) GetByProductID(c *gin.Context) {
	productID := c.Param("product_id")

	inv, err := h.svc.GetByProductID(c.Request.Context(), productID)
	if err != nil {
		if errors.Is(err, common.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		h.logger.Error("get inventory failed", zap.String("product_id", productID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get inventory"})
		return
	}

	c.JSON(http.StatusOK, inv)
}

// Reserve godoc
// @Summary     Reserve inventory for an order
// @Tags        inventory
// @Accept      json
// @Produce     json
// @Param       body body     service.ReserveRequest true "Reserve payload"
// @Success     200  {object} map[string]string
// @Failure     400  {object} map[string]string
// @Failure     422  {object} map[string]string
// @Failure     500  {object} map[string]string
// @Router      /v1/inventory/reserve [post]
func (h *Handler) Reserve(c *gin.Context) {
	var req service.ReserveRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.Reserve(c.Request.Context(), req); err != nil {
		if errors.Is(err, common.ErrInsufficientStock) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("reserve inventory failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reserve inventory"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "reserved"})
}

// Update godoc
// @Summary     Update available stock for a product
// @Tags        inventory
// @Accept      json
// @Produce     json
// @Param       product_id path     string               true "Product ID"
// @Param       body       body     service.UpdateRequest true "Update payload"
// @Success     200        {object} map[string]string
// @Failure     400        {object} map[string]string
// @Failure     404        {object} map[string]string
// @Failure     500        {object} map[string]string
// @Router      /v1/inventory/{product_id} [put]
func (h *Handler) Update(c *gin.Context) {
	productID := c.Param("product_id")

	var req service.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.Update(c.Request.Context(), productID, req); err != nil {
		if errors.Is(err, common.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		h.logger.Error("update inventory failed", zap.String("product_id", productID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update inventory"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}
