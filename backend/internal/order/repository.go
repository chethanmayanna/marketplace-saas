package order

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryInterface interface {
	Create(
		ctx context.Context,
		tenantID string,
		customerID string,
		items []OrderItem,
		totalAmount float64,
	) (*Order, error)

	FindByCustomerID(
		ctx context.Context,
		customerID string,
	) ([]Order, error)

	FindByTenantID(
		ctx context.Context,
		tenantID string,
	) ([]Order, error)
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	tenantID string,
	customerID string,
	items []OrderItem,
	totalAmount float64,
) (*Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	const createOrderQuery = `
		INSERT INTO orders (
			tenant_id,
			customer_id,
			total_amount
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			tenant_id,
			customer_id,
			status,
			total_amount,
			created_at,
			updated_at
	`

	var order Order

	err = tx.QueryRow(
		ctx,
		createOrderQuery,
		tenantID,
		customerID,
		totalAmount,
	).Scan(
		&order.ID,
		&order.TenantID,
		&order.CustomerID,
		&order.Status,
		&order.TotalAmount,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	const createItemQuery = `
		INSERT INTO order_items (
			order_id,
			product_id,
			quantity,
			unit_price,
			subtotal
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	for _, item := range items {
		_, err := tx.Exec(
			ctx,
			createItemQuery,
			order.ID,
			item.ProductID,
			item.Quantity,
			item.UnitPrice,
			item.Subtotal,
		)
		if err != nil {
			return nil, fmt.Errorf("create order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit order: %w", err)
	}

	return &order, nil
}

func (r *Repository) FindByCustomerID(
	ctx context.Context,
	customerID string,
) ([]Order, error) {
	const query = `
		SELECT
			id,
			tenant_id,
			customer_id,
			status,
			total_amount,
			created_at,
			updated_at
		FROM orders
		WHERE customer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, fmt.Errorf("find customer orders: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0)

	for rows.Next() {
		var order Order

		if err := rows.Scan(
			&order.ID,
			&order.TenantID,
			&order.CustomerID,
			&order.Status,
			&order.TotalAmount,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate customer orders: %w", err)
	}

	return orders, nil
}

func (r *Repository) FindByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Order, error) {
	const query = `
		SELECT
			id,
			tenant_id,
			customer_id,
			status,
			total_amount,
			created_at,
			updated_at
		FROM orders
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("find tenant orders: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0)

	for rows.Next() {
		var order Order

		if err := rows.Scan(
			&order.ID,
			&order.TenantID,
			&order.CustomerID,
			&order.Status,
			&order.TotalAmount,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tenant orders: %w", err)
	}

	return orders, nil
}
