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
