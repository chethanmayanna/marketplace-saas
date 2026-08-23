package customer

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryInterface interface {
	Create(
		ctx context.Context,
		email string,
		passwordHash string,
		firstName string,
		lastName string,
	) (*Customer, error)

	FindByEmail(
		ctx context.Context,
		email string,
	) (*Customer, string, error)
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
	email string,
	passwordHash string,
	firstName string,
	lastName string,
) (*Customer, error) {
	const query = `
		INSERT INTO customers (
			email,
			password_hash,
			first_name,
			last_name
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			id,
			email,
			first_name,
			last_name,
			status,
			created_at,
			updated_at
	`

	var customer Customer

	err := r.db.QueryRow(
		ctx,
		query,
		email,
		passwordHash,
		firstName,
		lastName,
	).Scan(
		&customer.ID,
		&customer.Email,
		&customer.FirstName,
		&customer.LastName,
		&customer.Status,
		&customer.CreatedAt,
		&customer.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create customer: %w", err)
	}

	return &customer, nil
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (*Customer, string, error) {
	const query = `
		SELECT
			id,
			email,
			password_hash,
			first_name,
			last_name,
			status,
			created_at,
			updated_at
		FROM customers
		WHERE email = $1
	`

	var customer Customer
	var passwordHash string

	err := r.db.QueryRow(
		ctx,
		query,
		email,
	).Scan(
		&customer.ID,
		&customer.Email,
		&passwordHash,
		&customer.FirstName,
		&customer.LastName,
		&customer.Status,
		&customer.CreatedAt,
		&customer.UpdatedAt,
	)

	if err != nil {
		return nil, "", fmt.Errorf("find customer by email: %w", err)
	}

	return &customer, passwordHash, nil
}
