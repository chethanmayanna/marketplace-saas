package membership

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

var ErrNotAuthorized = errors.New("not authorized to manage this tenant")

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
	request CreateMembershipRequest,
	requestingUserID string,
) (*Membership, error) {
	request.TenantID = strings.TrimSpace(request.TenantID)
	request.UserID = strings.TrimSpace(request.UserID)
	request.Role = strings.ToLower(strings.TrimSpace(request.Role))
	requestingUserID = strings.TrimSpace(requestingUserID)

	if request.TenantID == "" {
		return nil, fmt.Errorf("tenantId is required")
	}

	if request.UserID == "" {
		return nil, fmt.Errorf("userId is required")
	}

	if requestingUserID == "" {
		return nil, ErrNotAuthorized
	}

	if request.Role == "" {
		request.Role = RoleMember
	}

	switch request.Role {
	case RoleOwner, RoleAdmin, RoleMember:
		// Valid role.
	default:
		return nil, fmt.Errorf("invalid role")
	}

	requestingMembership, err := s.repository.FindByTenantAndUser(
		ctx,
		request.TenantID,
		requestingUserID,
	)
	if err != nil {
		return nil, ErrNotAuthorized
	}

	if requestingMembership.Status != "active" {
		return nil, ErrNotAuthorized
	}

	if requestingMembership.Role != RoleOwner {
		return nil, ErrNotAuthorized
	}

	return s.repository.Create(
		ctx,
		request.TenantID,
		request.UserID,
		request.Role,
	)
}

func (s *Service) CanAccessTenant(
	ctx context.Context,
	tenantID string,
	userID string,
) bool {
	tenantID = strings.TrimSpace(tenantID)
	userID = strings.TrimSpace(userID)

	if tenantID == "" || userID == "" {
		return false
	}

	membership, err := s.repository.FindByTenantAndUser(
		ctx,
		tenantID,
		userID,
	)
	if err != nil {
		return false
	}

	return membership.Status == "active"
}
