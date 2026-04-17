package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"product-service/internal/common"
	"product-service/internal/product/domain"
	"product-service/internal/product/service"
)

type ProductService interface {
	Create(ctx context.Context, input service.CreateInput) (*domain.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context, filter service.Filter) ([]*domain.Product, int, error)
	Update(ctx context.Context, id uuid.UUID, input service.UpdateInput) (*domain.Product, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Handler struct {
	svc    ProductService
	logger *zap.Logger
}

func NewHandler(svc ProductService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// Create godoc
// @Summary     Create a product
// @Tags        products
// @Accept      json
// @Produce     json
// @Param       body body     service.CreateInput true "Product payload"
// @Success     201  {object} domain.Product
// @Failure     400  {object} map[string]string
// @Failure     500  {object} map[string]string
// @Router      /products [post]
func (h *Handler) Create(c *gin.Context) {
	var input service.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		h.logger.Error("create product failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// GetByID godoc
// @Summary     Get a product by ID
// @Tags        products
// @Produce     json
// @Param       id  path     string true "Product ID" format(uuid)
// @Success     200 {object} domain.Product
// @Failure     400 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /products/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	p, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, common.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		h.logger.Error("get product failed", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get product"})
		return
	}

	c.JSON(http.StatusOK, p)
}

// List godoc
// @Summary     List products
// @Tags        products
// @Produce     json
// @Param       min_price query    number  false "Minimum price"
// @Param       max_price query    number  false "Maximum price"
// @Param       page      query    int     false "Page number"     default(1)
// @Param       page_size query    int     false "Page size"       default(20)
// @Success     200       {object} map[string]any
// @Failure     500       {object} map[string]string
// @Router      /products [get]
func (h *Handler) List(c *gin.Context) {
	filter := service.Filter{
		Page:     parseIntQuery(c, "page", 1),
		PageSize: parseIntQuery(c, "page_size", 20),
	}
	if v := c.Query("min_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			filter.MinPrice = f
		}
	}
	if v := c.Query("max_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			filter.MaxPrice = f
		}
	}

	products, total, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		h.logger.Error("list products failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      products,
		"total":     total,
		"page":      filter.Page,
		"page_size": filter.PageSize,
	})
}

// Update godoc
// @Summary     Update a product
// @Tags        products
// @Accept      json
// @Produce     json
// @Param       id   path     string             true "Product ID" format(uuid)
// @Param       body body     service.UpdateInput true "Fields to update"
// @Success     200  {object} domain.Product
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Failure     500  {object} map[string]string
// @Router      /products/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var input service.UpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.svc.Update(c.Request.Context(), id, input)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrProductNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		case errors.Is(err, common.ErrInvalidPrice):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			h.logger.Error("update product failed", zap.String("id", id.String()), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update product"})
		}
		return
	}

	c.JSON(http.StatusOK, p)
}

// Delete godoc
// @Summary     Delete a product
// @Tags        products
// @Param       id  path string true "Product ID" format(uuid)
// @Success     204
// @Failure     400 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /products/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, common.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		h.logger.Error("delete product failed", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete product"})
		return
	}

	c.Status(http.StatusNoContent)
}

func parseIntQuery(c *gin.Context, key string, defaultVal int) int {
	v := c.Query(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return defaultVal
	}
	return n
}
