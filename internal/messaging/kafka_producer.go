package messaging

import (
	"context"
	"errors"
	"fmt"

	"distributed-order-processing/internal/event"
	"distributed-order-processing/internal/order"

	"github.com/twmb/franz-go/pkg/kgo"
)

type syncProducer interface {
	Produce(context.Context, *kgo.Record) error
	Close()
}

type kafkaClient struct{ client *kgo.Client }

func (c kafkaClient) Produce(ctx context.Context, record *kgo.Record) error {
	return c.client.ProduceSync(ctx, record).FirstErr()
}

func (c kafkaClient) Close() { c.client.Close() }

type KafkaProducer struct {
	client syncProducer
	topic  string
}

func NewKafkaProducer(brokers []string, topic string) (*KafkaProducer, error) {
	validBrokers := make([]string, 0, len(brokers))
	for _, broker := range brokers {
		if broker != "" {
			validBrokers = append(validBrokers, broker)
		}
	}
	if len(validBrokers) == 0 {
		return nil, errors.New("at least one Kafka broker is required")
	}
	if topic == "" {
		return nil, errors.New("Kafka topic is required")
	}

	client, err := kgo.NewClient(kgo.SeedBrokers(validBrokers...))
	if err != nil {
		return nil, fmt.Errorf("create Kafka client: %w", err)
	}
	return &KafkaProducer{client: kafkaClient{client: client}, topic: topic}, nil
}

func (p *KafkaProducer) PublishOrderCreated(ctx context.Context, created order.Order) error {
	payload, err := event.NewOrderCreated(created).Marshal()
	if err != nil {
		return fmt.Errorf("serialize order.created event: %w", err)
	}

	if err := p.client.Produce(ctx, &kgo.Record{
		Topic: p.topic,
		Key:   []byte(created.ID.String()),
		Value: payload,
	}); err != nil {
		return fmt.Errorf("publish order.created event: %w", err)
	}
	return nil
}

func (p *KafkaProducer) Close() {
	p.client.Close()
}
