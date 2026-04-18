package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"order-service/internal/order/domain"
	"order-service/internal/order/service"
)

type OrderService interface {
	CreateOrder(ctx context.Context, req service.CreateOrderRequest) (*domain.Order, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus) error
}

type Publisher interface {
	Publish(ctx context.Context, event domain.Event) error
}

type Handler struct {
	svc       OrderService
	publisher Publisher
	logger    *zap.Logger
}

func NewHandler(svc OrderService, publisher Publisher, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, publisher: publisher, logger: logger}
}

// CreateOrder godoc
// @Summary     Create an order
// @Tags        orders
// @Accept      json
// @Produce     json
// @Param       body body     service.CreateOrderRequest true "Order payload"
// @Success     201  {object} domain.Order
// @Failure     400  {object} map[string]string
// @Failure     422  {object} map[string]string
// @Failure     500  {object} map[string]string
// @Router      /orders [post]
func (h *Handler) CreateOrder(c *gin.Context) {
	var req service.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.svc.CreateOrder(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyItems) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("create order failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create order"})
		return
	}

	items := make([]map[string]any, len(order.Items))
	for i, item := range order.Items {
		items[i] = map[string]any{
			"product_id": item.ProductID,
			"quantity":   item.Quantity,
		}
	}
	event := domain.NewEvent(domain.EventInventoryReserve, map[string]any{
		"order_id": order.ID,
		"items":    items,
	})
	if err := h.publisher.Publish(c.Request.Context(), event); err != nil {
		h.logger.Error("publish order.created failed", zap.String("order_id", order.ID.String()), zap.Error(err))
	}

	c.JSON(http.StatusCreated, order)
}

// GetOrder godoc
// @Summary     Get an order by ID
// @Tags        orders
// @Produce     json
// @Param       id  path     string true "Order ID" format(uuid)
// @Success     200 {object} domain.Order
// @Failure     400 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /orders/{id} [get]
func (h *Handler) GetOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	order, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrOrderNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		h.logger.Error("get order failed", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get order"})
		return
	}

	c.JSON(http.StatusOK, order)
}
