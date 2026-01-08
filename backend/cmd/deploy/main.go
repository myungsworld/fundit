package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/myungsworld/fundit/internal/config"
	"github.com/myungsworld/fundit/internal/contracts"
)

type Addresses struct {
	CampaignFactory string `json:"CampaignFactory"`
}

type DeploymentInfo struct {
	FactoryAddress string    `json:"factoryAddress"`
	DeployedAt     time.Time `json:"deployedAt"`
	TxHash         string    `json:"txHash"`
	Deployer       string    `json:"deployer"`
	ChainID        int64     `json:"chainId"`
}

func main() {
	env := flag.String("env", "sepolia", "Environment: local, sepolia, mainnet")
	flag.Parse()

	log.Printf("Fundit Contract Deployer (env: %s)", *env)

	cfg, err := config.Load(*env)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	privateKeyHex := os.Getenv("PRIVATE_KEY")
	if privateKeyHex == "" {
		log.Fatal("PRIVATE_KEY environment variable is required")
	}

	log.Printf("Connecting to: %s", cfg.RPC.URL)

	client, err := ethclient.Dial(cfg.RPC.URL)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatalf("Failed to get chain ID: %v", err)
	}
	log.Printf("Chain ID: %s", chainID.String())

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Fatalf("Invalid private key: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatalf("Failed to create transactor: %v", err)
	}

	log.Printf("Deployer address: %s", auth.From.Hex())

	balance, err := client.BalanceAt(context.Background(), auth.From, nil)
	if err != nil {
		log.Fatalf("Failed to get balance: %v", err)
	}
	log.Printf("Deployer balance: %s wei", balance.String())

	log.Println("Deploying CampaignFactory...")

	address, tx, _, err := contracts.DeployCampaignFactory(auth, client)
	if err != nil {
		log.Fatalf("Failed to deploy: %v", err)
	}

	log.Printf("Transaction sent: %s", tx.Hash().Hex())
	log.Println("Waiting for confirmation...")

	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatalf("Failed to wait for mining: %v", err)
	}

	if receipt.Status == 0 {
		log.Fatal("Transaction failed")
	}

	log.Printf("CampaignFactory deployed at: %s", address.Hex())
	log.Printf("Gas used: %d", receipt.GasUsed)

	saveDeploymentInfo(*env, DeploymentInfo{
		FactoryAddress: address.Hex(),
		DeployedAt:     time.Now(),
		TxHash:         tx.Hash().Hex(),
		Deployer:       auth.From.Hex(),
		ChainID:        chainID.Int64(),
	})

	log.Println("Deployment complete!")
}

func saveDeploymentInfo(env string, info DeploymentInfo) {
	baseDir := filepath.Join("..", "..", "deployments", env)
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		log.Printf("Warning: Failed to create directory: %v", err)
		return
	}

	addresses := Addresses{
		CampaignFactory: info.FactoryAddress,
	}
	addressData, _ := json.MarshalIndent(addresses, "", "  ")
	addressFile := filepath.Join(baseDir, "addresses.json")
	if err := os.WriteFile(addressFile, addressData, 0644); err != nil {
		log.Printf("Warning: Failed to save addresses: %v", err)
	} else {
		log.Printf("Saved: %s", addressFile)
	}

	historyFile := filepath.Join(baseDir, "deploy-history.json")
	var history []DeploymentInfo

	if data, err := os.ReadFile(historyFile); err == nil {
		json.Unmarshal(data, &history)
	}

	history = append(history, info)
	historyData, _ := json.MarshalIndent(history, "", "  ")
	if err := os.WriteFile(historyFile, historyData, 0644); err != nil {
		log.Printf("Warning: Failed to save history: %v", err)
	} else {
		log.Printf("Saved: %s", historyFile)
	}

	fmt.Printf("\nAdd this to your config:\n")
	fmt.Printf("  FACTORY_ADDRESS=%s\n", info.FactoryAddress)
}
