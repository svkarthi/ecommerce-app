package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"

	"payment-service/internal/payment/domain"
)

type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}

type producer struct {
	writer *kafkago.Writer
}

func NewProducer(brokers []string, topic string) EventPublisher {
	w := &kafkago.Writer{
		Addr:         kafkago.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafkago.LeastBytes{},
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		RequiredAcks: kafkago.RequireOne,
	}
	return &producer{writer: w}
}

func (p *producer) Publish(ctx context.Context, event domain.Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("kafka producer: marshal event: %w", err)
	}

	headers := make([]kafkago.Header, 0)
	otel.GetTextMapPropagator().Inject(ctx, &headerCarrier{headers: &headers})

	if err := p.writer.WriteMessages(ctx, kafkago.Message{
		Key:     []byte(string(event.EventType)),
		Value:   payload,
		Headers: headers,
		Time:    time.Now(),
	}); err != nil {
		return fmt.Errorf("kafka producer: write message: %w", err)
	}
	return nil
}

func (p *producer) Close() error {
	return p.writer.Close()
}
