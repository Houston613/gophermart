// Package main is the entry point for the Gophermart loyalty system server.
package main

import (
	"context"
	"gophermart/internal/accrual"
	"gophermart/internal/config"
	"gophermart/internal/handlers"
	"gophermart/internal/repository"
	"gophermart/internal/service"
	"gophermart/internal/worker"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	config := app.LoadConfig()

	repo, err := repository.NewPostgresRepository(config.DatabaseURI)
	if err != nil {
		log.Fatalf("failed to initialize repository: %v", err)
	}
	defer repo.Close()

	if err := repo.RunMigrations("internal/repository/migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "secret-key"
	}

	svc := service.NewService(repo, jwtSecret)
	h := handlers.NewHandler(svc)
	accrualClient := accrual.NewClient(config.AccrualSystemAddress)
	w := worker.NewWorker(repo, accrualClient)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := w.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("worker failed: %v", err)
		}
	}()

	e := echo.New()
	e.Use(echoMiddleware.RequestLogger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.GzipWithConfig(echoMiddleware.GzipConfig{
		Level: 5,
	}))

	h.RegisterRoutes(e)

	server := &http.Server{
		Addr:    config.RunAddress,
		Handler: e,
	}

	go func() {
		log.Printf("server starting on %s", config.RunAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("server stopping...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
