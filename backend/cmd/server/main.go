package main

import (
	"log"

	"github.com/wc30/stream-gateway/internal/api"
	"github.com/wc30/stream-gateway/internal/config"
	"github.com/wc30/stream-gateway/internal/stream"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Printf("Warning: Failed to load config, using defaults: %v", err)
		cfg = config.DefaultConfig()
	}

	manager := stream.NewManager(cfg)
	if err := manager.Init(); err != nil {
		log.Fatalf("Failed to init stream manager: %v", err)
	}

	server := api.NewServer(cfg, manager)
	log.Printf("Server starting on :%d", cfg.Server.Port)
	if err := server.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
