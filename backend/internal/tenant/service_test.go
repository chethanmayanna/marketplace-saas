package tenant

import (
	"context"
	"testing"
	"time"
)

type mockRepository struct {
	createdName string
	createdSlug string
}

func (m *mockRepository) Create(
	ctx context.Context,
	name string,
	slug string,
) (*Tenant, error) {
	m.createdName = name
	m.createdSlug = slug

	return &Tenant{
		ID:        "test-id",
		Name:      name,
		Slug:      slug,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func TestCreateTenant(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	tenant, err := service.Create(context.Background(), CreateTenantRequest{
		Name: "  Test Marketplace  ",
		Slug: "  TEST-MARKETPLACE  ",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if tenant.Name != "Test Marketplace" {
		t.Errorf("expected name %q, got %q", "Test Marketplace", tenant.Name)
	}

	if tenant.Slug != "test-marketplace" {
		t.Errorf("expected slug %q, got %q", "test-marketplace", tenant.Slug)
	}

	if repository.createdName != "Test Marketplace" {
		t.Errorf("repository received unexpected name: %q", repository.createdName)
	}

	if repository.createdSlug != "test-marketplace" {
		t.Errorf("repository received unexpected slug: %q", repository.createdSlug)
	}
}

func TestCreateTenantRequiresName(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(context.Background(), CreateTenantRequest{
		Name: "",
		Slug: "test-marketplace",
	})

	if err == nil {
		t.Fatal("expected an error when tenant name is empty")
	}

	if err.Error() != "tenant name is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateTenantRequiresSlug(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(context.Background(), CreateTenantRequest{
		Name: "Test Marketplace",
		Slug: "",
	})

	if err == nil {
		t.Fatal("expected an error when tenant slug is empty")
	}

	if err.Error() != "tenant slug is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}
