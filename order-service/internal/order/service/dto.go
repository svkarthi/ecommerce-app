package service

import (
	"github.com/google/uuid"

	"order-service/internal/order/domain"
)

type CreateOrderRequest struct {
	CustomerID      uuid.UUID      `json:"customer_id"      binding:"required"`
	Items           []ItemInput    `json:"items"            binding:"required,min=1,dive"`
	ShippingAddress domain.Address `json:"shipping_address"`
}

type ItemInput struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Name      string    `json:"name"       binding:"required"`
	Price     float64   `json:"price"      binding:"required,gt=0"`
	Quantity  int       `json:"quantity"   binding:"required,gt=0"`
}
