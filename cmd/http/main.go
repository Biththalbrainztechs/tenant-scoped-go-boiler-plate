package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	auth "github.com/BrainzTechs/venue_management_go_backend/internal/adapter/auth/jwt"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/config"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/sessionstore"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/storage/postgres"
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/storage/postgres/repository"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/service"
)

func main() {
	config, err := config.New()
	if err != nil {
		slog.Error("Error loading environment variables", "error", err)
		os.Exit(1)
	}

	slog.Info("Starting the application", "app", config.App.Name, "env", config.App.Env)

	// Init database
	ctx := context.Background()
	db, err := postgres.New(ctx, config.DB)
	if err != nil {
		slog.Error("Error initializing database connection", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("Successfully connected to the database", "db", config.DB.Connection)

	tokenService, err := auth.New(config.Token)
	if err != nil {
		slog.Error("Error initializing token service", "error", err)
		os.Exit(1)
	}
	sessionStore, err := sessionstore.New(config.Session)
	if err != nil {
		slog.Error("Error initializing token service", "error", err)
		os.Exit(1)
	}

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := http.NewUserHandler(userService)

	authService := service.NewAuthService(userRepo, tokenService)
	authHandler := http.NewAuthHandler(authService)

	tenantRepo := repository.NewTenantRepository(db)
	tenantService := service.NewTenantService(tenantRepo)
	tenantHandler := http.NewTenantHandler(tenantService)

	router, err := http.NewRouter(
		config,
		sessionStore,
		tokenService,
		*userHandler,
		*tenantHandler,
		*authHandler)
	if err != nil {
		slog.Error("Error initializing router", "error", err)
		os.Exit(1)
	}
	listenAddr := fmt.Sprintf("%s:%s", config.HTTP.URL, config.HTTP.Port)

	slog.Info("Starting the HTTP server", "listen_address", listenAddr)
	err = router.Serve(listenAddr)
	if err != nil {
		slog.Error("Error starting the HTTP server", "error", err)
		os.Exit(1)
	}

}
