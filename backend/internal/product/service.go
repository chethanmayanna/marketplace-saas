package product

import (
	"context"
	"fmt"
	"strings"
)

type Service struct {
	repository RepositoryInterface
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Create(
	ctx context.Context,
	request CreateProductRequest,
	createdBy string,
) (*Product, error) {
	request.TenantID = strings.TrimSpace(request.TenantID)
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	createdBy = strings.TrimSpace(createdBy)

	if request.TenantID == "" {
		return nil, fmt.Errorf("tenantId is required")
	}

	if createdBy == "" {
		return nil, fmt.Errorf("createdBy is required")
	}

	if request.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	if request.Price < 0 {
		return nil, fmt.Errorf("price cannot be negative")
	}

	return s.repository.Create(
		ctx,
		request.TenantID,
		createdBy,
		request.Name,
		request.Description,
		request.Price,
	)
}

func (s *Service) FindByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Product, error) {
	tenantID = strings.TrimSpace(tenantID)

	if tenantID == "" {
		return nil, fmt.Errorf("tenantId is required")
	}

	return s.repository.FindByTenantID(ctx, tenantID)
}

func (s *Service) Update(
	ctx context.Context,
	productID string,
	request UpdateProductRequest,
) (*Product, error) {
	productID = strings.TrimSpace(productID)
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	request.Status = strings.ToLower(strings.TrimSpace(request.Status))

	if productID == "" {
		return nil, fmt.Errorf("productId is required")
	}

	if request.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	if request.Price < 0 {
		return nil, fmt.Errorf("price cannot be negative")
	}

	if request.Status == "" {
		request.Status = "active"
	}

	switch request.Status {
	case "active", "inactive":
		// valid
	default:
		return nil, fmt.Errorf("invalid status")
	}

	return s.repository.Update(
		ctx,
		productID,
		request.Name,
		request.Description,
		request.Price,
		request.Status,
	)
}

func (s *Service) FindByID(
	ctx context.Context,
	productID string,
) (*Product, error) {
	productID = strings.TrimSpace(productID)

	if productID == "" {
		return nil, fmt.Errorf("productId is required")
	}

	return s.repository.FindByID(ctx, productID)
}

func (s *Service) FindActiveByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Product, error) {
	tenantID = strings.TrimSpace(tenantID)

	if tenantID == "" {
		return nil, fmt.Errorf("tenantId is required")
	}

	return s.repository.FindActiveByTenantID(
		ctx,
		tenantID,
	)
}
