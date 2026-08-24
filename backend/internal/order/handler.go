package order

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	customerID, ok := middleware.UserID(r.Context())
	if !ok || customerID == "" {
		http.Error(w, "customer authentication required", http.StatusUnauthorized)
		return
	}

	createdOrder, err := h.service.Create(
		r.Context(),
		request,
		customerID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(createdOrder)
}

func (h *Handler) Find(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(
		r.URL.Query().Get("tenantId"),
	)

	w.Header().Set("Content-Type", "application/json")

	// No tenantId means: return the logged-in customer's own orders.
	if tenantID == "" {
		customerID, ok := middleware.UserID(r.Context())
		if !ok || customerID == "" {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		orders, err := h.service.FindByCustomerID(
			r.Context(),
			customerID,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		_ = json.NewEncoder(w).Encode(orders)
		return
	}

	orders, err := h.service.FindByTenantID(
		r.Context(),
		tenantID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_ = json.NewEncoder(w).Encode(orders)
}
