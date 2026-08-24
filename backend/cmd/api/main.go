package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/auth"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/config"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/customer"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/membership"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/middleware"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/order"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/product"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/repository"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/tenant"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/user"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write([]byte(`{"status":"ok","service":"marketplace-backend"}`))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := repository.NewDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer db.Close()

	log.Println("Connected to PostgreSQL successfully")

	tenantRepository := tenant.NewRepository(db.Pool)
	tenantService := tenant.NewService(tenantRepository)
	tenantHandler := tenant.NewHandler(tenantService)

	userRepository := user.NewRepository(db.Pool)
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	customerRepository := customer.NewRepository(db.Pool)
	customerService := customer.NewService(
		customerRepository,
		cfg.JWTSecret,
	)
	customerHandler := customer.NewHandler(customerService)

	membershipRepository := membership.NewRepository(db.Pool)
	membershipService := membership.NewService(membershipRepository)
	membershipHandler := membership.NewHandler(membershipService)

	authRepository := auth.NewRepository(db.Pool)
	authService := auth.NewService(authRepository, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)

	productRepository := product.NewPostgresRepository(db.Pool)
	productService := product.NewService(productRepository)
	productHandler := product.NewHandler(
		productService,
		membershipService,
	)

	orderRepository := order.NewRepository(db.Pool)
	orderService := order.NewService(
		orderRepository,
		productRepository,
	)
	orderHandler := order.NewHandler(orderService)

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/v1/tenants", tenantHandler.Create)
	http.HandleFunc("/api/v1/users", userHandler.Create)
	http.HandleFunc("/api/v1/auth/login", authHandler.Login)
	http.HandleFunc("/api/v1/customers/login", customerHandler.Login)

	http.Handle(
		"/api/v1/memberships",
		middleware.Auth(cfg.JWTSecret)(
			http.HandlerFunc(membershipHandler.Create),
		),
	)
	http.Handle(
		"/api/v1/orders",
		middleware.Auth(cfg.JWTSecret)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodPost:
					orderHandler.Create(w, r)

				case http.MethodGet:
					orderHandler.Find(w, r)

				default:
					w.Header().Set("Allow", "GET, POST")
					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
				}
			}),
		),
	)

	http.HandleFunc(
		"/api/v1/catalog/products",
		productHandler.FindActiveByTenantID,
	)

	http.HandleFunc("/api/v1/customers/register", customerHandler.Register)

	http.Handle(
		"/api/v1/products",
		middleware.Auth(cfg.JWTSecret)(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodPost:
					productHandler.Create(w, r)
				case http.MethodGet:
					productHandler.FindByTenantID(w, r)
				default:
					w.Header().Set("Allow", "GET, POST")
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				}
			}),
		),
	)

	http.Handle(
		"/api/v1/products/",
		middleware.Auth(cfg.JWTSecret)(
			http.HandlerFunc(productHandler.Update),
		),
	)

	log.Println("Marketplace SaaS backend starting on :8080")

	handler := corsMiddleware(http.DefaultServeMux)

	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
