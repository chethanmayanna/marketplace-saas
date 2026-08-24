package product

import (
	"context"
	"fmt"
	"testing"
)

type mockRepository struct {
	product  *Product
	products []Product
}

func (m *mockRepository) Create(
	ctx context.Context,
	tenantID string,
	createdBy string,
	name string,
	description string,
	price float64,
) (*Product, error) {
	m.product = &Product{
		ID:          "product-123",
		TenantID:    tenantID,
		CreatedBy:   createdBy,
		Name:        name,
		Description: description,
		Price:       price,
		Status:      "active",
	}

	return m.product, nil
}

func (m *mockRepository) FindByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Product, error) {
	return m.products, nil
}

func TestCreateProduct(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	product, err := service.Create(
		context.Background(),
		CreateProductRequest{
			TenantID:    "tenant-123",
			Name:        "Test Product",
			Description: "A test product",
			Price:       99.99,
		},
		"user-123",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if product.TenantID != "tenant-123" {
		t.Errorf("expected tenant ID tenant-123, got %q", product.TenantID)
	}

	if product.CreatedBy != "user-123" {
		t.Errorf("expected created by user-123, got %q", product.CreatedBy)
	}

	if product.Name != "Test Product" {
		t.Errorf("expected name Test Product, got %q", product.Name)
	}

	if product.Price != 99.99 {
		t.Errorf("expected price 99.99, got %v", product.Price)
	}
}

func (m *mockRepository) FindByID(
	ctx context.Context,
	id string,
) (*Product, error) {
	if m.product == nil || m.product.ID != id {
		return nil, fmt.Errorf("product not found")
	}

	return m.product, nil
}

func (m *mockRepository) Update(
	ctx context.Context,
	id string,
	name string,
	description string,
	price float64,
	status string,
) (*Product, error) {
	if m.product == nil || m.product.ID != id {
		return nil, fmt.Errorf("product not found")
	}

	m.product.Name = name
	m.product.Description = description
	m.product.Price = price
	m.product.Status = status

	return m.product, nil
}

func TestCreateProductRequiresTenantID(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateProductRequest{
			Name:  "Test Product",
			Price: 99.99,
		},
		"user-123",
	)

	if err == nil {
		t.Fatal("expected error when tenant ID is missing")
	}
}

func TestCreateProductRequiresCreatedBy(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateProductRequest{
			TenantID: "tenant-123",
			Name:     "Test Product",
			Price:    99.99,
		},
		"",
	)

	if err == nil {
		t.Fatal("expected error when createdBy is missing")
	}
}

func TestCreateProductRequiresName(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateProductRequest{
			TenantID: "tenant-123",
			Price:    99.99,
		},
		"user-123",
	)

	if err == nil {
		t.Fatal("expected error when name is missing")
	}
}

func TestCreateProductRejectsNegativePrice(t *testing.T) {
	repository := &mockRepository{}
	service := NewService(repository)

	_, err := service.Create(
		context.Background(),
		CreateProductRequest{
			TenantID: "tenant-123",
			Name:     "Test Product",
			Price:    -1,
		},
		"user-123",
	)

	if err == nil {
		t.Fatal("expected error for negative price")
	}
}

func (m *mockRepository) FindActiveByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Product, error) {
	return []Product{
		{
			ID:       "product-123",
			TenantID: tenantID,
			Name:     "Test Product",
			Price:    99.99,
			Status:   "active",
		},
	}, nil
}
