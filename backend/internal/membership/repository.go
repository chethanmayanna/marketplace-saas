package membership

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryInterface interface {
	Create(
		ctx context.Context,
		tenantID string,
		userID string,
		role string,
	) (*Membership, error)

	FindByTenantAndUser(
		ctx context.Context,
		tenantID string,
		userID string,
	) (*Membership, error)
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
	userID string,
	role string,
) (*Membership, error) {
	query := `
		INSERT INTO tenant_memberships (
			tenant_id,
			user_id,
			role
		)
		VALUES ($1, $2, $3)
		RETURNING id, tenant_id, user_id, role, status, created_at, updated_at
	`

	var membership Membership

	err := r.db.QueryRow(
		ctx,
		query,
		tenantID,
		userID,
		role,
	).Scan(
		&membership.ID,
		&membership.TenantID,
		&membership.UserID,
		&membership.Role,
		&membership.Status,
		&membership.CreatedAt,
		&membership.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create membership: %w", err)
	}

	return &membership, nil
}

func (r *Repository) FindByTenantAndUser(
	ctx context.Context,
	tenantID string,
	userID string,
) (*Membership, error) {
	query := `
		SELECT
			id,
			tenant_id,
			user_id,
			role,
			status,
			created_at,
			updated_at
		FROM tenant_memberships
		WHERE tenant_id = $1
		  AND user_id = $2
	`

	var membership Membership

	err := r.db.QueryRow(
		ctx,
		query,
		tenantID,
		userID,
	).Scan(
		&membership.ID,
		&membership.TenantID,
		&membership.UserID,
		&membership.Role,
		&membership.Status,
		&membership.CreatedAt,
		&membership.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("find membership: %w", err)
	}

	return &membership, nil
}
