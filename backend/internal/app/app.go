package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ocuris/flux"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/config"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/database"
	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/pkg/middleware"

	// Auth Module
	authDelivery "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/delivery/https"
	authRepo "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/repository"
	authUsecase "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/auth/usecase"

	// Health Module
	healthDelivery "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health/delivery/https"
	healthRepo "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health/repository"
	healthUsecase "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/health/usecase"

	// Projects Module
	projectDelivery "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects/delivery/https"
	projectRepo "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects/repository"
	projectUsecase "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/projects/usecase"

	// Tasks Module
	taskDelivery "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks/delivery/https"
	taskRepo "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks/repository"
	taskUsecase "github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/modules/tasks/usecase"
)

func Init() {
	cfg, err := config.MustLoad()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	pgClient := database.NewPostgressClient(cfg)
	db, err := pgClient.InitClient(context.Background())
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	// Auto-migrations can still be triggered here or inside InitClient
	database.RunMigrations(cfg)
	database.RunSeeders(db, cfg)

	app := flux.New(flux.Config{
		Title:       "TaskFlow API",
		Version:     "1.0.0",
		Description: "TaskFlow is a simple task management API built with Go and Flux.",
		Debug:       true,
	})

	app.Use(flux.Recover())
	app.Use(flux.RequestID())
	app.Use(flux.SecurityHeaders())
	app.Use(flux.Logger())
	app.Use(flux.CORS(flux.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	// Health Module
	hRepo := healthRepo.NewHealthRepository()
	hUsecase := healthUsecase.NewHealthUsecase(hRepo)
	healthDelivery.NewHandler(app, hUsecase)

	// Auth Module
	aRepo := authRepo.NewAuthRepository(db)
	aUsecase := authUsecase.NewAuthUsecase(aRepo, cfg)
	authDelivery.NewHandler(app, aUsecase)

	// Auth Middleware for protected routes
	authMid := middleware.AuthMiddleware(aUsecase)

	// Tasks Module (needed by Projects)
	tRepo := taskRepo.NewTaskRepository(db)

	// Projects Module
	pRepo := projectRepo.NewProjectRepository(db)
	pUsecase := projectUsecase.NewProjectUsecase(pRepo, tRepo)
	projectDelivery.NewHandler(app, pUsecase, authMid)

	// Tasks Module
	tUsecase := taskUsecase.NewTaskUsecase(tRepo, pRepo)
	taskDelivery.NewHandler(app, tUsecase, authMid)

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		port := cfg.GetPort()
		slog.Info("Starting server", "port", port)
		if err := app.Start(fmt.Sprintf(":%d", port)); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	<-quit
	slog.Info("Shutting down...")

	// Create a deadline to wait for
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Stop(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	// Then close the Database (once requests are finished)
	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.Close()
	}
	slog.Info("Cleanup complete.")
}
