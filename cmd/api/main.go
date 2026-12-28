package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"alquilerbackend/internal/auth"
	"alquilerbackend/internal/config"
	"alquilerbackend/internal/database"
	"alquilerbackend/internal/migrations"
	"alquilerbackend/internal/server"
)

// @title AlquilerPeru API
// @version 1.0
// @description API de autenticación y perfil para AlquilerPeru.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Bearer {token}
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.Open(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("database handle: %v", err)
	}
	defer sqlDB.Close()

	if err := migrations.Run(cfg.DatabaseURL, cfg.MigrationsPath); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	if err := auth.EnsureAdmin(context.Background(), db, cfg); err != nil {
		log.Fatalf("admin bootstrap: %v", err)
	}

	router, err := server.NewRouter(cfg, db)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	baseURL := "http://localhost:" + cfg.Port
	errCh := make(chan error, 1)
	go func() {
		log.Printf("API: %s", baseURL)
		log.Printf("Health: %s/health", baseURL)
		log.Printf("Swagger: %s/swagger/index.html", baseURL)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		log.Fatalf("server: %v", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown: %v", err)
		}
	}
}
