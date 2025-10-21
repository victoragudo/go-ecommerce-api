package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/victoragudo/go-ecommerce-api/app/catalog"
	"github.com/victoragudo/go-ecommerce-api/app/categories"
	"github.com/victoragudo/go-ecommerce-api/app/database"
	"github.com/victoragudo/go-ecommerce-api/app/health"
	"github.com/victoragudo/go-ecommerce-api/models"
	"github.com/victoragudo/go-ecommerce-api/pkg/logger"
	"github.com/victoragudo/go-ecommerce-api/pkg/middleware"
)

func main() {
	logger.Init()

	if err := godotenv.Load(".env"); err != nil {
		slog.Error("Error loading .env file", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, closeFunc := database.New(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
	defer closeFunc()

	prodRepo := models.NewProductsRepository(db)
	cat := catalog.NewCatalogHandler(prodRepo)

	catRepo := models.NewCategoriesRepository(db)
	catHandler := categories.NewCategoriesHandler(catRepo)

	healthHandler := health.NewHealthHandler(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler.HandleHealth)
	mux.HandleFunc("GET /ready", healthHandler.HandleReady)
	mux.HandleFunc("GET /catalog", cat.HandleGet)
	mux.HandleFunc("GET /catalog/{code}", cat.HandleGetByCode)
	mux.HandleFunc("GET /categories", catHandler.HandleGet)
	mux.HandleFunc("POST /categories", catHandler.HandlePost)

	handler := middleware.Recovery(mux)
	handler = middleware.RequestID(handler)
	handler = middleware.Logging(handler)
	handler = middleware.Timeout(30 * time.Second)(handler)

	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: handler,
	}

	fmt.Println("\nAvailable endpoints:")
	fmt.Println("  GET  /health          - Health check endpoint")
	fmt.Println("  GET  /ready           - Readiness check endpoint")
	fmt.Println("  GET  /catalog         - Get all products")
	fmt.Println("  GET  /catalog/{code}  - Get product by code")
	fmt.Println("  GET  /categories      - Get all categories")
	fmt.Println("  POST /categories      - Create new category")
	fmt.Println()

	go func() {
		slog.Info("Starting server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}

		slog.Info("Server stopped gracefully")
	}()

	<-ctx.Done()
	slog.Info("Shutting down server...")
	err := srv.Shutdown(ctx)
	if err != nil {
		slog.Error("Server shutdown failed", "error", err)
		os.Exit(1)
	}
	stop()
}
