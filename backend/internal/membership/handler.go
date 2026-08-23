package membership

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/middleware"
	"github.com/jackc/pgx/v5/pgconn"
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
	var request CreateMembershipRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	requestingUserID, ok := middleware.UserID(r.Context())
	if !ok || requestingUserID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	membership, err := h.service.Create(
		r.Context(),
		request,
		requestingUserID,
	)
	if err != nil {
		if errors.Is(err, ErrNotAuthorized) {
			http.Error(
				w,
				"not authorized to manage this tenant",
				http.StatusForbidden,
			)
			return
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				http.Error(w, "membership already exists", http.StatusConflict)
				return

			case "23503":
				http.Error(w, "tenant or user does not exist", http.StatusBadRequest)
				return

			case "22P02":
				http.Error(w, "invalid tenantId or userId", http.StatusBadRequest)
				return
			}
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(membership); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
