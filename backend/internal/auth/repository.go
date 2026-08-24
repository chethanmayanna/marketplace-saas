package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUserNotFound = errors.New("user not found")

type UserRecord struct {
	ID           string
	Email        string
	PasswordHash string
	Status       string
}

type RepositoryInterface interface {
	FindByEmail(ctx context.Context, email string) (*UserRecord, error)
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (*UserRecord, error) {
	query := `
		SELECT id, email, password_hash, status
		FROM users
		WHERE email = $1
	`

	var user UserRecord

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Status,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return &user, nil
}
