package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	"order-service/internal/order/domain"
)

const tracerName = "order-service/messaging"

type MessageHandler func(ctx context.Context, event domain.Event) error

type Consumer struct {
	reader   *kafkago.Reader
	handlers map[domain.EventType]MessageHandler
	logger   *zap.Logger
}

// headerCarrier adapts Kafka message headers to the OTEL TextMapCarrier interface.
type headerCarrier struct {
	headers *[]kafkago.Header
}

func (c *headerCarrier) Get(key string) string {
	for _, h := range *c.headers {
		if h.Key == key {
			return string(h.Value)
		}
	}
	return ""
}

func (c *headerCarrier) Set(key, value string) {
	*c.headers = append(*c.headers, kafkago.Header{Key: key, Value: []byte(value)})
}

func (c *headerCarrier) Keys() []string {
	keys := make([]string, len(*c.headers))
	for i, h := range *c.headers {
		keys[i] = h.Key
	}
	return keys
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
	tracer := otel.Tracer(tracerName)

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

		msgCtx := otel.GetTextMapPropagator().Extract(ctx, &headerCarrier{headers: &msg.Headers})
		msgCtx, span := tracer.Start(msgCtx, string(event.EventType),
			trace.WithSpanKind(trace.SpanKindConsumer),
			trace.WithAttributes(
				semconv.MessagingSystemKafka,
				semconv.MessagingOperationTypeReceive,
				semconv.MessagingDestinationName(msg.Topic),
			),
		)

		if err := handler(msgCtx, event); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			c.logger.Error("kafka consumer: handler error",
				zap.String("type", string(event.EventType)),
				zap.Error(err),
			)
		}
		span.End()
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
