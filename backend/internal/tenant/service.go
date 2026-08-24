package tenant

import (
	"context"
	"fmt"
	"strings"
)

type RepositoryInterface interface {
	Create(ctx context.Context, name string, slug string) (*Tenant, error)
}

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
	request CreateTenantRequest,
) (*Tenant, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Slug = strings.TrimSpace(strings.ToLower(request.Slug))

	if request.Name == "" {
		return nil, fmt.Errorf("tenant name is required")
	}

	if request.Slug == "" {
		return nil, fmt.Errorf("tenant slug is required")
	}

	return s.repository.Create(
		ctx,
		request.Name,
		request.Slug,
	)
}
