package main

import (
	"context"
	"fmt"
	"go-project-management/internal/config"
	"go-project-management/internal/platform/database"
	httpserver "go-project-management/internal/platform/http"
	"go-project-management/internal/user/repository"
	"log"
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

	router := httpserver.NewRouter(userRepo)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("listening on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
