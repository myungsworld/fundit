.PHONY: all build compile deploy-local deploy-sepolia deploy-mainnet dev test clean help

# Default target
all: compile build

# Show help
help:
	@echo "Fundit - Blockchain Crowdfunding Platform"
	@echo ""
	@echo "Usage:"
	@echo "  make compile        - Compile Solidity contracts"
	@echo "  make build          - Build Go backend"
	@echo "  make dev            - Start local development environment"
	@echo "  make deploy-local   - Deploy contracts to local node"
	@echo "  make deploy-sepolia - Deploy contracts to Sepolia testnet"
	@echo "  make deploy-mainnet - Deploy contracts to Mainnet"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Clean build artifacts"

# Compile Solidity contracts
compile:
	@echo "Compiling contracts..."
	./scripts/compile.sh

# Build Go backend
build:
	@echo "Building backend..."
	cd backend && go build -o bin/api ./cmd/api
	cd backend && go build -o bin/deploy ./cmd/deploy

# Local development with Docker
dev:
	docker compose up -d

dev-down:
	docker compose down

dev-logs:
	docker compose logs -f

# Deploy contracts
deploy-local: compile
	cd backend && go run ./cmd/deploy -env=local

deploy-sepolia: compile
	./scripts/deploy.sh sepolia

deploy-mainnet: compile
	./scripts/deploy.sh mainnet

# Run tests
test:
	cd backend && go test ./...

# Frontend development
frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

# Sync ABI files
sync-abi:
	./scripts/sync-abi.sh

# Clean build artifacts
clean:
	rm -rf build/
	rm -rf backend/bin/
	rm -rf frontend/.next/
	docker compose down -v 2>/dev/null || true

# Sepolia deployment with Docker
up-sepolia:
	docker compose -f docker-compose.sepolia.yml up -d

down-sepolia:
	docker compose -f docker-compose.sepolia.yml down

# Mainnet deployment with Docker
up-mainnet:
	docker compose -f docker-compose.mainnet.yml up -d

down-mainnet:
	docker compose -f docker-compose.mainnet.yml down
