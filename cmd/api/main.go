package main

import (
	"context"
	"errors"
	"fmt"
	"go-project-management/internal/config"
	"go-project-management/internal/platform/database"
	httpserver "go-project-management/internal/platform/http"
	projectRepoPkg "go-project-management/internal/project/repository"
	taskRepoPkg "go-project-management/internal/task/repository"
	"go-project-management/internal/user/repository"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	userRepo := repository.NewPostgresRepository(pool)
	projectRepo := projectRepoPkg.NewProjectRepository(pool)
	taskRepo := taskRepoPkg.NewTaskRepository(pool)

	router := httpserver.NewRouter(userRepo, projectRepo, taskRepo, pool, cfg.JWTSecret)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("listening on %s", addr)

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait here until SIGINT or SIGTERM arrives
	<-sigCtx.Done()
	log.Println("shutting down gracefully...")

	// Give in-flight requests up to 10s to finish before closing the DB pool
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("forced shutdown: %v", err)
	}
	// defer pool.Close() runs right after this when main() returns
}
