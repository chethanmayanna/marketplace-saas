package product

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/membership"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/middleware"
)

type Handler struct {
	service           *Service
	membershipService *membership.Service
}

func NewHandler(
	service *Service,
	membershipService *membership.Service,
) *Handler {
	return &Handler{
		service:           service,
		membershipService: membershipService,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request CreateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.UserID(r.Context())
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.membershipService.CanAccessTenant(
		r.Context(),
		request.TenantID,
		userID,
	) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	product, err := h.service.Create(
		r.Context(),
		request,
		userID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(product); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *Handler) FindByTenantID(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenantId"))

	if tenantID == "" {
		http.Error(w, "tenantId is required", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.UserID(r.Context())
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.membershipService.CanAccessTenant(
		r.Context(),
		tenantID,
		userID,
	) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	products, err := h.service.FindByTenantID(
		r.Context(),
		tenantID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(products); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	productID := strings.TrimPrefix(r.URL.Path, "/api/v1/products/")
	productID = strings.TrimSpace(productID)

	if productID == "" {
		http.Error(w, "productId is required", http.StatusBadRequest)
		return
	}

	var request UpdateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.UserID(r.Context())
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	product, err := h.service.FindByID(
		r.Context(),
		productID,
	)
	if err != nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	if !h.membershipService.CanAccessTenant(
		r.Context(),
		product.TenantID,
		userID,
	) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	updatedProduct, err := h.service.Update(
		r.Context(),
		productID,
		request,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(updatedProduct); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *Handler) FindActiveByTenantID(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenantId"))

	if tenantID == "" {
		http.Error(w, "tenantId is required", http.StatusBadRequest)
		return
	}

	products, err := h.service.FindActiveByTenantID(
		r.Context(),
		tenantID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(products); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
