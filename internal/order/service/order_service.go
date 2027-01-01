
package service

import (
	"context"
	"errors"
	"strings"
	"github.com/google/uuid"
	"distributed-order-processing/internal/order"
	"distributed-order-processing/internal/order/repository"
)

type OrderService struct {
	Repository *repository.OrderRepository
}

func NewOrderService(
	repo *repository.OrderRepository,
) *OrderService {
	return &OrderService{
		Repository: repo,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	req order.CreateOrderRequest,
) (*order.Order, error) {

	if req.CustomerID == [16]byte{} {
		return nil, errors.New("invalid customer_id")
	}

	if req.TotalAmount <= 0 {
		return nil, errors.New("total_amount must be greater than zero")
	}

	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))

	if len(req.Currency) != 3 {
		return nil, errors.New("currency must contain 3 characters")
	}

	return s.Repository.Create(ctx, req)
}


func (s *OrderService) GetOrder(
    ctx context.Context,
    id uuid.UUID,
) (*order.Order, error) {

    return s.Repository.GetByID(ctx, id)
}

func (s *OrderService) ListOrders(ctx context.Context) ([]order.Order, error) {
	return s.Repository.List(ctx)
}


func (s *OrderService) CancelOrder(
    ctx context.Context,
    id uuid.UUID,
) (order.Order, error) {

    return s.Repository.Cancel(ctx, id)
}
