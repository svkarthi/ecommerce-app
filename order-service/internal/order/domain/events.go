package domain

import (
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	// Published by order-service
	EventOrderCreated   EventType = "order.created"
	EventOrderConfirmed EventType = "order.confirmed"
	EventOrderCancelled EventType = "order.cancelled"

	// Published by order-service → consumed by inventory-service
	EventInventoryReserve EventType = "inventory.reserve"

	// Consumed by order-service ← published by inventory-service
	EventInventoryReserved EventType = "inventory.reserved"

	// Published by order-service → consumed by payment-service
	EventPaymentProcess EventType = "payment.process"

	// Consumed by order-service ← published by payment-service
	EventPaymentSuccess EventType = "payment.success"
	EventPaymentFailed  EventType = "payment.failed"
)

type Event struct {
	EventID   string    `json:"event_id"`
	EventType EventType `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Payload   any       `json:"payload"`
}

func NewEvent(eventType EventType, payload any) Event {
	return Event{
		EventID:   uuid.New().String(),
		EventType: eventType,
		Timestamp: time.Now().UTC(),
		Payload:   payload,
	}
}
