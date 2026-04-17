package handler

import (
	"context"
	"errors"
	"net/http"
	"payment-service/internal/common"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"payment-service/internal/payment/domain"
	"payment-service/internal/payment/service"
)

type PaymentService interface {
	Process(ctx context.Context, req service.ProcessRequest) (*domain.Payment, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error)
	GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error)
}

type Handler struct {
	svc    PaymentService
	logger *zap.Logger
}

func NewHandler(svc PaymentService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// Process godoc
// @Summary     Process a payment
// @Tags        payments
// @Accept      json
// @Produce     json
// @Param       body body     service.ProcessRequest true "Payment payload"
// @Success     201  {object} domain.Payment
// @Failure     400  {object} map[string]string
// @Failure     409  {object} map[string]string
// @Failure     422  {object} map[string]string
// @Failure     500  {object} map[string]string
// @Router      /payments [post]
func (h *Handler) Process(c *gin.Context) {
	var req service.ProcessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.svc.Process(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrInvalidAmount):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, common.ErrPaymentAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.logger.Error("process payment failed", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process payment"})
		}
		return
	}

	c.JSON(http.StatusCreated, p)
}

// GetByID godoc
// @Summary     Get a payment by ID
// @Tags        payments
// @Produce     json
// @Param       id  path     string true "Payment ID" format(uuid)
// @Success     200 {object} domain.Payment
// @Failure     400 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /payments/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment id"})
		return
	}

	p, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, common.ErrPaymentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		h.logger.Error("get payment failed", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get payment"})
		return
	}

	c.JSON(http.StatusOK, p)
}

// GetByOrderID godoc
// @Summary     Get a payment by order ID
// @Tags        payments
// @Produce     json
// @Param       order_id path     string true "Order ID" format(uuid)
// @Success     200      {object} domain.Payment
// @Failure     400      {object} map[string]string
// @Failure     404      {object} map[string]string
// @Failure     500      {object} map[string]string
// @Router      /payments/order/{order_id} [get]
func (h *Handler) GetByOrderID(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	p, err := h.svc.GetByOrderID(c.Request.Context(), orderID)
	if err != nil {
		if errors.Is(err, common.ErrPaymentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		h.logger.Error("get payment by order failed", zap.String("order_id", orderID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get payment"})
		return
	}

	c.JSON(http.StatusOK, p)
}
