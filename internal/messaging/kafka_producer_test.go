package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"distributed-order-processing/internal/order"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
)

type fakeProducer struct {
	record *kgo.Record
	err    error
	closed bool
}

func (f *fakeProducer) Produce(_ context.Context, record *kgo.Record) error {
	f.record = record
	return f.err
}
func (f *fakeProducer) Close() { f.closed = true }

func TestKafkaProducerPublishOrderCreated(t *testing.T) {
	fake := &fakeProducer{}
	producer := &KafkaProducer{client: fake, topic: "order-events"}
	created := order.Order{
		ID: uuid.New(), CustomerID: uuid.New(),
		TotalAmount: 12.5, Currency: "USD",
	}
	if err := producer.PublishOrderCreated(context.Background(), created); err != nil {
		t.Fatalf("PublishOrderCreated() error = %v", err)
	}
	if fake.record == nil || fake.record.Topic != "order-events" ||
		string(fake.record.Key) != created.ID.String() {
		t.Fatalf("unexpected Kafka record: %+v", fake.record)
	}
	var payload map[string]any
	if err := json.Unmarshal(fake.record.Value, &payload); err != nil {
		t.Fatalf("decode published value: %v", err)
	}
	if payload["event_type"] != "order.created" {
		t.Fatalf("event_type = %v", payload["event_type"])
	}

	producer.Close()
	if !fake.closed {
		t.Fatal("Close() did not close client")
	}
}

func TestKafkaProducerReturnsPublishError(t *testing.T) {
	want := errors.New("broker unavailable")
	fake := &fakeProducer{err: want}
	producer := &KafkaProducer{client: fake, topic: "order-events"}
	err := producer.PublishOrderCreated(context.Background(), order.Order{ID: uuid.New()})
	if !errors.Is(err, want) {
		t.Fatalf("PublishOrderCreated() error = %v, want wrapped %v", err, want)
	}
}

func TestNewKafkaProducerRequiresConfiguration(t *testing.T) {
	if _, err := NewKafkaProducer(nil, "order-events"); err == nil {
		t.Fatal("NewKafkaProducer() with no brokers succeeded")
	}
	if _, err := NewKafkaProducer([]string{"kafka:9092"}, ""); err == nil {
		t.Fatal("NewKafkaProducer() with no topic succeeded")
	}
}
