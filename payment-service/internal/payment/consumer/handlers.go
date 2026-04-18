package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"payment-service/internal/config"
	"payment-service/internal/payment/domain"
	"payment-service/internal/payment/messaging"
	"payment-service/internal/payment/repository"
	"payment-service/internal/payment/service"
)

type paymentService interface {
	Process(ctx context.Context, req service.ProcessRequest) (*domain.Payment, error)
}

type handlers struct {
	svc       paymentService
	publisher messaging.EventPublisher
}

func (h *handlers) onPaymentProcess(ctx context.Context, event domain.Event) error {
	b, _ := json.Marshal(event.Payload)
	var req service.ProcessRequest
	if err := json.Unmarshal(b, &req); err != nil {
		return fmt.Errorf("payment.process: unmarshal payload: %w", err)
	}

	payment, err := h.svc.Process(ctx, req)
	if err != nil {
		_ = h.publisher.Publish(ctx, domain.NewEvent(domain.EventPaymentFailed, map[string]any{
			"order_id": req.OrderID,
			"reason":   err.Error(),
		}))
		return nil
	}

	return h.publisher.Publish(ctx, domain.NewEvent(domain.EventPaymentSuccess, map[string]any{
		"order_id": payment.OrderID,
		"amount":   payment.Amount,
	}))
}

func RegisterConsumerHandlers(ctx context.Context, db *pgxpool.Pool, kafkaCfg config.KafkaConfig, logger *zap.Logger) func() {
	h := &handlers{
		svc:       service.NewService(repository.NewRepository(db)),
		publisher: messaging.NewProducer(kafkaCfg.Brokers, kafkaCfg.Topic),
	}

	c := messaging.NewConsumer(kafkaCfg.Brokers, kafkaCfg.Topic, kafkaCfg.ConsumerGroup, logger)
	c.Register(domain.EventPaymentProcess, h.onPaymentProcess)

	go func() {
		if err := c.Run(ctx); err != nil {
			logger.Error("payment consumer stopped", zap.Error(err))
		}
	}()

	return func() { c.Close() }
}
