package order

import (
	"context"
	"fmt"
	"strings"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/product"
)

type Service struct {
	repository        RepositoryInterface
	productRepository product.RepositoryInterface
}

func NewService(
	repository RepositoryInterface,
	productRepository product.RepositoryInterface,
) *Service {
	return &Service{
		repository:        repository,
		productRepository: productRepository,
	}
}

func (s *Service) Create(
	ctx context.Context,
	request CreateOrderRequest,
	customerID string,
) (*Order, error) {
	request.TenantID = strings.TrimSpace(request.TenantID)
	customerID = strings.TrimSpace(customerID)

	if request.TenantID == "" {
		return nil, fmt.Errorf("tenantId is required")
	}

	if customerID == "" {
		return nil, fmt.Errorf("customer authentication required")
	}

	if len(request.Items) == 0 {
		return nil, fmt.Errorf("at least one order item is required")
	}

	items := make([]OrderItem, 0, len(request.Items))
	var totalAmount float64

	for _, requestItem := range request.Items {
		productID := strings.TrimSpace(requestItem.ProductID)

		if productID == "" {
			return nil, fmt.Errorf("productId is required")
		}

		if requestItem.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be greater than zero")
		}

		foundProduct, err := s.productRepository.FindByID(
			ctx,
			productID,
		)
		if err != nil {
			return nil, fmt.Errorf("product not found")
		}

		if foundProduct.TenantID != request.TenantID {
			return nil, fmt.Errorf("product does not belong to this tenant")
		}

		if foundProduct.Status != "active" {
			return nil, fmt.Errorf("product is not available")
		}

		subtotal := foundProduct.Price * float64(requestItem.Quantity)

		items = append(items, OrderItem{
			ProductID: productID,
			Quantity:  requestItem.Quantity,
			UnitPrice: foundProduct.Price,
			Subtotal:  subtotal,
		})

		totalAmount += subtotal
	}

	return s.repository.Create(
		ctx,
		request.TenantID,
		customerID,
		items,
		totalAmount,
	)
}

func (s *Service) FindByCustomerID(
	ctx context.Context,
	customerID string,
) ([]Order, error) {
	customerID = strings.TrimSpace(customerID)

	if customerID == "" {
		return nil, fmt.Errorf("customer authentication required")
	}

	return s.repository.FindByCustomerID(ctx, customerID)
}

func (s *Service) FindByTenantID(
	ctx context.Context,
	tenantID string,
) ([]Order, error) {
	tenantID = strings.TrimSpace(tenantID)

	if tenantID == "" {
		return nil, fmt.Errorf("tenantId is required")
	}

	return s.repository.FindByTenantID(ctx, tenantID)
}
