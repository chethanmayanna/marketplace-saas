package product

import "context"

type RepositoryInterface interface {
	Create(
		ctx context.Context,
		tenantID string,
		createdBy string,
		name string,
		description string,
		price float64,
	) (*Product, error)

	FindByTenantID(
		ctx context.Context,
		tenantID string,
	) ([]Product, error)

	FindByID(
		ctx context.Context,
		id string,
	) (*Product, error)

	Update(
		ctx context.Context,
		id string,
		name string,
		description string,
		price float64,
		status string,
	) (*Product, error)

	FindActiveByTenantID(
		ctx context.Context,
		tenantID string,
	) ([]Product, error)
}
