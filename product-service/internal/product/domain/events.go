package domain

type EventType string

const (
	EventInventoryReserve  EventType = "inventory.reserve"
	EventInventoryReserved EventType = "inventory.reserved"
	EventInventoryFailed   EventType = "inventory.failed"
)

type Event struct {
	Type    EventType `json:"type"`
	Payload any       `json:"payload"`
}
