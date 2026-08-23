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
}
