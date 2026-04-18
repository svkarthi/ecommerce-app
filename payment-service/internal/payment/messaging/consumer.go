package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	"payment-service/internal/payment/domain"
)

type MessageHandler func(ctx context.Context, event domain.Event) error

type Consumer struct {
	reader   *kafkago.Reader
	handlers map[domain.EventType]MessageHandler
	logger   *zap.Logger
}

func NewConsumer(brokers []string, topic, groupID string, logger *zap.Logger) *Consumer {
	r := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	return &Consumer{
		reader:   r,
		handlers: make(map[domain.EventType]MessageHandler),
		logger:   logger,
	}
}

func (c *Consumer) Register(eventType domain.EventType, fn MessageHandler) {
	c.handlers[eventType] = fn
}

func (c *Consumer) Run(ctx context.Context) error {
	c.logger.Info("kafka consumer started")
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("kafka consumer: read: %w", err)
		}

		var event domain.Event
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			c.logger.Warn("kafka consumer: unmarshal failed", zap.Error(err))
			continue
		}

		handler, ok := c.handlers[event.EventType]
		if !ok {
			c.logger.Debug("kafka consumer: no handler", zap.String("type", string(event.EventType)))
			continue
		}

		if err := handler(ctx, event); err != nil {
			c.logger.Error("kafka consumer: handler error",
				zap.String("type", string(event.EventType)),
				zap.Error(err),
			)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
