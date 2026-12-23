package main

import (
	"fmt"
	"go-project-management/internal/config"
	httpserver "go-project-management/internal/platform/http"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	router := httpserver.NewRouter()

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("listening on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
