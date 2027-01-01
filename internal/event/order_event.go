package event

import (
	"encoding/json"
	"time"

	"distributed-order-processing/internal/order"

	"github.com/google/uuid"
)

const OrderCreatedType = "order.created"

type OrderCreatedEvent struct {
	EventID    uuid.UUID        `json:"event_id"`
	EventType  string           `json:"event_type"`
	OccurredAt time.Time        `json:"occurred_at"`
	Data       OrderCreatedData `json:"data"`
}

type OrderCreatedData struct {
	OrderID     uuid.UUID `json:"order_id"`
	CustomerID  uuid.UUID `json:"customer_id"`
	TotalAmount float64   `json:"total_amount"`
	Currency    string    `json:"currency"`
}

func NewOrderCreated(order order.Order) OrderCreatedEvent {
	return OrderCreatedEvent{
		EventID:    uuid.New(),
		EventType:  OrderCreatedType,
		OccurredAt: time.Now().UTC(),
		Data: OrderCreatedData{
			OrderID:     order.ID,
			CustomerID:  order.CustomerID,
			TotalAmount: order.TotalAmount, Currency: order.Currency,
		},
	}
}

func (e OrderCreatedEvent) Marshal() ([]byte, error) {
	return json.Marshal(e)
}
