package product

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type PostgresRepository struct {
	db DB
}

type DB interface {
	QueryRow(
		ctx context.Context,
		sql string,
		args ...any,
	) pgx.Row
}

func NewPostgresRepository(db DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	tenantID string,
	createdBy string,
	name string,
	description string,
	price float64,
) (*Product, error) {
	const query = `
		INSERT INTO products (
			tenant_id,
			created_by,
			name,
			description,
			price
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING
			id,
			tenant_id,
			created_by,
			name,
			description,
			price,
			status,
			created_at,
			updated_at
	`

	var product Product

	err := r.db.QueryRow(
		ctx,
		query,
		tenantID,
		createdBy,
		name,
		description,
		price,
	).Scan(
		&product.ID,
		&product.TenantID,
		&product.CreatedBy,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Status,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	return &product, nil
}
