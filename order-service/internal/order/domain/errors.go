package domain

import "errors"

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrOrderAlreadyFinal = errors.New("order is already in a final state")
	ErrEmptyItems        = errors.New("order must have at least one item")
)
