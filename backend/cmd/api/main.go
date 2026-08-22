package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/chethanmayanna/marketplace-saas/backend/internal/config"
	"github.com/chethanmayanna/marketplace-saas/backend/internal/repository"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","service":"marketplace-backend"}`))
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

	http.HandleFunc("/health", healthHandler)

	log.Println("Marketplace SaaS backend starting on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
