package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/myungsworld/fundit/internal/blockchain"
	"github.com/myungsworld/fundit/internal/config"
	"github.com/myungsworld/fundit/internal/handlers"
	"github.com/myungsworld/fundit/internal/services"
)

func main() {
	env := flag.String("env", "local", "Environment: local, sepolia, mainnet")
	flag.Parse()

	log.Printf("Starting Fundit API server (env: %s)", *env)

	cfg, err := config.Load(*env)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Connecting to blockchain: %s (chainId: %d)", cfg.RPC.URL, cfg.RPC.ChainID)

	client, err := blockchain.NewClient(cfg.RPC.URL)
	if err != nil {
		log.Fatalf("Failed to connect to blockchain: %v", err)
	}
	defer client.Close()

	log.Printf("Connected to blockchain (chainId: %s)", client.ChainID.String())

	campaignService, err := services.NewCampaignService(client, cfg.Contracts.FactoryAddress)
	if err != nil {
		log.Fatalf("Failed to create campaign service: %v", err)
	}

	if cfg.Contracts.FactoryAddress != "" {
		log.Printf("Factory address: %s", cfg.Contracts.FactoryAddress)
	} else {
		log.Println("Warning: Factory address not configured")
	}

	router := handlers.NewRouter(campaignService, cfg)

	go func() {
		log.Printf("Server listening on port %s", cfg.Server.Port)
		if err := router.Start(cfg.Server.Port); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
