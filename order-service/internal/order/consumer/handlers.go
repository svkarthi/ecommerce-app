package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"order-service/internal/config"
	"order-service/internal/order/messaging"
	"order-service/internal/order/domain"
	"order-service/internal/order/repository"
	"order-service/internal/order/service"
)

type handlers struct {
	svc              *service.Service
	paymentsProducer messaging.EventPublisher
}

func (h *handlers) onInventoryReserved(ctx context.Context, event domain.Event) error {
	b, _ := json.Marshal(event.Payload)
	var payload struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		return fmt.Errorf("inventory.reserved: unmarshal: %w", err)
	}

	order, err := h.svc.GetByID(ctx, payload.OrderID)
	if err != nil {
		return fmt.Errorf("inventory.reserved: get order: %w", err)
	}

	return h.paymentsProducer.Publish(ctx, domain.NewEvent(domain.EventPaymentProcess, map[string]any{
		"order_id": order.ID,
		"amount":   order.TotalAmount,
	}))
}

func (h *handlers) onPaymentSuccess(ctx context.Context, event domain.Event) error {
	b, _ := json.Marshal(event.Payload)
	var payload struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		return fmt.Errorf("payment.success: unmarshal: %w", err)
	}
	return h.svc.UpdateStatus(ctx, payload.OrderID, domain.StatusConfirmed)
}

func (h *handlers) onPaymentFailed(ctx context.Context, event domain.Event) error {
	b, _ := json.Marshal(event.Payload)
	var payload struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		return fmt.Errorf("payment.failed: unmarshal: %w", err)
	}
	return h.svc.UpdateStatus(ctx, payload.OrderID, domain.StatusFailed)
}

func RegisterSagaHandlers(ctx context.Context, db *pgxpool.Pool, kafkaCfg config.KafkaConfig, logger *zap.Logger) func() {
	h := &handlers{
		svc:              service.NewService(repository.NewRepository(db)),
		paymentsProducer: messaging.NewProducer(kafkaCfg.Brokers, kafkaCfg.PaymentsTopic),
	}

	inventoryConsumer := messaging.NewConsumer(kafkaCfg.Brokers, kafkaCfg.InventoryTopic, kafkaCfg.ConsumerGroup, logger)
	paymentsConsumer := messaging.NewConsumer(kafkaCfg.Brokers, kafkaCfg.PaymentsTopic, kafkaCfg.ConsumerGroup, logger)

	inventoryConsumer.Register(domain.EventInventoryReserved, h.onInventoryReserved)
	paymentsConsumer.Register(domain.EventPaymentSuccess, h.onPaymentSuccess)
	paymentsConsumer.Register(domain.EventPaymentFailed, h.onPaymentFailed)

	go func() {
		if err := inventoryConsumer.Run(ctx); err != nil {
			logger.Error("inventory consumer stopped", zap.Error(err))
		}
	}()

	go func() {
		if err := paymentsConsumer.Run(ctx); err != nil {
			logger.Error("payments consumer stopped", zap.Error(err))
		}
	}()

	return func() {
		inventoryConsumer.Close()
		paymentsConsumer.Close()
	}
}
