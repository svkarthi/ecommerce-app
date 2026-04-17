package common

import "errors"

var (
	ErrPaymentNotFound      = errors.New("payment not found")
	ErrPaymentAlreadyExists = errors.New("payment already exists for this order")
	ErrInvalidAmount        = errors.New("amount must be greater than zero")
)
