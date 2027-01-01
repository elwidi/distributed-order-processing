package order

import (
	"time"

	"github.com/google/uuid"
	
	"errors"
)

type Order struct {
	ID          uuid.UUID `json:"id"`
	CustomerID  uuid.UUID `json:"customer_id"`
	Status      string    `json:"status"`
	TotalAmount float64   `json:"total_amount"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateOrderRequest struct {
	CustomerID  uuid.UUID `json:"customer_id"`
	TotalAmount float64   `json:"total_amount"`
	Currency    string    `json:"currency"`
}


var (
    ErrOrderNotFound = errors.New("order not found")
    ErrOrderCannotBeCancelled = errors.New(
        "order cannot be cancelled",
    )
)