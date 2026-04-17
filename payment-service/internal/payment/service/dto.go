package service

import "github.com/google/uuid"

type ProcessRequest struct {
	OrderID uuid.UUID `json:"order_id"`
	Amount  float64   `json:"amount"`
}
