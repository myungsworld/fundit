#!/bin/bash
set -e

ENV=${1:-sepolia}

echo "=== Fundit Deploy Script ==="
echo "Environment: $ENV"
echo ""

# Load environment variables
if [ -f ".env.$ENV" ]; then
    export $(cat ".env.$ENV" | grep -v '^#' | xargs)
fi

# Check required variables
if [ -z "$PRIVATE_KEY" ]; then
    echo "Error: PRIVATE_KEY is required"
    echo "Set it in .env.$ENV or as environment variable"
    exit 1
fi

# Compile contracts
echo "[1/3] Compiling contracts..."
./scripts/compile.sh

# Deploy contracts
echo "[2/3] Deploying CampaignFactory..."
cd backend
go run ./cmd/deploy -env=$ENV
cd ..

# Sync ABI to frontend
echo "[3/3] Syncing ABI to frontend..."
./scripts/sync-abi.sh

echo ""
echo "=== Deployment Complete ==="
echo "Check deployments/$ENV/addresses.json for contract addresses"
