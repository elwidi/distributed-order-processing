package event

import (
	"encoding/json"
	"testing"
	"time"

	"distributed-order-processing/internal/order"

	"github.com/google/uuid"
)

func TestOrderCreatedMarshal(t *testing.T) {
	orderID := uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	customerID := uuid.MustParse("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	event := OrderCreatedEvent{
		EventID:    uuid.MustParse("cccccccc-cccc-4ccc-8ccc-cccccccccccc"),
		EventType:  OrderCreatedType,
		OccurredAt: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC),
		Data: OrderCreatedData{
			OrderID: orderID, CustomerID: customerID,
			TotalAmount: 42.5, Currency: "USD",
		},
	}
	payload, err := event.Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("decode event: %v", err)
	}
	if got["event_id"] != event.EventID.String() || got["event_type"] != OrderCreatedType {
		t.Fatalf("unexpected event envelope: %s", payload)
	}
	data, ok := got["data"].(map[string]any)
	if !ok || data["order_id"] != orderID.String() ||
		data["customer_id"] != customerID.String() ||
		data["currency"] != "USD" || data["total_amount"] != 42.5 {
		t.Fatalf("unexpected event data: %s", payload)
	}

	created := NewOrderCreated(order.Order{
		ID: orderID, CustomerID: customerID,
		TotalAmount: 42.5, Currency: "USD",
	})
	if created.EventID == uuid.Nil || created.EventType != OrderCreatedType || created.OccurredAt.IsZero() {
		t.Fatalf("constructor did not populate event metadata: %+v", created)
	}
}
