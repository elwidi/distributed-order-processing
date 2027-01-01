
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"distributed-order-processing/internal/order"
	"distributed-order-processing/internal/order/repository"

	"github.com/google/uuid"
)

type OrderService struct {
	Repository *repository.OrderRepository
	Publisher  OrderCreatedPublisher
}

type OrderCreatedPublisher interface {
	PublishOrderCreated(context.Context, order.Order) error
}

var ErrOrderPublishFailed = errors.New("order.created publish failed")

func NewOrderService(
	repo *repository.OrderRepository,
	publishers ...OrderCreatedPublisher,
) *OrderService {
	svc := &OrderService{Repository: repo}
	if len(publishers) > 0 {
		svc.Publisher = publishers[0]
	}
	return svc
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

	created, err := s.Repository.Create(ctx, req)
	if err != nil {
		return nil, err
	}
	if s.Publisher != nil {
		if err := s.Publisher.PublishOrderCreated(ctx, *created); err != nil {
			return nil, fmt.Errorf("order persisted but %w: %w", ErrOrderPublishFailed, err)
		}
	}
	return created, nil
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
