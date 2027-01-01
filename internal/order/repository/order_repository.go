
package repository

import (
    "context"
    "errors"

    "distributed-order-processing/internal/order"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	DB *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{
		DB: db,
	}
}

func (r *OrderRepository) Create(
	ctx context.Context,
	req order.CreateOrderRequest,
) (*order.Order, error) {

	query := `
		INSERT INTO orders (
			customer_id,
			total_amount,
			currency
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			customer_id,
			status,
			total_amount,
			currency,
			created_at,
			updated_at
	`

	var result order.Order

	err := r.DB.QueryRow(
		ctx,
		query,
		req.CustomerID,
		req.TotalAmount,
		req.Currency,
	).Scan(
		&result.ID,
		&result.CustomerID,
		&result.Status,
		&result.TotalAmount,
		&result.Currency,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *OrderRepository) GetByID(
    ctx context.Context,
    id uuid.UUID,
) (*order.Order, error) {

    query := `
        SELECT
            id,
            customer_id,
            status,
            total_amount,
            currency,
            created_at,
            updated_at
        FROM orders
        WHERE id = $1
    `

    var result order.Order

    err := r.DB.QueryRow(ctx, query, id).Scan(
        &result.ID,
        &result.CustomerID,
        &result.Status,
        &result.TotalAmount,
        &result.Currency,
        &result.CreatedAt,
        &result.UpdatedAt,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, order.ErrOrderNotFound
    }

    if err != nil {
        return nil, err
    }

    return &result, nil
}

func (r *OrderRepository) List(ctx context.Context) ([]order.Order, error) {
	query := `
		SELECT
			id,
			customer_id,
			status,
			total_amount,
			currency,
			created_at,
			updated_at
		FROM orders
		ORDER BY created_at DESC, id DESC
	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]order.Order, 0)
	for rows.Next() {
		var result order.Order
		if err := rows.Scan(
			&result.ID,
			&result.CustomerID,
			&result.Status,
			&result.TotalAmount,
			&result.Currency,
			&result.CreatedAt,
			&result.UpdatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, result)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) Cancel(
    ctx context.Context,
    id uuid.UUID,
) (order.Order, error) {

    query := `
        UPDATE orders
        SET status = 'CANCELLED',
            updated_at = NOW()
        WHERE id = $1
          AND status = 'CREATED'
        RETURNING
            id,
            customer_id,
            status,
            total_amount,
            currency,
            created_at,
            updated_at
    `

    var o order.Order

    err := r.DB.QueryRow(ctx, query, id).Scan(
        &o.ID,
        &o.CustomerID,
        &o.Status,
        &o.TotalAmount,
        &o.Currency,
        &o.CreatedAt,
        &o.UpdatedAt,
    )

    if err == nil {
        return o, nil
    }

    if !errors.Is(err, pgx.ErrNoRows) {
        return order.Order{}, err
    }

    // No updated row: determine whether order exists.
    err = r.DB.QueryRow(
        ctx,
        `SELECT id FROM orders WHERE id = $1`,
        id,
    ).Scan(&o.ID)

    if errors.Is(err, pgx.ErrNoRows) {
        return order.Order{}, order.ErrOrderNotFound
    }

    if err != nil {
        return order.Order{}, err
    }

    return order.Order{}, order.ErrOrderCannotBeCancelled
}
