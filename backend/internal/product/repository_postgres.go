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

	Query(
		ctx context.Context,
		sql string,
		args ...any,
	) (pgx.Rows, error)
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

func (r *PostgresRepository) FindByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Product, error) {
	const query = `
		SELECT
			id,
			tenant_id,
			created_by,
			name,
			description,
			price,
			status,
			created_at,
			updated_at
		FROM products
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("find products by tenant: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)

	for rows.Next() {
		var product Product

		err := rows.Scan(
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
			return nil, fmt.Errorf("scan product: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *PostgresRepository) FindByID(
	ctx context.Context,
	id string,
) (*Product, error) {
	const query = `
		SELECT
			id,
			tenant_id,
			created_by,
			name,
			description,
			price,
			status,
			created_at,
			updated_at
		FROM products
		WHERE id = $1
	`

	var product Product

	err := r.db.QueryRow(
		ctx,
		query,
		id,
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
		return nil, fmt.Errorf("find product: %w", err)
	}

	return &product, nil
}

func (r *PostgresRepository) Update(
	ctx context.Context,
	id string,
	name string,
	description string,
	price float64,
	status string,
) (*Product, error) {
	const query = `
		UPDATE products
		SET
			name = $2,
			description = $3,
			price = $4,
			status = $5,
			updated_at = now()
		WHERE id = $1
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
		id,
		name,
		description,
		price,
		status,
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
		return nil, fmt.Errorf("update product: %w", err)
	}

	return &product, nil
}

func (r *PostgresRepository) FindActiveByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Product, error) {
	const query = `
		SELECT
			id,
			tenant_id,
			created_by,
			name,
			description,
			price,
			status,
			created_at,
			updated_at
		FROM products
		WHERE tenant_id = $1
		  AND status = 'active'
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("find active products by tenant: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)

	for rows.Next() {
		var product Product

		err := rows.Scan(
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
			return nil, fmt.Errorf("scan active product: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active products: %w", err)
	}

	return products, nil
}
