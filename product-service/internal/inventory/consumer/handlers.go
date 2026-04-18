package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"product-service/internal/config"
	"product-service/internal/inventory/repository"
	invService "product-service/internal/inventory/service"
	"product-service/internal/messaging"
	"product-service/internal/product/domain"
)

type inventoryService interface {
	Reserve(ctx context.Context, req invService.ReserveRequest) error
}

type handlers struct {
	svc       inventoryService
	publisher messaging.EventPublisher
}

func (h *handlers) onInventoryReserve(ctx context.Context, event domain.Event) error {
	b, _ := json.Marshal(event.Payload)
	var req invService.ReserveRequest
	if err := json.Unmarshal(b, &req); err != nil {
		return fmt.Errorf("inventory.reserve: unmarshal payload: %w", err)
	}

	if err := h.svc.Reserve(ctx, req); err != nil {
		_ = h.publisher.Publish(ctx, domain.Event{Type: domain.EventInventoryFailed, Payload: map[string]string{
			"order_id": req.OrderID,
			"reason":   err.Error(),
		}})
		return nil
	}

	return h.publisher.Publish(ctx, domain.Event{Type: domain.EventInventoryReserved, Payload: req})
}

func RegisterConsumerHandlers(ctx context.Context, db *pgxpool.Pool, kafkaCfg config.KafkaConfig, logger *zap.Logger) func() {
	repo := repository.NewRepository(db)
	h := &handlers{
		svc:       invService.NewService(db, repo),
		publisher: messaging.NewProducer(kafkaCfg.Brokers, kafkaCfg.Topic),
	}

	c := messaging.NewConsumer(kafkaCfg.Brokers, kafkaCfg.Topic, kafkaCfg.ConsumerGroup, logger)
	c.Register(domain.EventInventoryReserve, h.onInventoryReserve)

	go func() {
		if err := c.Run(ctx); err != nil {
			logger.Error("inventory consumer stopped", zap.Error(err))
		}
	}()

	return func() { c.Close() }
}
