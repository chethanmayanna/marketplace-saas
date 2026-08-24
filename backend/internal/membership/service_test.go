package membership

import (
	"context"
	"testing"
)

type mockRepository struct {
	createdRequest CreateMembershipRequest
	requestingRole string
}

func (m *mockRepository) Create(
	ctx context.Context,
	tenantID string,
	userID string,
	role string,
) (*Membership, error) {
	m.createdRequest = CreateMembershipRequest{
		TenantID: tenantID,
		UserID:   userID,
		Role:     role,
	}

	return &Membership{
		ID:       "membership-123",
		TenantID: tenantID,
		UserID:   userID,
		Role:     role,
		Status:   "active",
	}, nil
}

func (m *mockRepository) FindByTenantAndUser(
	ctx context.Context,
	tenantID string,
	userID string,
) (*Membership, error) {
	role := m.requestingRole

	if role == "" {
		role = RoleOwner
	}

	return &Membership{
		ID:       "requesting-membership-123",
		TenantID: tenantID,
		UserID:   userID,
		Role:     role,
		Status:   "active",
	}, nil
}

func TestCreateMembership(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	membership, err := service.Create(
		context.Background(),
		CreateMembershipRequest{
			TenantID: "tenant-123",
			UserID:   "user-123",
			Role:     RoleAdmin,
		},
		"requesting-user-id",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if membership.TenantID != "tenant-123" {
		t.Errorf("expected tenant ID tenant-123, got %q", membership.TenantID)
	}

	if membership.UserID != "user-123" {
		t.Errorf("expected user ID user-123, got %q", membership.UserID)
	}

	if membership.Role != RoleAdmin {
		t.Errorf("expected role %q, got %q", RoleAdmin, membership.Role)
	}
}

func TestCreateMembershipDefaultsToMember(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	membership, err := service.Create(
		context.Background(),
		CreateMembershipRequest{
			TenantID: "tenant-123",
			UserID:   "user-123",
		},
		"requesting-user-id",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if membership.Role != RoleMember {
		t.Errorf("expected role %q, got %q", RoleMember, membership.Role)
	}
}

func TestCreateMembershipRejectsInvalidRole(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateMembershipRequest{
			TenantID: "tenant-123",
			UserID:   "user-123",
			Role:     "superuser",
		},
		"requesting-user-id",
	)

	if err == nil {
		t.Fatal("expected error for invalid role")
	}
}

func TestCreateMembershipRequiresTenantID(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateMembershipRequest{
			UserID: "user-123",
			Role:   RoleMember,
		},
		"requesting-user-id",
	)

	if err == nil {
		t.Fatal("expected error when tenant ID is missing")
	}
}

func TestCreateMembershipRequiresUserID(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateMembershipRequest{
			TenantID: "tenant-123",
			Role:     RoleMember,
		},
		"requesting-user-id",
	)

	if err == nil {
		t.Fatal("expected error when user ID is missing")
	}
}

func TestCreateMembershipRejectsNonOwner(t *testing.T) {
	repository := &mockRepository{
		requestingRole: RoleMember,
	}

	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateMembershipRequest{
			TenantID: "tenant-123",
			UserID:   "user-456",
			Role:     RoleMember,
		},
		"requesting-user-id",
	)

	if err != ErrNotAuthorized {
		t.Fatalf("expected ErrNotAuthorized, got %v", err)
	}
}
